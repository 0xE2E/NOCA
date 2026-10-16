// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package mcpbroker coordinates host-owned MCP permissions without exporting credentials.
package mcpbroker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"github.com/NVIDIA/NemoCUA/internal/localmcp"
)

type Client struct {
	Registry      string
	AgentCommand  string
	Servers       map[string]localmcp.RegistryServer
	VerifyRuntime func(context.Context) error
}

type Error struct{ Code string }

func (e *Error) Error() string { return "MCP broker: " + e.Code }

func New(registry string) (*Client, error) {
	registered, err := localmcp.LoadRegistry(registry)
	if err != nil {
		return nil, err
	}
	servers := make(map[string]localmcp.RegistryServer)
	for name, server := range registered.Servers {
		if localmcp.HostExecution(server) {
			servers[name] = server
		}
	}
	if len(servers) == 0 {
		return nil, nil
	}
	client := &Client{Registry: registry, AgentCommand: "nemocua-agent", Servers: servers}
	path, err := descriptorPath(registry, false)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		var command struct {
			Command string `json:"command"`
		}
		if json.Unmarshal(data, &command) != nil || strings.TrimSpace(command.Command) == "" {
			return nil, errors.New("invalid MCP broker command descriptor")
		}
		client.AgentCommand = command.Command
	}
	return client, nil
}

func SaveCommand(registry, command string) error {
	path, err := descriptorPath(registry, true)
	if err != nil {
		return err
	}
	data, err := json.Marshal(map[string]string{"command": command})
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".command-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func descriptorPath(registry string, create bool) (string, error) {
	directory, err := filepath.Abs(filepath.Join(filepath.Dir(registry), "relay-control"))
	if err != nil {
		return "", err
	}
	if err := rejectLinkedAncestors(directory); err != nil {
		return "", err
	}
	if create {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return "", err
		}
	}
	if info, err := os.Stat(directory); err == nil && (!info.IsDir() || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0) {
		return "", errors.New("MCP broker directory must be private")
	}
	path := filepath.Join(directory, "command.json")
	if info, err := os.Lstat(path); err == nil && (!info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0) {
		return "", errors.New("MCP broker descriptor must be a private regular file")
	}
	return path, nil
}

func rejectLinkedAncestors(directory string) error {
	for entry := directory; ; entry = filepath.Dir(entry) {
		info, err := os.Lstat(entry)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return errors.New("linked MCP broker directory")
		}
		if filepath.Dir(entry) == entry {
			return nil
		}
	}
}

func (c *Client) Run(ctx context.Context, request map[string]any) (map[string]any, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, c.AgentCommand, "--mcp-registry", c.Registry, "mcp-control")
	command.Env = credentials.HostEnvironment()
	command.Stdin = bytes.NewReader(data)
	output, runErr := command.Output()
	var envelope struct {
		OK    bool           `json:"ok"`
		Data  map[string]any `json:"data"`
		Error *Error         `json:"error"`
	}
	if err := json.Unmarshal(output, &envelope); err != nil {
		return nil, fmt.Errorf("install a matching host nemocua-agent with MCP authorization support")
	}
	if !envelope.OK {
		if envelope.Error != nil {
			return nil, envelope.Error
		}
		return nil, errors.New("MCP broker control failed")
	}
	if runErr != nil {
		return nil, errors.New("MCP broker control failed")
	}
	return envelope.Data, nil
}

func Unavailable(err error) bool {
	var failure *Error
	return errors.As(err, &failure) && failure.Code == "mcp_relay_unavailable"
}

func (c *Client) Scope(ctx context.Context, target, task, kind, server string) (map[string]any, error) {
	request := map[string]any{"op": "scope", "target": target, "task": task, "kind": kind}
	if server != "" {
		request["servers"] = []string{server}
	}
	result, err := c.Run(ctx, request)
	if err != nil {
		return nil, err
	}
	if c.VerifyRuntime == nil {
		return nil, errors.New("MCP runtime protection verifier is unavailable")
	}
	if err := c.VerifyRuntime(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) View(ctx context.Context, target, task, requestID string) (map[string]any, error) {
	value, err := c.Run(ctx, map[string]any{"op": "view", "target": target, "task": task, "request_id": requestID})
	if err != nil {
		return nil, err
	}
	batch, _ := value["batch"].(map[string]any)
	return batch, nil
}

func (c *Client) ProtectedCalls(calls []any) []any {
	var result []any
	for _, value := range calls {
		call, ok := value.(map[string]any)
		if !ok {
			continue
		}
		tool, _ := call["tool"].(string)
		for name := range c.Servers {
			if strings.HasPrefix(tool, "mcp_"+name+"_") {
				result = append(result, call)
				break
			}
		}
	}
	return result
}
