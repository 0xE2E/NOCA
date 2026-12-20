// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package openshell

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestNewCommandPassesDoubleDashBeforeScriptPath keeps a "--" between sh
// and the script name so a name starting with "-" is never parsed as an sh
// option. The script really exists but has no native loader, so it must run
// through sh with the double dash.
func TestNewCommandPassesDoubleDashBeforeScriptPath(t *testing.T) {
	dir := t.TempDir()
	name := "-leading-dash"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\necho hi\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Chdir(dir)
	cmd := newCommand(context.Background(), name, "-c", "echo hi")
	want := []string{shCommand, "--", name, "-c", "echo hi"}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("newCommand args = %q, want %q", cmd.Args, want)
	}
}

// TestNewCommandKeepsMissingToolName verifies that a tool that cannot be
// resolved is reported under its own name, not as a missing sh.
func TestNewCommandKeepsMissingToolName(t *testing.T) {
	cmd := newCommand(context.Background(), "noca-missing-tool-for-test", "x")
	if cmd.Args[0] != "noca-missing-tool-for-test" {
		t.Fatalf("Args[0] = %q, want %q", cmd.Args[0], "noca-missing-tool-for-test")
	}
	if base := filepath.Base(cmd.Path); base == "sh" || base == "sh.exe" {
		t.Fatalf("cmd.Path = %q, want the missing tool's own name", cmd.Path)
	}
}
