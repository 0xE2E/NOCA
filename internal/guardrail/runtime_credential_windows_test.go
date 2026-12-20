// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package guardrail

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestCredentialArgumentsSkipRuntimeMaterializationOnWindows verifies that
// even with the credential store enabled, Windows passes the API key through
// the child environment instead of attempting a memory-filesystem
// materialization that cannot succeed there.
func TestCredentialArgumentsSkipRuntimeMaterializationOnWindows(t *testing.T) {
	restore := SetCredentialStorageForTesting(true)
	t.Cleanup(restore)
	m := Manager{Root: filepath.Join(t.TempDir(), "guardrail")}
	_, env, runtimePrepared, err := m.credentialArguments("k", []string{"run", imageName})
	if err != nil {
		t.Fatalf("credentialArguments: %v", err)
	}
	if runtimePrepared {
		t.Fatal("runtimePrepared = true, want false on Windows")
	}
	if want := []string{"NVIDIA_API_KEY=k"}; !slices.Equal(env, want) {
		t.Fatalf("env = %q, want %q", env, want)
	}
}
