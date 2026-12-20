// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package credentials

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsDPAPIUnsupportedOffWindows(t *testing.T) {
	backend := newDPAPIBackend(t.TempDir())
	ctx := context.Background()
	if err := backend.Probe(ctx); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Probe err = %v, want ErrUnsupported", err)
	}
	if err := backend.Create(ctx, "ncu1:probe", []byte("value")); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Create err = %v, want ErrUnsupported", err)
	}
	if _, err := backend.Read(ctx, "ncu1:probe"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Read err = %v, want ErrUnsupported", err)
	}
	if err := backend.Delete(ctx, "ncu1:probe"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Delete err = %v, want ErrUnsupported", err)
	}
}

func TestConfigureRejectsWindowsDPAPIOffWindows(t *testing.T) {
	root := t.TempDir()
	store := &Store{Root: root}
	if _, err := store.Configure(context.Background(), "windows-dpapi"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Configure err = %v, want ErrUnsupported", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "credential-store.json")); !os.IsNotExist(err) {
		t.Fatalf("credential-store.json should not exist after rejected Configure (Lstat err = %v)", err)
	}
}

func TestWindowsDPAPIImplicitDefaultUnchangedOffWindows(t *testing.T) {
	if name := defaultBackendName(); name != "secret-service" {
		t.Fatalf("defaultBackendName = %q, want secret-service", name)
	}
	if _, ok := newDefaultBackend(t.TempDir()).(secretService); !ok {
		t.Fatal("default backend is not secret-service off Windows")
	}
}
