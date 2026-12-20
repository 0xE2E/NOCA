// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package operationjournal

import (
	"os"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

func linkedPath(info os.FileInfo) bool { return winprivate.LinkedPath(info) }

func directoryPermissionsTooBroad(path string, _ os.FileInfo) (bool, error) {
	private, err := winprivate.PrivatePath(path, true)
	return !private, err
}

func recordPermissionsTooBroad(path string, _ os.FileInfo) (bool, error) {
	private, err := winprivate.PrivatePath(path, false)
	return !private, err
}

func secureCreatedDirectory(path string) error { return winprivate.RestrictDirectory(path) }

func secureCreatedFile(path string) error { return winprivate.RestrictFile(path) }
