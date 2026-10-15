// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/NVIDIA/NemoCUA/internal/localmcp"
)

func TestMCPLoginPersistsOnlyPublicSettingsAndDisplaysAuthorization(t *testing.T) {
	dir := t.TempDir()
	registry := filepath.Join(dir, "servers.yaml")
	_, err := runMCPTestCommand(t, newMCPAddCommand(), registry, "documents", "--url", "https://documents.example/mcp", "--summary", "Read documents")
	if err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(dir, "agent")
	script := "#!/bin/sh\n" +
		"if [ \"$3\" != 'mcp-login' ] || [ \"$5\" != 'documents' ] || [ \"$7\" != '15' ]; then exit 2; fi\n" +
		"printf '%s\\n' '{\"event\":\"mcp_oauth_authorize\",\"authorization_url\":\"https://identity.example/authorize?client_id=approved-id&state=public-state&code_challenge=public-challenge\"}'\n" +
		"printf '%s\\n' '{\"event\":\"mcp_oauth_browser_status\",\"opened\":true}'\n" +
		"printf '%s\\n' '{\"ok\":true,\"data\":{\"server\":\"documents\",\"authenticated\":true,\"tool_count\":1,\"credentials\":\"host_local\"}}'\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPLoginCommand(), registry, "documents", "--agent-command", agent,
		"--client-id", "approved-id", "--scope", "documents.read", "--callback-host", "localhost", "--callback-port", "4711", "--timeout", "15")
	if err != nil || !strings.Contains(out, "Complete sign-in in your browser") || !strings.Contains(out, `"authenticated": true`) {
		t.Fatalf("output=%s, error=%v", out, err)
	}
	reg, err := localmcp.LoadRegistry(registry)
	if err != nil {
		t.Fatal(err)
	}
	want := &localmcp.OAuthConfig{ClientID: "approved-id", Scopes: []string{"documents.read"}, CallbackHost: "localhost", CallbackPort: 4711}
	if !reflect.DeepEqual(reg.Servers["documents"].OAuth, want) {
		t.Fatalf("oauth=%+v", reg.Servers["documents"].OAuth)
	}
	if reg.Servers["documents"].Summary != "Read documents" {
		t.Fatal("login lost existing registration metadata")
	}
	raw, err := os.ReadFile(registry)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "public-state") || strings.Contains(string(raw), "public-challenge") {
		t.Fatal("login saved transient browser data to registry")
	}
}

func TestMCPLoginBrowserFailureAllowsManualSignIn(t *testing.T) {
	dir := t.TempDir()
	registry := filepath.Join(dir, "servers.yaml")
	_, err := runMCPTestCommand(t, newMCPAddCommand(), registry, "documents", "--url", "https://documents.example/mcp", "--summary", "Read documents")
	if err != nil {
		t.Fatal(err)
	}
	agent := filepath.Join(dir, "agent")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' '{\"event\":\"mcp_oauth_authorize\",\"authorization_url\":\"https://identity.example/authorize?state=public-state\"}'\n" +
		"printf '%s\\n' '{\"event\":\"mcp_oauth_browser_status\",\"opened\":false}'\n" +
		"printf '%s\\n' '{\"ok\":true,\"data\":{\"authenticated\":true}}'\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPLoginCommand(), registry, "documents", "--agent-command", agent)
	if err != nil || !strings.Contains(out, "Could not open the browser automatically") || !strings.Contains(out, `"authenticated": true`) {
		t.Fatalf("output=%s, error=%v", out, err)
	}
}

func TestMCPAuthFailuresNeverPrintRawAgentDiagnostics(t *testing.T) {
	dir := t.TempDir()
	agent := filepath.Join(dir, "agent")
	registry := filepath.Join(dir, "servers.yaml")
	_, err := runMCPTestCommand(t, newMCPAddCommand(), registry, "documents", "--url", "https://documents.example/mcp", "--summary", "Read documents", "--oauth")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agent, []byte("#!/bin/sh\nprintf '%s\\n' 'PRIVATE_DIAGNOSTIC' >&2\nprintf '%s\\n' '{\"ok\":false,\"error\":{\"code\":\"mcp_oauth_client_id_required\",\"message\":\"PRIVATE_DIAGNOSTIC\"}}'\nexit 5\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPLoginCommand(), registry, "documents", "--agent-command", agent)
	if err == nil || !strings.Contains(err.Error(), "mcp_oauth_client_id_required") {
		t.Fatalf("error=%v", err)
	}
	if strings.Contains(out+err.Error(), "PRIVATE_DIAGNOSTIC") {
		t.Fatal("authentication leaked diagnostics")
	}
}

func TestMCPLoginRejectsStdioAndConflictingAuthentication(t *testing.T) {
	for _, server := range []localmcp.RegistryServer{
		{Command: "python3", Summary: "Read documents"},
		{URL: "https://documents.example/mcp", Authorization: "PRIVATE_TOKEN", Summary: "Read documents"},
	} {
		path := filepath.Join(t.TempDir(), "servers.yaml")
		if err := localmcp.SaveRegistry(path, localmcp.Registry{Servers: map[string]localmcp.RegistryServer{"documents": server}}); err != nil {
			t.Fatal(err)
		}
		before, _ := os.ReadFile(path)
		_, err := runMCPTestCommand(t, newMCPLoginCommand(), path, "documents")
		if err == nil || strings.Contains(err.Error(), "PRIVATE_TOKEN") {
			t.Fatalf("error=%v", err)
		}
		after, _ := os.ReadFile(path)
		if string(before) != string(after) {
			t.Fatal("invalid login overwrote registry")
		}
	}
}

func TestMCPLogoutInvokesHostAgent(t *testing.T) {
	dir := t.TempDir()
	agent := filepath.Join(dir, "agent")
	script := "#!/bin/sh\nif [ \"$3\" != 'mcp-logout' ] || [ \"$5\" != 'documents' ]; then exit 2; fi\nprintf '%s\\n' '{\"ok\":true,\"data\":{\"credentials_cleared\":true}}'\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPLogoutCommand(), filepath.Join(dir, "servers.yaml"), "documents", "--agent-command", agent)
	if err != nil || !strings.Contains(out, `"credentials_cleared": true`) {
		t.Fatalf("output=%s error=%v", out, err)
	}
}

func TestSafeAuthorizationURLRejectsCredentials(t *testing.T) {
	for _, value := range []string{"http://identity.example/authorize", "https://user:PRIVATE@identity.example/authorize", "https://identity.example/authorize?access_token=PRIVATE", "https://identity.example/authorize?code_verifier=PRIVATE", "https://identity.example/authorize\nPRIVATE"} {
		if safeAuthorizationURL(value) {
			t.Fatalf("accepted unsafe authorization URL")
		}
	}
	if !safeAuthorizationURL("https://identity.example/authorize?code_challenge=public&state=public") {
		t.Fatal("rejected SDK authorization request")
	}
}
