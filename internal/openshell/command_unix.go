// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package openshell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

// newCommand launches a NOCA-managed component or a host tool such as docker.
func newCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

// hasExecutableBit reports whether a cached regular file is executable.
func hasExecutableBit(info os.FileInfo) bool {
	return info.Mode().Perm()&0o111 != 0
}

// externalBinaryNames lists the on-disk names of an externally installed
// component inside dir.
func externalBinaryNames(dir, name string) []string {
	return []string{filepath.Join(dir, name)}
}
