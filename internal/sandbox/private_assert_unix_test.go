// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package sandbox

import (
	"os"
	"testing"
)

// assertPrivateMode verifies the POSIX permission bits of path. A 0o700
// expectation identifies a directory; 0o600 identifies a file.
func assertPrivateMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%s) error = %v", path, err)
	}
	if got := info.Mode().Perm(); got != mode {
		t.Fatalf("mode(%s) = %#o, want %#o", path, got, mode)
	}
}
