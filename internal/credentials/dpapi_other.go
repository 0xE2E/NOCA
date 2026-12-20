// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package credentials

import "context"

// dpapiUnsupported keeps the windows-dpapi backend name resolvable on every
// host so configuration stays valid, while every operation fails closed with
// ErrUnsupported off Windows. Linux and macOS keep their secret-service and
// systemd defaults unchanged.
type dpapiUnsupported struct{}

func newDPAPIBackend(string) Backend { return dpapiUnsupported{} }

// defaultBackendName is the implicit credential backend on non-Windows hosts.
func defaultBackendName() string { return "secret-service" }

// newDefaultBackend probes the host backend before its first store persists.
func newDefaultBackend(string) Backend { return newSecretService() }

func (dpapiUnsupported) Probe(context.Context) error { return ErrUnsupported }
func (dpapiUnsupported) Create(context.Context, string, []byte) error {
	return ErrUnsupported
}
func (dpapiUnsupported) Read(context.Context, string) ([]byte, error) {
	return nil, ErrUnsupported
}
func (dpapiUnsupported) Delete(context.Context, string) error { return ErrUnsupported }
