// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPCheckUsesExplicitAgentAndRegistry(t *testing.T) {
	dir := t.TempDir()
	agent := filepath.Join(dir, "agent")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" != '--mcp-registry' ] || [ \"$3\" != 'mcp-check' ] || [ \"$4\" != '--server' ] || [ \"$5\" != 'custom' ]; then exit 2; fi\n" +
		"printf '%s\\n' '{\"ok\":true,\"data\":{\"server\":\"custom\",\"transport\":\"stdio\",\"tool_count\":4}}'\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPCheckCommand(), filepath.Join(dir, "servers.yaml"), "custom", "--agent-command", agent)
	if err != nil || !strings.Contains(out, `"tool_count": 4`) {
		t.Fatalf("output=%s, error=%v", out, err)
	}
}

func TestMCPCheckPreservesSafeErrorCodeWithoutUpstreamDiagnostics(t *testing.T) {
	dir := t.TempDir()
	agent := filepath.Join(dir, "agent")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' 'PRIVATE_UPSTREAM_SECRET' >&2\n" +
		"printf '%s\\n' '{\"ok\":false,\"error\":{\"code\":\"mcp_auth_required\",\"message\":\"PRIVATE_UPSTREAM_SECRET\"}}'\nexit 5\n"
	if err := os.WriteFile(agent, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := runMCPTestCommand(t, newMCPCheckCommand(), filepath.Join(dir, "servers.yaml"), "custom", "--agent-command", agent)
	if err == nil || !strings.Contains(err.Error(), "mcp_auth_required") {
		t.Fatalf("error=%v", err)
	}
	if strings.Contains(out+err.Error(), "PRIVATE_UPSTREAM_SECRET") {
		t.Fatal("check leaked upstream diagnostics")
	}
}

func TestMCPCheckRejectsSandboxWithHostOverrides(t *testing.T) {
	_, err := runMCPTestCommand(t, newMCPCheckCommand(), filepath.Join(t.TempDir(), "servers.yaml"),
		"custom", "--sandbox", "sandbox", "--agent-command", "custom-agent")
	if err == nil || !strings.Contains(err.Error(), "omit --registry and --agent-command") {
		t.Fatalf("error=%v", err)
	}
}
