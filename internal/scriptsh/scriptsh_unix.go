// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

// Package scriptsh executes the generated POSIX config scripts (the
// python3 + awk + sh payload intended for Linux OpenShell containers) from
// host-side tests.
package scriptsh

import (
	"context"
	"os/exec"
	"testing"
)

// Command returns a command that runs args under the host POSIX shell with
// the inherited environment. POSIX hosts already provide sh and a python3
// interpreter, so the generated payload needs no adaptation.
func Command(_ *testing.T, ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", args...)
}
