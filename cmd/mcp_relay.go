// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"github.com/NVIDIA/NemoCUA/internal/localmcp"
	"github.com/NVIDIA/NemoCUA/internal/mcpbroker"
	"github.com/NVIDIA/NemoCUA/internal/sandbox"
	"github.com/NVIDIA/NemoCUA/internal/sandboxpkg"
	"github.com/spf13/cobra"
)

// Relay lifetime is explicit: keep this command running while sandbox tasks use
// host MCP servers. SSH carries the protocol; no credential is exported.
type mcpRelayOptions struct{ agentCommand string }

func newMCPRelayCommand() *cobra.Command {
	var options mcpRelayOptions
	command := &cobra.Command{Use: "relay <sandbox>", Short: "Serve host MCP connections over the sandbox's managed SSH channel", Args: cobra.ExactArgs(1), RunE: options.run}
	command.Flags().StringVar(&options.agentCommand, "agent-command", "nemocua-agent", "Installed host agent executable (must support mcp-relay)")
	return command
}

func (options *mcpRelayOptions) run(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("registry") {
		return fmt.Errorf("relay uses the default registry synchronized to the sandbox; omit --registry")
	}
	registry, registryPath, err := mcpRegistry(cmd)
	if err != nil {
		return err
	}
	names, err := mcpRelayNames(registry)
	if err != nil {
		return err
	}
	client, err := newHarnessClient(args[0])
	if err != nil {
		return err
	}
	if client.AgentRuntime != sandboxpkg.RuntimeNative {
		return fmt.Errorf("host MCP relay requires a native-agent sandbox")
	}
	if client.MCPBroker == nil || client.MCPBroker.VerifyRuntime == nil {
		return errors.New("MCP runtime protection verifier is unavailable")
	}
	if err := client.MCPBroker.VerifyRuntime(cmd.Context()); err != nil {
		return err
	}
	result, err := client.Runtime.Run(cmd.Context(), "sandbox", "ssh-config", args[0])
	if err != nil {
		return fmt.Errorf("get managed sandbox SSH configuration: %w", err)
	}
	sshConfig, host, cleanup, err := mcpRelaySSHConfig(result.Stdout)
	if err != nil {
		return err
	}
	defer cleanup()
	record, err := sandbox.NewStore(configPathSandboxes()).GetSandbox(args[0])
	if err != nil {
		return err
	}
	if err := mcpbroker.SaveCommand(registryPath, options.agentCommand); err != nil {
		return err
	}
	agentArgs := []string{"--mcp-registry", registryPath, "mcp-relay", "--ssh-config", sshConfig, "--ssh-host", host, "--socket", localmcp.SandboxRelaySocket, "--sandbox", args[0], "--instance", record.OpenShellObjectID}
	for _, name := range names {
		agentArgs = append(agentArgs, "--server", name)
	}
	return runMCPRelayProcess(cmd, options.agentCommand, agentArgs)
}

func runMCPRelayProcess(cmd *cobra.Command, agentCommand string, args []string) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	process := exec.CommandContext(ctx, agentCommand, args...)
	process.Env = credentials.HostEnvironment()
	process.Stdout, process.Stderr = cmd.OutOrStdout(), cmd.ErrOrStderr()
	// Let Python close upstream sessions and its managed SSH child before the
	// fallback kill. Signal cancellation also lets Go's temporary-file defers run.
	process.Cancel = func() error {
		err := process.Process.Signal(os.Interrupt)
		if err != nil && !errors.Is(err, os.ErrProcessDone) {
			return process.Process.Kill() // Windows has no process Interrupt signal.
		}
		return err
	}
	process.WaitDelay = 10 * time.Second
	if err := process.Run(); err != nil {
		if ctx.Err() != nil && cmd.Context().Err() == nil {
			return nil // The user stopped the foreground relay.
		}
		return fmt.Errorf("MCP host relay stopped; verify updated host/sandbox agents and SSH availability: %w", err)
	}
	return nil
}

func mcpRelayNames(registry localmcp.Registry) ([]string, error) {
	if _, err := localmcp.NetworkEndpoints(registry); err != nil {
		return nil, err
	}
	var names []string
	for name, server := range registry.Servers {
		if localmcp.HostExecution(server) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no host MCP registrations require a relay")
	}
	sort.Strings(names)
	return names, nil
}

func mcpRelaySSHConfig(value string) (string, string, func(), error) {
	fields := strings.Fields(value)
	if len(fields) < 2 || fields[0] != "Host" || strings.ContainsAny(fields[1], "*?!") {
		return "", "", nil, fmt.Errorf("invalid managed sandbox SSH configuration")
	}
	directory, err := os.MkdirTemp("", "nemocua-mcp-relay-*")
	if err != nil {
		return "", "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(directory) }
	configPath := filepath.Join(directory, "ssh-config")
	if err := os.WriteFile(configPath, []byte(value), 0o600); err != nil {
		cleanup()
		return "", "", nil, err
	}
	return configPath, fields[1], cleanup, nil
}
