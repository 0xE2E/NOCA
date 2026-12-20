// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package harnesscli

import (
	"os"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// secureLaunchState replaces the POSIX 0o700/0o600 launch-state modes with a
// protected current-user DACL on the registry directory and the launch lock
// file, creating the lock file when it does not exist yet.
func secureLaunchState(directory, lockPath string) error {
	if err := winprivate.RestrictDirectory(directory); err != nil {
		return err
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := lock.Close(); err != nil {
		return err
	}
	return winprivate.RestrictFile(lockPath)
}
