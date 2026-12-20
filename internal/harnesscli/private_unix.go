// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package harnesscli

// secureLaunchState protects the registry directory and launch lock with the
// POSIX 0o700/0o600 modes that MkdirAll and the flock creation already apply.
func secureLaunchState(string, string) error { return nil }
