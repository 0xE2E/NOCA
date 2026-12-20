// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package cmd

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NVIDIA/NOCA/internal/credentials"
)

func TestCredentialCLIWindowsDPAPIRoundTrip(t *testing.T) {
	root := t.TempDir()
	factory := func() *credentials.Store { return &credentials.Store{Root: root} }
	const secret = "cli-dpapi-secret-value"

	var putOut bytes.Buffer
	put := newCredentialPutCommand(factory)
	put.SetIn(strings.NewReader(secret + "\n"))
	put.SetOut(&putOut)
	put.SetErr(&bytes.Buffer{})
	put.SetArgs([]string{"--resource", "cli-dpapi-resource"})
	if err := put.Execute(); err != nil {
		t.Fatal(err)
	}
	var result map[string]string
	if err := json.Unmarshal(putOut.Bytes(), &result); err != nil {
		t.Fatalf("put output %q: %v", putOut.String(), err)
	}
	ref := result["reference"]
	if !credentials.ValidReference(ref) {
		t.Fatalf("invalid reference %q", ref)
	}

	cfg, err := factory().Configuration()
	if err != nil || cfg.Backend != "windows-dpapi" {
		t.Fatalf("config = %+v, err = %v; want windows-dpapi", cfg, err)
	}

	var readOut bytes.Buffer
	read := newCredentialReadCommand(factory)
	read.SetOut(&readOut)
	read.SetErr(&bytes.Buffer{})
	read.SetArgs([]string{"--raw", ref})
	if err := read.Execute(); err != nil {
		t.Fatal(err)
	}
	if readOut.String() != secret {
		t.Fatalf("read = %q, want %q", readOut.String(), secret)
	}
}
