// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package credentials

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/NVIDIA/NOCA/internal/winprivate"
	"golang.org/x/sys/windows"
)

// dpapiBackend stores DPAPI-encrypted credential blobs under
// <root>/dpapi-credentials. Every blob is bound to its reference through
// DPAPI optional entropy, so a blob copied to another reference fails to
// decrypt instead of silently swapping secrets. Provider output and secret
// values never reach error messages.
type dpapiBackend struct{ Root string }

func newDPAPIBackend(root string) Backend {
	return &dpapiBackend{Root: filepath.Join(root, "dpapi-credentials")}
}

// defaultBackendName is the implicit credential backend on Windows.
func defaultBackendName() string { return "windows-dpapi" }

// newDefaultBackend probes the host backend before its first store persists.
func newDefaultBackend(root string) Backend { return newDPAPIBackend(root) }

func (b *dpapiBackend) path(ref string) string {
	hash := sha256.Sum256([]byte(ref))
	return filepath.Join(b.Root, hex.EncodeToString(hash[:])+".cred")
}

func (b *dpapiBackend) Probe(ctx context.Context) error {
	id, err := randomID()
	if err != nil {
		return ErrUnavailable
	}
	ref := "probe:" + id
	value := []byte(id)
	if err := b.Create(ctx, ref, value); err != nil {
		return err
	}
	defer func() { _ = b.Delete(ctx, ref) }()
	actual, err := b.Read(ctx, ref)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, value) {
		return ErrCorrupt
	}
	return nil
}

func (b *dpapiBackend) Create(ctx context.Context, ref string, value []byte) error {
	if len(value) == 0 || len(value) > MaxBytes {
		return ErrCorrupt
	}
	if err := b.ensureDirectory(); err != nil {
		return err
	}
	path := b.path(ref)
	if _, err := os.Lstat(path); err == nil {
		return ErrConflict
	} else if !os.IsNotExist(err) {
		return ErrDenied
	}
	encrypted, err := protect(ref, value)
	if err != nil {
		return err
	}
	return b.writePrivate(path, encrypted)
}

func (b *dpapiBackend) Read(ctx context.Context, ref string) ([]byte, error) {
	path := b.path(ref)
	if err := b.requirePrivateDirectory(); err != nil {
		if os.IsNotExist(err) {
			return nil, ErrMissing
		}
		return nil, err
	}
	encrypted, err := readPrivateBlob(path)
	if os.IsNotExist(err) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, err
	}
	if len(encrypted) == 0 || len(encrypted) > 2*MaxBytes {
		return nil, ErrCorrupt
	}
	value, err := unprotect(ref, encrypted)
	if err != nil {
		return nil, err
	}
	if len(value) == 0 || len(value) > MaxBytes {
		return nil, ErrCorrupt
	}
	return value, nil
}

func (b *dpapiBackend) Delete(ctx context.Context, ref string) error {
	path := b.path(ref)
	if _, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return ErrDenied
	}
	if err := b.requirePrivateDirectory(); err != nil {
		return err
	}
	if err := requirePrivateFile(path); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return ErrDenied
	}
	return nil
}

// ensureDirectory creates the private blob directory or fails closed when an
// existing directory lost its private descriptor.
func (b *dpapiBackend) ensureDirectory() error {
	if _, err := os.Lstat(b.Root); err == nil {
		return b.requirePrivateDirectory()
	} else if !os.IsNotExist(err) {
		return ErrDenied
	}
	if err := EnsureDirectory(b.Root); err != nil {
		return err
	}
	if err := winprivate.RestrictDirectory(b.Root); err != nil {
		return ErrDenied
	}
	return b.requirePrivateDirectory()
}

func (b *dpapiBackend) requirePrivateDirectory() error {
	if _, err := os.Lstat(b.Root); err != nil {
		return err
	}
	private, err := winprivate.PrivatePath(b.Root, true)
	if err != nil || !private {
		return ErrDenied
	}
	return nil
}

// requirePrivateFile rejects symlinks, reparse points, and broad or
// unprotected DACLs before a blob is trusted.
func requirePrivateFile(path string) error {
	private, err := winprivate.PrivatePath(path, false)
	if err != nil || !private {
		return ErrDenied
	}
	return nil
}

func readPrivateBlob(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|noFollow, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrDenied
	}
	if err := requirePrivateFile(path); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, 2*MaxBytes+1))
	if err != nil || int64(len(data)) > 2*MaxBytes {
		return nil, ErrCorrupt
	}
	return data, nil
}

// writePrivate stages the blob in a temp file, restricts its DACL, syncs it,
// and renames it into place so readers never observe a partial blob.
func (b *dpapiBackend) writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(b.Root, ".dpapi-*.tmp")
	if err != nil {
		return ErrDenied
	}
	temporary := f.Name()
	defer func() { _ = os.Remove(temporary) }()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return ErrUnavailable
	}
	if err := winprivate.RestrictFile(temporary); err != nil {
		_ = f.Close()
		return ErrDenied
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return ErrUnavailable
	}
	if err := f.Close(); err != nil {
		return ErrUnavailable
	}
	if err := os.Rename(temporary, path); err != nil {
		return ErrUnavailable
	}
	if err := syncDirectory(b.Root); err != nil {
		return ErrUnavailable
	}
	return nil
}

func protect(ref string, data []byte) ([]byte, error)   { return dpapi(ref, data, false) }
func unprotect(ref string, data []byte) ([]byte, error) { return dpapi(ref, data, true) }

// dpapi binds the blob to ref as optional entropy and forbids any UI.
// A decrypt failure means the blob was tampered with or moved between
// references; an encrypt failure means the provider is unavailable.
func dpapi(ref string, data []byte, decrypt bool) ([]byte, error) {
	entropy := []byte(ref)
	var in windows.DataBlob
	in.Size = uint32(len(data))
	if len(data) > 0 {
		in.Data = &data[0]
	}
	var entropyBlob windows.DataBlob
	entropyBlob.Size = uint32(len(entropy))
	entropyBlob.Data = &entropy[0]
	var out windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&in, nil, &entropyBlob, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptProtectData(&in, nil, &entropyBlob, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		if decrypt {
			return nil, ErrCorrupt
		}
		return nil, ErrUnavailable
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	result := append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...)
	clear(unsafe.Slice(out.Data, int(out.Size)))
	return result, nil
}
