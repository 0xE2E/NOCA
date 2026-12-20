// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package openshell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// shCommand runs POSIX scripts on Windows hosts that provide sh (for example
// Git Bash and MSYS2 installations).
const shCommand = "sh"

// newCommand launches a NOCA-managed component or a host tool such as docker.
// Four cases:
//  1. LookPath resolves the name to a native Windows image (.exe, .bat, .cmd
//     or MZ header): run it directly.
//  2. LookPath fails and the name is not an existing regular file: run the
//     name itself so the caller sees Go's own "executable file not found"
//     error for it instead of a missing-sh error.
//  3. LookPath resolves the name to a non-native file: run it through sh.
//  4. LookPath fails but the name is an existing extension-less regular file
//     (a POSIX script, used as a fake by tests): run it through sh.
//
// For cases 3 and 4 the leading "--" ends sh option parsing so a script name
// that starts with "-" is never consumed as an sh option.
func newCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	resolved, err := exec.LookPath(name)
	if err == nil && nativeWindowsImage(resolved) {
		return exec.CommandContext(ctx, resolved, args...)
	}
	if err != nil {
		if info, statErr := os.Stat(name); statErr != nil || !info.Mode().IsRegular() {
			return exec.CommandContext(ctx, name, args...)
		}
	}
	// The leading "--" ends sh option parsing so a script name that
	// starts with "-" is never consumed as an sh option.
	target := name
	if err == nil {
		target = resolved
	}
	return exec.CommandContext(ctx, shCommand, append([]string{"--", target}, args...)...)
}

// nativeWindowsImage reports whether path can run without an sh loader.
func nativeWindowsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".bat", ".cmd":
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	var header [2]byte
	if _, err := f.Read(header[:]); err != nil {
		return false
	}
	return string(header[:]) == "MZ"
}

// hasExecutableBit reports whether a cached regular file is a runnable
// component. Windows has no per-file executable bit, so every regular file is
// a candidate; newCommand routes it to a native loader or sh.
func hasExecutableBit(os.FileInfo) bool { return true }

// externalBinaryNames lists the on-disk names of an externally installed
// component inside dir, including the native Windows .exe name.
func externalBinaryNames(dir, name string) []string {
	return []string{filepath.Join(dir, name), filepath.Join(dir, name+".exe")}
}
