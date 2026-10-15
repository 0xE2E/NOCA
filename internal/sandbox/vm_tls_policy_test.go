// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import (
	"fmt"
	"strings"
	"testing"
)

func TestPatchSandboxVMTLSPolicyAddsSkipAndPreservesUnrelatedPolicy(t *testing.T) {
	input := []byte(`version: 1
filesystem_policy:
  include_workdir: true
network_policies:
  computer:
    name: computer
    endpoints: [{host: 10.0.0.20, port: 8000, protocol: rest}]
    binaries: [{path: "*"}]
  browser:
    name: browser
    endpoints: [{host: 10.0.0.20, port: 8001, protocol: rest}]
    binaries: [{path: /usr/local/bin/python*}]
  terminal:
    name: terminal
    endpoints: [{host: 10.0.0.20, port: 8002, protocol: rest}]
    binaries: [{path: /usr/local/bin/python*}]
  unrelated:
    name: unrelated
    endpoints: [{host: example.com, port: 443}]
    binaries: [{path: /usr/bin/curl}]
`)

	patched, changed, err := patchSandboxVMTLSPolicy(input, "10.0.0.20")
	if err != nil {
		t.Fatalf("patchSandboxVMTLSPolicy() error = %v", err)
	}
	if !changed {
		t.Fatal("patchSandboxVMTLSPolicy() changed = false, want true")
	}
	if got := strings.Count(string(patched), "tls: skip"); got != 3 {
		t.Fatalf("patched policy has %d tls: skip entries, want 3:\n%s", got, patched)
	}
	for _, want := range []string{"filesystem_policy:", "example.com", "port: 8000"} {
		if !strings.Contains(string(patched), want) {
			t.Fatalf("patched policy missing %q:\n%s", want, patched)
		}
	}

	second, changed, err := patchSandboxVMTLSPolicy(patched, "10.0.0.20")
	if err != nil {
		t.Fatalf("second patchSandboxVMTLSPolicy() error = %v", err)
	}
	if changed {
		t.Fatal("second patchSandboxVMTLSPolicy() changed = true, want idempotent false")
	}
	if string(second) != string(patched) {
		t.Fatal("idempotent patch changed policy bytes")
	}
}

func TestPatchSandboxVMTLSPolicyRequiresAllHTTPSServiceEndpoints(t *testing.T) {
	for _, test := range []struct {
		missingPort  int
		presentPorts [2]int
	}{
		{8000, [2]int{8001, 8002}},
		{8001, [2]int{8000, 8002}},
		{8002, [2]int{8000, 8001}},
	} {
		t.Run(fmt.Sprintf("missing_%d", test.missingPort), func(t *testing.T) {
			input := []byte(fmt.Sprintf(`version: 1
network_policies:
  services:
    name: services
    endpoints:
      - {host: 10.0.0.20, port: %d, protocol: rest}
      - {host: 10.0.0.20, port: %d, protocol: rest}
    binaries: [{path: "*"}]
`, test.presentPorts[0], test.presentPorts[1]))

			_, _, err := patchSandboxVMTLSPolicy(input, "10.0.0.20")
			want := fmt.Sprintf("active sandbox policy is missing VM service endpoint 10.0.0.20:%d", test.missingPort)
			if err == nil || err.Error() != want {
				t.Fatalf("patchSandboxVMTLSPolicy() error = %v, want %q", err, want)
			}
		})
	}
}
