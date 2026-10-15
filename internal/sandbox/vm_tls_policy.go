// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import (
	"context"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

var vmTLSServicePorts = []int{8000, 8001, 8002}

func (l *Linker) reconcileSandboxVMTLSPolicy(ctx context.Context, runtime ConfigRuntime, sandboxID, host string, enabled bool) error {
	if !enabled {
		return nil
	}
	result, err := runtime.Run(ctx, "policy", "get", sandboxID, "--base")
	if err != nil {
		return fmt.Errorf("read active policy: %w", err)
	}
	policyYAML := extractPolicyYAML(result.Stdout)
	if strings.TrimSpace(policyYAML) == "" {
		return fmt.Errorf("read active policy: empty policy output")
	}
	patched, changed, err := patchSandboxVMTLSPolicy([]byte(policyYAML), host)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	return applySandboxPolicy(ctx, runtime, sandboxID, patched, "nemocua-vm-tls-policy-*.yaml")
}

func patchSandboxVMTLSPolicy(input []byte, host string) ([]byte, bool, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, false, fmt.Errorf("VM service host is required")
	}

	document, networkPolicies, err := decodeSandboxNetworkPolicies(input)
	if err != nil {
		return nil, false, err
	}
	changed, err := patchSandboxNetworkPolicies(networkPolicies, host)
	if err != nil {
		return nil, false, err
	}
	if !changed {
		return input, false, nil
	}
	output, err := yaml.Marshal(document)
	if err != nil {
		return nil, false, fmt.Errorf("encode active sandbox policy: %w", err)
	}
	return output, true, nil
}

func decodeSandboxNetworkPolicies(input []byte) (*yaml.Node, *yaml.Node, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(input, &document); err != nil {
		return nil, nil, fmt.Errorf("decode active sandbox policy: %w", err)
	}
	if document.Kind != yaml.DocumentNode || len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("active sandbox policy root must be a mapping")
	}
	root := document.Content[0]
	index, err := yamlMappingKeyIndex(root, "network_policies")
	if err != nil {
		return nil, nil, fmt.Errorf("active sandbox policy root: %w", err)
	}
	if index < 0 {
		return nil, nil, fmt.Errorf("active sandbox policy has no network_policies")
	}
	networkPolicies := root.Content[index+1]
	if networkPolicies.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("active sandbox policy network_policies must be a mapping")
	}
	return &document, networkPolicies, nil
}

func patchSandboxNetworkPolicies(networkPolicies *yaml.Node, host string) (bool, error) {
	found := make(map[int]bool, len(vmTLSServicePorts))
	changed := false
	for i := 1; i < len(networkPolicies.Content); i += 2 {
		policyChanged, err := patchSandboxNetworkPolicy(networkPolicies.Content[i], host, found)
		if err != nil {
			return false, err
		}
		changed = changed || policyChanged
	}
	for _, port := range vmTLSServicePorts {
		if !found[port] {
			return false, fmt.Errorf("active sandbox policy is missing VM service endpoint %s:%d", host, port)
		}
	}
	return changed, nil
}

func patchSandboxNetworkPolicy(policy *yaml.Node, host string, found map[int]bool) (bool, error) {
	if policy.Kind != yaml.MappingNode {
		return false, nil
	}
	index, err := yamlMappingKeyIndex(policy, "endpoints")
	if err != nil {
		return false, fmt.Errorf("active sandbox network policy: %w", err)
	}
	if index < 0 {
		return false, nil
	}
	endpoints := policy.Content[index+1]
	if endpoints.Kind != yaml.SequenceNode {
		return false, fmt.Errorf("active sandbox network policy endpoints must be a sequence")
	}
	changed := false
	for _, endpoint := range endpoints.Content {
		endpointChanged, err := patchSandboxVMEndpoint(endpoint, host, found)
		if err != nil {
			return false, err
		}
		changed = changed || endpointChanged
	}
	return changed, nil
}

func patchSandboxVMEndpoint(endpoint *yaml.Node, host string, found map[int]bool) (bool, error) {
	if endpoint.Kind != yaml.MappingNode {
		return false, nil
	}
	endpointHost, endpointPort, err := sandboxPolicyEndpointAddress(endpoint)
	if err != nil {
		return false, err
	}
	if endpointHost != host || !containsInt(vmTLSServicePorts, endpointPort) {
		return false, nil
	}
	found[endpointPort] = true
	index, err := yamlMappingKeyIndex(endpoint, "tls")
	if err != nil {
		return false, fmt.Errorf("active sandbox network endpoint: %w", err)
	}
	if index >= 0 {
		if endpoint.Content[index+1].Value == "skip" {
			return false, nil
		}
		endpoint.Content[index+1] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "skip"}
		return true, nil
	}
	endpoint.Content = append(endpoint.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "tls"},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "skip"},
	)
	return true, nil
}

func sandboxPolicyEndpointAddress(endpoint *yaml.Node) (string, int, error) {
	hostIndex, err := yamlMappingKeyIndex(endpoint, "host")
	if err != nil {
		return "", 0, fmt.Errorf("active sandbox network endpoint: %w", err)
	}
	portIndex, err := yamlMappingKeyIndex(endpoint, "port")
	if err != nil {
		return "", 0, fmt.Errorf("active sandbox network endpoint: %w", err)
	}
	if hostIndex < 0 || portIndex < 0 {
		return "", 0, nil
	}
	var port int
	if err := endpoint.Content[portIndex+1].Decode(&port); err != nil {
		return "", 0, fmt.Errorf("decode active sandbox network endpoint port: %w", err)
	}
	return strings.TrimSpace(endpoint.Content[hostIndex+1].Value), port, nil
}

func containsInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func applySandboxPolicy(ctx context.Context, runtime ConfigRuntime, sandboxID string, policy []byte, tempPattern string) error {
	policyFile, err := os.CreateTemp("", tempPattern)
	if err != nil {
		return fmt.Errorf("create temporary policy: %w", err)
	}
	policyPath := policyFile.Name()
	defer func() {
		_ = os.Remove(policyPath)
	}()

	if _, err := policyFile.Write(policy); err != nil {
		_ = policyFile.Close()
		return fmt.Errorf("write temporary policy: %w", err)
	}
	if err := policyFile.Close(); err != nil {
		return fmt.Errorf("close temporary policy: %w", err)
	}
	if _, err := runtime.Run(ctx, "policy", "set", "--policy", policyPath, "--wait", sandboxID); err != nil {
		return err
	}
	return nil
}
