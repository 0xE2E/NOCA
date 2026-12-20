// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package managedgateway

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// errPrivilegeNotHeld is ERROR_PRIVILEGE_NOT_HELD: unprivileged Windows
// processes without SeCreateSymbolicLinkPrivilege and without Developer Mode
// cannot create symlinks.
const errPrivilegeNotHeld = syscall.Errno(1314)

// readManagedLink reads a managed service link. When the host denies symlink
// privileges, createManagedLink records the target in a plain file instead;
// that fallback file must be private to the current user before its content
// is trusted.
func readManagedLink(path string) (string, error) {
	target, err := os.Readlink(path)
	if err == nil {
		return target, nil
	}
	private, privateErr := winprivate.PrivatePath(path, false)
	if privateErr != nil {
		return "", privateErr
	}
	if !private {
		return "", fmt.Errorf("refuse to read non-private managed link %s", path)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		return "", err
	}
	return string(data), nil
}

// createManagedLink creates the managed service link, falling back to a
// target-recording file restricted to the current user when the host denies
// symlink privileges.
func createManagedLink(target, path string) error {
	err := os.Symlink(target, path)
	if err == nil {
		return nil
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && errno == errPrivilegeNotHeld {
		return createManagedLinkFile(target, path)
	}
	return err
}

// createManagedLinkFile records the target in a plain file and restricts it
// to the current user with a protected DACL.
func createManagedLinkFile(target, path string) error {
	if err := os.WriteFile(path, []byte(target), 0o600); err != nil {
		return err
	}
	return winprivate.RestrictFile(path)
}
