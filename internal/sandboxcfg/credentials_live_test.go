// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandboxcfg

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLiveNativeCredentialDelivery(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getenv("NEMOCUA_CREDENTIAL_CONSUMERS_LIVE") != "1" {
		t.Skip("isolated Linux container with installed agent required")
	}
	python := os.Getenv("NEMOCUA_CREDENTIAL_TEST_PYTHON")
	if python == "" {
		python = "python3"
	}
	path := filepath.Join(t.TempDir(), "agent.toml")
	if err := os.WriteFile(path, []byte("[services]\n  base_host='old'\n  auth_token='legacy-synthetic-token'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(token string) {
		public, _ := json.Marshal(map[string]any{"config": path, "host": "127.0.0.1", "header": "Authorization", "ca": "", "length": len(token)})
		command := exec.Command(python, "-c", SecureNativeServicesScript(string(public)))
		command.Stdin = strings.NewReader(token)
		output, err := command.CombinedOutput()
		if err != nil || !bytes.Contains(output, []byte("NEMOCUA_RUNTIME_CREDENTIAL_READY")) {
			t.Fatalf("native delivery failed: %v, %s", err, output)
		}
	}
	run("synthetic-native-runtime-token")
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(text, []byte("synthetic")) || !bytes.Contains(text, []byte("auth_token_file")) {
		t.Fatal("sandbox TOML contains a literal or lacks runtime source")
	}
	check := exec.Command(python, "-c", "from pathlib import Path;from nemocua_agent.config import load_settings;s=load_settings(Path(__import__('sys').argv[1]));assert s.services.auth_token.get_secret_value()=='synthetic-native-runtime-token';assert 'synthetic-native-runtime-token' not in s.model_dump_json()", path)
	if output, err := check.CombinedOutput(); err != nil {
		t.Fatalf("agent runtime consumption failed: %v, %s", err, output)
	}
	run("")
	text, _ = os.ReadFile(path)
	if bytes.Contains(text, []byte("auth_token_file")) {
		t.Fatal("unlink retained runtime credential source")
	}
	t.Log("PASS: production delivery script, memory-backed secret file, agent consumption, plaintext removal, unlink cleanup")
}
