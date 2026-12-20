// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package vmtransfer

import "os"

func storeDirectoryPrivate(_ string, info os.FileInfo) bool {
	return info.Mode().Perm() == 0o700
}

func inputPermissionsTooBroad(_ string, info os.FileInfo) (bool, error) {
	return info.Mode().Perm()&0077 != 0, nil
}

func restrictPrivateDirectory(string) error { return nil }

func restrictPrivateFile(string) error { return nil }
