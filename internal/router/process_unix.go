// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build unix

package router

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/NVIDIA/NOCA/internal/systemcmd"
)

// Keep the daemon alive when the launching terminal or CLI session exits.
func routerProcessAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}

// listenerPID returns the PID of the single process with a LISTEN socket on
// port, using lsof from a trusted system directory.
func listenerPID(port string) (int, error) {
	// -t: terse (PIDs only), -i :port: match port, -sTCP:LISTEN: LISTEN state only.
	lsofPath, err := systemcmd.LSOFPath()
	if err != nil {
		return 0, err
	}
	out, err := exec.Command(lsofPath, "-t", "-i", ":"+port, "-sTCP:LISTEN").Output()
	if err != nil {
		return 0, err
	}

	pidStr := strings.TrimSpace(string(out))
	if pidStr == "" {
		return 0, fmt.Errorf("no LISTEN process found on port %s", port)
	}

	// Multiple owners cannot establish one managed process identity.
	pids := strings.Fields(pidStr)
	first := pids[0]
	for _, pid := range pids[1:] {
		if pid != first {
			return 0, fmt.Errorf("multiple listeners on port %s", port)
		}
	}
	return strconv.Atoi(first)
}

// processAlive reports whether pid names a process that can be signaled.
func processAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	return err == nil && proc.Signal(syscall.Signal(0)) == nil
}

// terminateProcess asks pid to shut down gracefully.
func terminateProcess(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGTERM)
}

// forceKillProcess kills pid after it ignored terminateProcess.
func forceKillProcess(pid int) {
	if proc, err := os.FindProcess(pid); err == nil {
		_ = proc.Signal(syscall.SIGKILL)
	}
}

// ListenerHint is the command an operator can run to see what still holds
// the router port.
func ListenerHint(port string) string { return "lsof -ti :" + port }
