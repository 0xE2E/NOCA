// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package router

import (
	"encoding/binary"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestRouterProcessAttributesNotNil(t *testing.T) {
	if attr := routerProcessAttributes(); attr == nil {
		t.Fatal("routerProcessAttributes() returned nil *syscall.SysProcAttr")
	}
}

func TestRouterProcessAttributesDetachedFlags(t *testing.T) {
	attr := routerProcessAttributes()
	if attr == nil {
		t.Fatal("routerProcessAttributes() returned nil *syscall.SysProcAttr")
	}
	if attr.CreationFlags&windows.CREATE_NEW_PROCESS_GROUP == 0 {
		t.Errorf("CreationFlags missing CREATE_NEW_PROCESS_GROUP (got %#x)", attr.CreationFlags)
	}
	if attr.CreationFlags&windows.DETACHED_PROCESS == 0 {
		t.Errorf("CreationFlags missing DETACHED_PROCESS (got %#x)", attr.CreationFlags)
	}
}

// tcpListenerRows builds a MIB_TCPTABLE_OWNER_PID from (port, pid) pairs.
func tcpListenerRows(pairs ...[2]uint32) []byte {
	table := make([]byte, 4+24*len(pairs))
	binary.LittleEndian.PutUint32(table, uint32(len(pairs)))
	for i, pair := range pairs {
		row := table[4+24*i:]
		binary.BigEndian.PutUint16(row[8:], uint16(pair[0]))
		binary.LittleEndian.PutUint32(row[20:], pair[1])
	}
	return table
}

func TestListenerOwner(t *testing.T) {
	cases := []struct {
		name    string
		table   []byte
		want    int
		wantErr string
	}{
		{"single owner", tcpListenerRows([2]uint32{445, 4}, [2]uint32{8090, 4242}), 4242, ""},
		{"same owner on two addresses", tcpListenerRows([2]uint32{8090, 7}, [2]uint32{8090, 7}), 7, ""},
		{"two owners", tcpListenerRows([2]uint32{8090, 7}, [2]uint32{8090, 8}), 0, "multiple listeners"},
		{"no listener", tcpListenerRows([2]uint32{445, 4}), 0, "no LISTEN process"},
		{"empty buffer", nil, 0, "truncated"},
		{"row count beyond buffer", append(tcpListenerRows([2]uint32{8090, 7})[:4], 0, 0), 0, "truncated"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := listenerOwner(tc.table, 8090)
			if tc.wantErr == "" && (err != nil || got != tc.want) {
				t.Fatalf("listenerOwner() = %d, %v; want %d", got, err, tc.want)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("listenerOwner() error = %v; want containing %q", err, tc.wantErr)
			}
		})
	}
}

// TestListenerPIDFindsOwnListener binds a real loopback listener and expects
// the kernel table to name this test process as its owner.
func TestListenerPIDFindsOwnListener(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	pid, err := listenerPID(port)
	if err != nil || pid != os.Getpid() {
		t.Fatalf("listenerPID(%s) = %d, %v; want %d", port, pid, err, os.Getpid())
	}
}

func TestProcessAliveAndTerminate(t *testing.T) {
	if !processAlive(os.Getpid()) {
		t.Fatal("processAlive(self) = false")
	}
	child := exec.Command(os.Args[0], "-test.run=^TestHelperSleep$")
	child.Env = append(os.Environ(), "NOCA_ROUTER_TEST_SLEEP=1")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	pid := child.Process.Pid
	if !processAlive(pid) {
		t.Fatal("processAlive(child) = false while running")
	}
	if err := terminateProcess(pid); err != nil {
		t.Fatalf("terminateProcess: %v", err)
	}
	_ = child.Wait()
	if processAlive(pid) {
		t.Fatal("processAlive(child) = true after termination")
	}
}

// TestHelperSleep is the child process for TestProcessAliveAndTerminate.
func TestHelperSleep(t *testing.T) {
	if os.Getenv("NOCA_ROUTER_TEST_SLEEP") != "1" {
		t.Skip("helper process only")
	}
	time.Sleep(time.Minute)
}
