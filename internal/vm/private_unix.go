// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package vm

import (
	"os"

	"github.com/NVIDIA/NOCA/internal/credentials"
)

// restrictPrivateFile preserves the POSIX 0600 chmod the store, trust store,
// service TLS writer, and service package cache apply to private files.
func restrictPrivateFile(path string) error { return os.Chmod(path, 0o600) }

// restrictPrivateDirectory preserves the POSIX 0700 chmod the service TLS
// writer applies to private directories.
func restrictPrivateDirectory(path string) error { return os.Chmod(path, 0o700) }

// protectPrivateFile guards call sites that only exist for Windows DACLs;
// POSIX mode bits are already enforced there, so they must not chmod.
func protectPrivateFile(string) error { return nil }

// protectPrivateDirectory guards call sites that only exist for Windows
// DACLs; POSIX mode bits are already enforced there, so they must not chmod.
func protectPrivateDirectory(string) error { return nil }

// ensurePrivateRegistryDirectory preserves the POSIX VM registry directory
// contract: credentials.EnsureDirectory creates and tightens the directory
// with 0700 mode bits.
func ensurePrivateRegistryDirectory(dir string) error { return credentials.EnsureDirectory(dir) }
