// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package harnesscli

import (
	"os"
	"testing"
)

func assertPrivateState(t *testing.T, states map[string]os.FileMode) {
	t.Helper()
	for name, mode := range states {
		info, err := os.Stat(name)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("private launch state %s: info=%v err=%v", name, info, err)
		}
	}
}
