// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package harnesscli

import (
	"os"
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertPrivateState verifies the Windows counterpart of the POSIX 0o700/0o600
// launch-state assertions: a 0o700 expectation identifies a directory and
// 0o600 a file; each must carry a protected current-user-only DACL.
func assertPrivateState(t *testing.T, states map[string]os.FileMode) {
	t.Helper()
	for name, mode := range states {
		private, err := winprivate.PrivatePath(name, mode == 0o700)
		if err != nil || !private {
			t.Fatalf("private launch state %s: private=%t err=%v, want mode=%o", name, private, err, mode)
		}
	}
}
