// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package sandboxpkg

import "github.com/NVIDIA/NOCA/internal/winprivate"

// restrictPrivateFile replaces the file DACL so only the current user can
// access the freshly written file. Mode bits cannot express 0600 on Windows,
// so the protected descriptor is the equivalent enforcement.
func restrictPrivateFile(path string) error { return winprivate.RestrictFile(path) }
