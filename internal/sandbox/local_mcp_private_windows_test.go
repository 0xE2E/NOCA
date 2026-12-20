// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package sandbox

import (
	"os"
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// snapshotUploadIsPrivate verifies the Windows 0600 equivalent while the
// snapshot still exists: it must carry a protected current-user-only DACL.
// Mode bits cannot express 0600 on Windows.
func snapshotUploadIsPrivate(t *testing.T, path string, _ os.FileInfo) bool {
	t.Helper()
	private, err := winprivate.PrivatePath(path, false)
	if err != nil {
		t.Fatalf("PrivatePath(%s) error = %v", path, err)
	}
	return private
}
