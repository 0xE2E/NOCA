// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package vm

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEnsureKnownHostsStoreKeepsDirectoryMode verifies that the
// known-hosts store does not chmod its parent directory on POSIX: the
// Windows-only DACL seam is a no-op there, so a directory the user keeps at
// 0750 stays at 0750.
func TestEnsureKnownHostsStoreKeepsDirectoryMode(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cfg")
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := ensureKnownHostsStore(filepath.Join(dir, "known_hosts")); err != nil {
		t.Fatalf("ensureKnownHostsStore: %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("directory mode = %o, want 0750", info.Mode().Perm())
	}
}
