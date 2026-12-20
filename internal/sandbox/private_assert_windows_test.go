// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package sandbox

import (
	"os"
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertPrivateMode verifies the Windows counterpart of the POSIX mode
// assertions: the path must carry a protected current-user-only DACL. A 0o700
// expectation identifies a directory; 0o600 identifies a file.
func assertPrivateMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	private, err := winprivate.PrivatePath(path, mode == 0o700)
	if err != nil || !private {
		t.Fatalf("path %s: private=%t err=%v, want mode=%#o", path, private, err, mode)
	}
}
