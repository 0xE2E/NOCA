// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package vm

import (
	"github.com/NVIDIA/NOCA/internal/credentials"
	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// restrictPrivateFile replaces the file DACL so only the current user can
// access it. Mode bits cannot express 0600 on Windows, so the protected
// descriptor is the equivalent enforcement.
func restrictPrivateFile(path string) error { return winprivate.RestrictFile(path) }

// restrictPrivateDirectory replaces the directory DACL with a protected
// current-user-only descriptor.
func restrictPrivateDirectory(path string) error { return winprivate.RestrictDirectory(path) }

// protectPrivateFile guards call sites that only exist for Windows DACLs;
// it replaces the file DACL so only the current user can access it.
func protectPrivateFile(path string) error { return winprivate.RestrictFile(path) }

// protectPrivateDirectory guards call sites that only exist for Windows
// DACLs; it replaces the directory DACL with a protected current-user-only
// descriptor.
func protectPrivateDirectory(path string) error { return winprivate.RestrictDirectory(path) }

// ensurePrivateRegistryDirectory keeps the credentials.EnsureDirectory
// contract and additionally replaces the directory DACL, because the POSIX
// 0700 mode bits it applies cannot restrict access on Windows.
func ensurePrivateRegistryDirectory(dir string) error {
	if err := credentials.EnsureDirectory(dir); err != nil {
		return err
	}
	return winprivate.RestrictDirectory(dir)
}
