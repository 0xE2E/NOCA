// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package winprivate implements the Windows owner + protected-DACL
// enforcement that POSIX permission bits provide on other platforms. It
// follows the conventions of internal/relay/private_windows.go and
// internal/credentials/files_windows.go: a private object is owned by the
// current user (or the token's default owner) and carries a protected DACL
// whose every Access-Allowed trustee is that same user.
package winprivate
