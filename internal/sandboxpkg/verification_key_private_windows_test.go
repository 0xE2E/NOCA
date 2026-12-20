// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package sandboxpkg

import (
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertVerificationKeyPrivate verifies the Windows 0600 equivalent: the
// verification key must carry a protected DACL granting access only to the
// current user and must not be a symlink or reparse point.
func assertVerificationKeyPrivate(t *testing.T, key string) {
	t.Helper()
	private, err := winprivate.PrivatePath(key, false)
	if err != nil {
		t.Fatalf("verification key privacy: %v", err)
	}
	if !private {
		t.Fatal("verification key is not private to the current user, want 0600-equivalent ACL")
	}
}
