// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package router

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"syscall"
	"unsafe"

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

// listenerPID returns the PID of the single process with a LISTEN socket on
// port. Windows has no lsof, so the owner is read from the kernel's IPv4 TCP
// listener table; that avoids a child process and locale-dependent output.
func listenerPID(port string) (int, error) {
	want, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid router port %q", port)
	}
	table, err := tcpListenerTable()
	if err != nil {
		return 0, err
	}
	return listenerOwner(table, uint16(want))
}

var procGetExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

// tcpListenerTable returns a raw MIB_TCPTABLE_OWNER_PID holding only
// listening IPv4 sockets.
func tcpListenerTable() ([]byte, error) {
	const (
		afINET                   = 2 // AF_INET
		tcpTableOwnerPIDListener = 3 // TCP_TABLE_OWNER_PID_LISTENER
	)
	size := uint32(4096)
	// The table can grow between the sizing call and the read.
	for range 4 {
		buffer := make([]byte, size)
		status, _, _ := procGetExtendedTCPTable.Call(
			uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)),
			0, afINET, tcpTableOwnerPIDListener, 0)
		if status == 0 {
			return buffer, nil
		}
		if syscall.Errno(status) != windows.ERROR_INSUFFICIENT_BUFFER {
			return nil, syscall.Errno(status)
		}
	}
	return nil, windows.ERROR_INSUFFICIENT_BUFFER
}

// listenerOwner finds the owner of port in a MIB_TCPTABLE_OWNER_PID: a
// little-endian row count followed by 24-byte rows of six DWORDs (state,
// local address, local port, remote address, remote port, owning PID). The
// port occupies the first two bytes of its DWORD in network byte order.
func listenerOwner(table []byte, port uint16) (int, error) {
	const headerSize, rowSize, portOffset, pidOffset = 4, 24, 8, 20
	if len(table) < headerSize {
		return 0, fmt.Errorf("truncated TCP listener table")
	}
	rows := int(binary.LittleEndian.Uint32(table))
	if rows > (len(table)-headerSize)/rowSize {
		return 0, fmt.Errorf("truncated TCP listener table")
	}
	owner := 0
	for i := range rows {
		row := table[headerSize+i*rowSize:]
		if binary.BigEndian.Uint16(row[portOffset:]) != port {
			continue
		}
		pid := int(binary.LittleEndian.Uint32(row[pidOffset:]))
		// Multiple owners cannot establish one managed process identity.
		if owner != 0 && pid != owner {
			return 0, fmt.Errorf("multiple listeners on port %d", port)
		}
		owner = pid
	}
	if owner == 0 {
		return 0, fmt.Errorf("no LISTEN process found on port %d", port)
	}
	return owner, nil
}

// processAlive reports whether pid names a process that has not exited.
// Windows has no signal 0, so the exit code is read from a query handle.
func processAlive(pid int) bool {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	var code uint32
	const stillActive = 259 // STILL_ACTIVE
	return windows.GetExitCodeProcess(handle, &code) == nil && code == stillActive
}

// terminateProcess stops pid. Windows has no SIGTERM for a detached process,
// so the verified router process is terminated directly; the supervisor
// removes its PID file afterwards.
func terminateProcess(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	defer func() { _ = proc.Release() }()
	return proc.Kill()
}

// forceKillProcess kills pid if terminateProcess did not end it.
func forceKillProcess(pid int) { _ = terminateProcess(pid) }

// ListenerHint is the command an operator can run to see what still holds
// the router port.
func ListenerHint(port string) string { return "netstat -ano -p TCP | findstr :" + port }
