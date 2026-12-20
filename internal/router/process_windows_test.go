// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package router

import (
	"testing"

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
