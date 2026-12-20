// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package credentials

// Windows FlushFileBuffers rejects directory handles with ERROR_ACCESS_DENIED,
// so directory fsync is a no-op here. File Sync() calls plus atomic renames
// remain the durability mechanism.
func syncDirectory(string) error { return nil }

func syncProtectedDirectory(string) error { return nil }
