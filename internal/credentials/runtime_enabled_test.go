// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package credentials

import (
	"runtime"
	"testing"
)

func TestRuntimeEnabledMatchesPredicate(t *testing.T) {
	root := t.TempDir()
	if got, want := RuntimeEnabled(root), RuntimeSupported() && Enabled(root); got != want {
		t.Fatalf("RuntimeEnabled(%q) = %t, want %t", root, got, want)
	}
	if runtime.GOOS == "windows" {
		if RuntimeEnabled(root) {
			t.Fatal("RuntimeEnabled must be false on Windows")
		}
		if !Enabled(root) {
			t.Fatal("Enabled must remain true on Windows for secrets at rest")
		}
	}
}
