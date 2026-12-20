// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package sandboxpkg

// restrictPrivateFile enforces owner-only access on a freshly written file.
// The 0o600 mode applied before this call is already the enforcement on
// POSIX systems, so no extra step is required.
func restrictPrivateFile(_ string) error { return nil }
