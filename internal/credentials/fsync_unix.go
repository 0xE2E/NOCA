// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package credentials

import "os"

func syncDirectory(path string) error {
	parent, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	return parent.Sync()
}

// syncProtectedDirectory preserves ProtectFile's original directory-sync
// tail: a failed parent Open maps to ErrDenied and the Sync error is
// returned raw.
func syncProtectedDirectory(dir string) error {
	parent, err := os.Open(dir)
	if err != nil {
		return ErrDenied
	}
	defer func() { _ = parent.Close() }()
	return parent.Sync()
}
