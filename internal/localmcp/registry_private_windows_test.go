// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package localmcp

import (
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertSavedRegistryIsPrivate verifies the Windows 0600 equivalent: the
// saved registry must carry a protected DACL granting access only to the
// current user.
func assertSavedRegistryIsPrivate(t *testing.T, path string) {
	t.Helper()
	private, err := winprivate.PrivatePath(path, false)
	if err != nil {
		t.Fatalf("PrivatePath() error = %v", err)
	}
	if !private {
		t.Fatal("registry file is not private to the current user, want 0600-equivalent ACL")
	}
}
