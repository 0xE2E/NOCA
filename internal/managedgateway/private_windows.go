// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package managedgateway

import (
	"os"
	"path/filepath"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

func linkedPath(info os.FileInfo) bool { return winprivate.LinkedPath(info) }

func directoryPermissionsTooBroad(path string, _ os.FileInfo) (bool, error) {
	private, err := winprivate.PrivatePath(path, true)
	return !private, err
}

func filePermissionsTooBroad(path string, _ os.FileInfo) (bool, error) {
	private, err := winprivate.PrivatePath(path, false)
	return !private, err
}

func secureDirectory(path string) error { return winprivate.RestrictDirectory(path) }

func restrictPrivateDirectory(path string) error { return winprivate.RestrictDirectory(path) }

func restrictPrivateFile(path string) error { return winprivate.RestrictFile(path) }

// secureGeneratedCredentials protects the freshly generated bootstrap tree
// before validation. Files renamed into the credential set keep their
// protected descriptors, and the destination TLS directory is secured by its
// caller before the renames.
func secureGeneratedCredentials(value Manifest) error {
	for _, dir := range []string{value.TLSDir, filepath.Join(value.TLSDir, "server"), filepath.Join(value.TLSDir, "client"), value.JWTDir} {
		if err := winprivate.RestrictDirectory(dir); err != nil {
			return err
		}
	}
	for _, path := range privateGatewayPaths(value) {
		if err := winprivate.RestrictFile(path); err != nil {
			return err
		}
	}
	return nil
}
