// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package cmd

import (
	"os"
	"testing"
)

// assertRegistryFilePrivate preserves the POSIX 0600 mode check on the saved
// MCP registry file.
func assertRegistryFilePrivate(t *testing.T, path string) {
	t.Helper()
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatal(info.Mode())
	}
}
