// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package router

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// Keep the daemon alive when the launching terminal or CLI session exits.
// A new process group plus a detached console decouples the router from the
// launching console, mirroring the setsid behavior on unix.
func routerProcessAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS,
	}
}
