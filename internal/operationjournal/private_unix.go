// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package operationjournal

import "os"

func linkedPath(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }

func directoryPermissionsTooBroad(_ string, info os.FileInfo) (bool, error) {
	return info.Mode().Perm()&0o077 != 0, nil
}

func recordPermissionsTooBroad(_ string, info os.FileInfo) (bool, error) {
	return info.Mode().Perm()&0o077 != 0, nil
}

func secureCreatedDirectory(path string) error { return os.Chmod(path, 0o700) }

func secureCreatedFile(string) error { return nil }
