// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package managedgateway

import "testing"

// TestValidPipeNameStrictAllowlist keeps the pipe-name allowlist strict:
// only [A-Za-z0-9._-] is accepted, so percent-encoded separators such as
// docker_engine%2f..%2fother cannot bypass validation.
func TestValidPipeNameStrictAllowlist(t *testing.T) {
	for _, name := range []string{
		"docker_engine",
		"docker_engine.1",
		"Npipe-2_3.4",
		"a",
	} {
		if !validPipeName(name) {
			t.Errorf("validPipeName(%q) = false, want true", name)
		}
	}
	for _, name := range []string{
		"",
		".",
		"..",
		"docker_engine%2f..%2fother",
		"a/b",
		`a\b`,
		"a b",
		"a\tb",
		"a?b",
		"a#b",
		"a%b",
		"a:b",
		"a,b",
		"a\x00b",
	} {
		if validPipeName(name) {
			t.Errorf("validPipeName(%q) = true, want false", name)
		}
	}
}

// TestValidDockerHostRejectsEncodedPipeSeparators covers the endpoint-level
// regression: the canonical Docker Desktop pipe and absolute unix sockets
// stay valid while encoded separators inside the pipe name are rejected.
func TestValidDockerHostRejectsEncodedPipeSeparators(t *testing.T) {
	if !validDockerHost("npipe:////./pipe/docker_engine") {
		t.Error("canonical Docker Desktop pipe must be accepted")
	}
	if validDockerHost("npipe:////./pipe/docker_engine%2f..%2fother") {
		t.Error("percent-encoded separators in the pipe name must be rejected")
	}
	if validDockerHost("npipe:////./pipe/") {
		t.Error("empty pipe name must be rejected")
	}
	if !validDockerHost("unix:///var/run/docker.sock") {
		t.Error("absolute unix socket path must be accepted")
	}
	if validDockerHost("unix:relative/path.sock") {
		t.Error("relative unix socket path must be rejected")
	}
}
