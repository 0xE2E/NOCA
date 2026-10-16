// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/config"
	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"github.com/spf13/cobra"
)

type mcpCheckOptions struct {
	target, agentCommand string
	timeout              int
}

func newMCPCheckCommand() *cobra.Command {
	var options mcpCheckOptions
	command := &cobra.Command{
		Use: "check <name>", Short: "Check one MCP connection and catalog without a model or tool call", Args: cobra.ExactArgs(1),
		RunE: options.run,
	}
	command.Flags().StringVar(&options.target, "sandbox", "", "Check on a native-agent sandbox using its synced registry")
	command.Flags().StringVar(&options.agentCommand, "agent-command", "nemocua-agent", "Installed host agent executable for a local check")
	command.Flags().IntVar(&options.timeout, "timeout", 60, "Connection-check timeout in seconds, 1..300")
	return command
}

func (options *mcpCheckOptions) run(cmd *cobra.Command, args []string) error {
	if options.timeout < 1 || options.timeout > 300 {
		return fmt.Errorf("--timeout must be between 1 and 300 seconds")
	}
	if options.target != "" {
		return options.checkSandbox(cmd, args[0])
	}
	registry, _ := cmd.Flags().GetString("registry")
	if registry == "" {
		registry = config.MCPServersRegistryPath()
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(options.timeout)*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, options.agentCommand, "--mcp-registry", registry, "mcp-check", "--server", args[0])
	process.Env = credentials.HostEnvironment()
	data, runErr := process.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("MCP connection check interrupted or timed out")
	}
	var envelope struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		if errors.Is(runErr, exec.ErrNotFound) {
			return fmt.Errorf("install nemocua-agent on this host or select it with --agent-command")
		}
		return fmt.Errorf("MCP connection check failed without a valid agent response")
	}
	if !envelope.OK && envelope.Error != nil {
		return fmt.Errorf("MCP server %q: %s", args[0], envelope.Error.Code)
	}
	if runErr != nil || !envelope.OK || len(envelope.Data) == 0 {
		return fmt.Errorf("MCP connection check failed")
	}
	return writeJSONPayload(cmd.OutOrStdout(), envelope.Data)
}

func (options *mcpCheckOptions) checkSandbox(cmd *cobra.Command, server string) error {
	if cmd.Flags().Changed("registry") || cmd.Flags().Changed("agent-command") {
		return fmt.Errorf("--sandbox uses the synced registry and installed agent; omit --registry and --agent-command")
	}
	client, err := newHarnessClient(options.target)
	if err != nil {
		return err
	}
	raw, err := client.CheckMCP(cmd.Context(), options.target, server, options.timeout)
	if err != nil {
		return err
	}
	return writeJSONPayload(cmd.OutOrStdout(), raw)
}
