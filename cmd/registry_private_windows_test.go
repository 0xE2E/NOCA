// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package cmd

import (
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertRegistryFilePrivate verifies the Windows 0600 equivalent: the saved
// registry must carry a protected current-user-only DACL. Mode bits cannot
// express 0600 on Windows.
func assertRegistryFilePrivate(t *testing.T, path string) {
	t.Helper()
	private, err := winprivate.PrivatePath(path, false)
	if err != nil {
		t.Fatalf("PrivatePath() error = %v", err)
	}
	if !private {
		t.Fatal("registry file is not private to the current user, want 0600-equivalent ACL")
	}
}
