// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package sandbox

import (
	"os"
	"testing"
)

// snapshotUploadIsPrivate preserves the POSIX 0600 mode check on the uploaded
// registry snapshot.
func snapshotUploadIsPrivate(_ *testing.T, _ string, info os.FileInfo) bool {
	return info.Mode().Perm() == 0o600
}
