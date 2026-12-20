// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package credentials

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/NVIDIA/NOCA/internal/winprivate"
)

// dpapiBlobPath mirrors dpapiBackend.path for a store rooted at root.
func dpapiBlobPath(root, ref string) string {
	hash := sha256.Sum256([]byte(ref))
	return filepath.Join(root, "dpapi-credentials", hex.EncodeToString(hash[:])+".cred")
}

func configureDPAPI(t *testing.T, root string) *Store {
	t.Helper()
	store := &Store{Root: root}
	if _, err := store.Configure(context.Background(), "windows-dpapi"); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestWindowsDPAPIRoundTripKeepsSecretOffDisk(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := configureDPAPI(t, root)
	const secret = "synthetic-dpapi-credential-value"
	ref, err := store.Create(ctx, "provider", "dpapi-round-trip", []byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	blob := dpapiBlobPath(root, ref)
	raw, err := os.ReadFile(blob)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(secret)) {
		t.Fatal("plaintext persisted inside blob")
	}
	if private, err := winprivate.PrivatePath(blob, false); err != nil || !private {
		t.Fatalf("blob failed PrivatePath: private=%t err=%v", private, err)
	}
	dir := filepath.Dir(blob)
	if private, err := winprivate.PrivatePath(dir, true); err != nil || !private {
		t.Fatalf("blob directory failed PrivatePath: private=%t err=%v", private, err)
	}
	value, err := store.Read(ctx, ref)
	if err != nil || string(value) != secret {
		t.Fatalf("readback = %q, err = %v", value, err)
	}
	if err := store.Delete(ctx, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); !errors.Is(err, ErrMissing) {
		t.Fatalf("deleted reference still readable: %v", err)
	}
	if _, err := os.Lstat(blob); !os.IsNotExist(err) {
		t.Fatal("blob survived deletion")
	}
}

func TestWindowsDPAPIImplicitDefaultIsDPAPI(t *testing.T) {
	ctx := context.Background()
	store := &Store{Root: t.TempDir()}
	ref, err := store.Create(ctx, "provider", "implicit-default", []byte("implicit-secret"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := store.Configuration()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Backend != "windows-dpapi" {
		t.Fatalf("implicit backend = %q, want windows-dpapi", cfg.Backend)
	}
	value, err := store.Read(ctx, ref)
	if err != nil || string(value) != "implicit-secret" {
		t.Fatalf("readback = %q, err = %v", value, err)
	}
}

func TestWindowsDPAPIRejectsBlobSwappedBetweenReferences(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := configureDPAPI(t, root)
	refA, err := store.Create(ctx, "provider", "swap-a", []byte("secret-a-value"))
	if err != nil {
		t.Fatal(err)
	}
	refB, err := store.Create(ctx, "provider", "swap-b", []byte("secret-b-value"))
	if err != nil {
		t.Fatal(err)
	}
	pathA := dpapiBlobPath(root, refA)
	pathB := dpapiBlobPath(root, refB)
	blobA, err := os.ReadFile(pathA)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pathB, blobA, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := winprivate.RestrictFile(pathB); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, refB); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("swapped blob read err = %v, want ErrCorrupt", err)
	}
	if _, err := store.Read(ctx, refA); err != nil {
		t.Fatalf("untouched reference A failed after swap: %v", err)
	}
}

func TestWindowsDPAPIRejectsTamperedCiphertext(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := configureDPAPI(t, root)
	ref, err := store.Create(ctx, "provider", "tamper", []byte("synthetic-tamper-target"))
	if err != nil {
		t.Fatal(err)
	}
	path := dpapiBlobPath(root, ref)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)/2] ^= 0xFF
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := winprivate.RestrictFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("tampered ciphertext err = %v, want ErrCorrupt", err)
	}
}

func TestWindowsDPAPIRejectsBroadACL(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store := configureDPAPI(t, root)
	ref, err := store.Create(ctx, "provider", "broad-acl", []byte("broad-acl-secret"))
	if err != nil {
		t.Fatal(err)
	}
	blob := dpapiBlobPath(root, ref)
	dir := filepath.Dir(blob)

	if err := winprivate.BroadenWithEveryone(blob); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); !errors.Is(err, ErrDenied) {
		t.Fatalf("broadened blob err = %v, want ErrDenied", err)
	}
	if err := winprivate.RestrictFile(blob); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); err != nil {
		t.Fatalf("blob not readable after re-restrict: %v", err)
	}

	if err := winprivate.BroadenWithEveryone(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); !errors.Is(err, ErrDenied) {
		t.Fatalf("broadened directory err = %v, want ErrDenied", err)
	}
	if err := winprivate.RestrictDirectory(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, ref); err != nil {
		t.Fatalf("reference not readable after directory re-restrict: %v", err)
	}
}

func TestWindowsDPAPIProbeSucceeds(t *testing.T) {
	backend := newDPAPIBackend(t.TempDir())
	if err := backend.Probe(context.Background()); err != nil {
		t.Fatalf("probe failed: %v", err)
	}
}
