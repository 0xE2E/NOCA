// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package sandbox

import "os"

// restrictPolicyLockFile preserves the POSIX 0600 chmod that prepareSandboxPolicyLock
// applies to the policy lock file.
func restrictPolicyLockFile(f *os.File) error { return f.Chmod(0o600) }

// restrictPolicyLockDirectory preserves the POSIX 0700 chmod that
// prepareSandboxPolicyLock applies to the policy lock directory.
func restrictPolicyLockDirectory(path string) error { return os.Chmod(path, 0o700) }
