// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package vmtransfer

import (
	"os"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// storeDirectoryPrivate secures the transfer store directory with a
// protected current-user DACL and verifies it before a transfer begins.
func storeDirectoryPrivate(path string, info os.FileInfo) bool {
	if winprivate.LinkedPath(info) {
		return false
	}
	if err := winprivate.RestrictDirectory(path); err != nil {
		return false
	}
	private, err := winprivate.PrivatePath(path, true)
	return err == nil && private
}

func inputPermissionsTooBroad(path string, _ os.FileInfo) (bool, error) {
	private, err := winprivate.PrivatePath(path, false)
	return !private, err
}

func restrictPrivateDirectory(path string) error { return winprivate.RestrictDirectory(path) }

func restrictPrivateFile(path string) error { return winprivate.RestrictFile(path) }
