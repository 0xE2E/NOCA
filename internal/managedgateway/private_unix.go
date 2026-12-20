// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package managedgateway

import "os"

func linkedPath(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }

func directoryPermissionsTooBroad(_ string, info os.FileInfo) (bool, error) {
	return info.Mode().Perm()&0o077 != 0, nil
}

func filePermissionsTooBroad(_ string, info os.FileInfo) (bool, error) {
	return info.Mode().Perm()&0o077 != 0, nil
}

// secureDirectory replaces the explicit chmod(0o700) that POSIX atomic
// writers and directory securing make after creating a managed directory.
func secureDirectory(path string) error { return os.Chmod(path, 0o700) }

// restrictPrivateDirectory protects directories whose POSIX mode bits are
// already their enforcement (MkdirAll 0o700 without an explicit chmod).
func restrictPrivateDirectory(string) error { return nil }

func restrictPrivateFile(string) error { return nil }

func secureGeneratedCredentials(Manifest) error { return nil }
