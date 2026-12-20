// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package sandbox

import (
	"os"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// restrictPolicyLockFile replaces the lock file DACL so only the current user
// can access it. Mode bits cannot express 0600 on Windows, so the protected
// descriptor is the equivalent enforcement.
func restrictPolicyLockFile(f *os.File) error { return winprivate.RestrictFile(f.Name()) }

// restrictPolicyLockDirectory replaces the lock directory DACL with a
// protected current-user-only descriptor.
func restrictPolicyLockDirectory(path string) error { return winprivate.RestrictDirectory(path) }
