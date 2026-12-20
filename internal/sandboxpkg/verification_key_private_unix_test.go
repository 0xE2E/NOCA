// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package sandboxpkg

import (
	"os"
	"testing"
)

// assertVerificationKeyPrivate verifies the 0600 enforcement on POSIX: the
// verification key must be owner-readable and owner-writable only.
func assertVerificationKeyPrivate(t *testing.T, key string) {
	t.Helper()
	info, err := os.Stat(key)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("verification key mode: %v", err)
	}
}
