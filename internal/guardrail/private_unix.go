// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package guardrail

import "os"

// secureDirectory replaces the explicit chmod(0o700) that POSIX private
// writers make after creating a guardrail directory.
func secureDirectory(path string) error { return os.Chmod(path, 0o700) }

func secureCreatedFile(string) error { return nil }
