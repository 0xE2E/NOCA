// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package systemcmd

import "os"

// hasExecutableBit reports whether info carries any POSIX executable bit.
func hasExecutableBit(info os.FileInfo) bool {
	return info.Mode().Perm()&0o111 != 0
}
