// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package systemcmd

import "os"

// hasExecutableBit reports whether info is executable on Windows. Windows has
// no POSIX executable bit: execution is decided by file type, not mode, so
// any regular file in a trusted directory is executable.
func hasExecutableBit(info os.FileInfo) bool { return true }
