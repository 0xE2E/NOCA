// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package managedgateway

import "os"

func readManagedLink(path string) (string, error) { return os.Readlink(path) }

func createManagedLink(target, path string) error { return os.Symlink(target, path) }
