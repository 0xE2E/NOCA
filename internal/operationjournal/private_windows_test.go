// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package operationjournal

import (
	"path/filepath"
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// assertPrivateLayout verifies the Windows counterpart of the POSIX 0600/0700
// mode assertions: the record and its journal directory must carry a
// protected current-user-only DACL.
func assertPrivateLayout(t *testing.T, path string) {
	t.Helper()
	for _, target := range []struct {
		path      string
		directory bool
	}{{path, false}, {filepath.Dir(path), true}} {
		private, err := winprivate.PrivatePath(target.path, target.directory)
		if err != nil || !private {
			t.Fatalf("private %s = %t, err = %v; want a protected current-user DACL", target.path, private, err)
		}
	}
}

// broadenPrivateFile grants Everyone read access, the Windows counterpart of
// chmod 0644, which the private-permission validator must reject.
func broadenPrivateFile(t *testing.T, path string) {
	t.Helper()
	if err := winprivate.BroadenWithEveryone(path); err != nil {
		t.Fatal(err)
	}
}
