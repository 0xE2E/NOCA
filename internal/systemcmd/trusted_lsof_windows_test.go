// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package systemcmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLSOFPathUsesOnlyTrustedExecutableFiles(t *testing.T) {
	originalPaths := trustedLSOFPaths
	t.Cleanup(func() { trustedLSOFPaths = originalPaths })

	tempDir := t.TempDir()
	// Windows has no POSIX executable bit: any regular file is executable,
	// while directories and missing entries are not trusted candidates.
	notExecutable := filepath.Join(tempDir, "not-executable")
	if err := os.WriteFile(notExecutable, []byte("test"), 0o600); err != nil {
		t.Fatalf("write non-executable candidate: %v", err)
	}
	trustedLSOFPaths = []string{notExecutable}
	if got, err := LSOFPath(); err != nil || got != notExecutable {
		t.Fatalf("LSOFPath() = %q, %v; want %q accepted without an executable bit", got, err, notExecutable)
	}

	executable := filepath.Join(tempDir, "lsof")
	if err := os.WriteFile(executable, []byte("test"), 0o700); err != nil {
		t.Fatalf("write executable candidate: %v", err)
	}

	trustedLSOFPaths = []string{
		filepath.Join(tempDir, "missing"),
		tempDir,
		executable,
	}

	got, err := LSOFPath()
	if err != nil {
		t.Fatalf("LSOFPath() error = %v", err)
	}
	if got != executable {
		t.Fatalf("LSOFPath() = %q, want %q", got, executable)
	}
}
