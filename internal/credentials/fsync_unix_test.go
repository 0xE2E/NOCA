// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package credentials

import (
	"errors"
	"os"
	"testing"
)

func TestSyncProtectedDirectoryOpenFailureIsDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permission bits")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := syncProtectedDirectory(dir); !errors.Is(err, ErrDenied) {
		t.Fatalf("syncProtectedDirectory on unreadable directory = %v, want ErrDenied", err)
	}
}
