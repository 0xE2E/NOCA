// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package managedgateway

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestManagedLinkFallbackFileIsPrivate verifies that the symlink-privilege
// fallback records the target in a file restricted to the current user and
// that readManagedLink refuses a fallback file with a broad DACL.
func TestManagedLinkFallbackFileIsPrivate(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.toml")
	path := filepath.Join(root, "service-link")
	if err := createManagedLinkFile(target, path); err != nil {
		t.Fatalf("createManagedLinkFile: %v", err)
	}
	got, err := readManagedLink(path)
	if err != nil {
		t.Fatalf("readManagedLink: %v", err)
	}
	if got != target {
		t.Fatalf("readManagedLink = %q, want %q", got, target)
	}

	// A fallback file that was never restricted (inherited DACL) must be
	// rejected instead of trusted.
	broad := filepath.Join(root, "broad-link")
	if err := os.WriteFile(broad, []byte(target), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := readManagedLink(broad); err == nil {
		t.Fatal("readManagedLink must reject a non-private fallback file")
	}

	// A missing path must surface as os.ErrNotExist for callers.
	if _, err := readManagedLink(filepath.Join(root, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("readManagedLink(missing) = %v, want os.ErrNotExist", err)
	}
}
