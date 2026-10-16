// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"github.com/NVIDIA/NemoCUA/internal/localmcp"
	"github.com/spf13/cobra"
)

type mcpLoginOptions struct {
	clientID, agentCommand, callbackHost string
	scopes                               []string
	callbackPort, timeout                int
	force                                bool
}

func newMCPLoginCommand() *cobra.Command {
	var options mcpLoginOptions
	command := &cobra.Command{
		Use: "login <name>", Short: "Authenticate an MCP server in this host's browser",
		Args: cobra.ExactArgs(1),
		RunE: options.run,
	}
	command.Flags().StringVar(&options.clientID, "client-id", "", "OAuth client ID if the server requires a pre-registered client")
	command.Flags().StringArrayVar(&options.scopes, "scope", nil, "OAuth scope to request; repeatable")
	command.Flags().IntVar(&options.callbackPort, "callback-port", 0, "Loopback callback port; 0 chooses an available port")
	command.Flags().StringVar(&options.callbackHost, "callback-host", "127.0.0.1", "Loopback callback host: localhost, 127.0.0.1 or ::1")
	command.Flags().IntVar(&options.timeout, "timeout", 300, "Seconds to complete browser sign-in, 1..1000")
	command.Flags().BoolVar(&options.force, "force", false, "Clear this registration's saved credentials before sign-in")
	command.Flags().StringVar(&options.agentCommand, "agent-command", "nemocua-agent", "Installed host agent executable")
	return command
}

func (options *mcpLoginOptions) run(cmd *cobra.Command, args []string) error {
	if options.timeout < 1 || options.timeout > 1000 {
		return fmt.Errorf("--timeout must be between 1 and 1000 seconds")
	}
	registry, path, err := mcpRegistry(cmd)
	if err != nil {
		return err
	}
	server, ok := registry.Servers[args[0]]
	if !ok {
		return fmt.Errorf("MCP server %q is not registered", args[0])
	}
	if server.OAuth == nil {
		server.OAuth = &localmcp.OAuthConfig{}
	}
	if cmd.Flags().Changed("client-id") {
		server.OAuth.ClientID = options.clientID
	}
	if cmd.Flags().Changed("scope") {
		server.OAuth.Scopes = options.scopes
	}
	if cmd.Flags().Changed("callback-port") {
		server.OAuth.CallbackPort = options.callbackPort
	}
	if cmd.Flags().Changed("callback-host") {
		server.OAuth.CallbackHost = options.callbackHost
	}
	if err := localmcp.ValidateServer(args[0], server); err != nil {
		return err
	}
	registry.Servers[args[0]] = server
	if err := localmcp.SaveRegistry(path, registry); err != nil {
		return err
	}
	agentArgs := []string{"--mcp-registry", path, "mcp-login", "--server", args[0], "--timeout", fmt.Sprint(options.timeout)}
	if options.force {
		agentArgs = append(agentArgs, "--force")
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(options.timeout+5)*time.Second)
	defer cancel()
	return runMCPAuthAgent(ctx, cmd, options.agentCommand, agentArgs)
}

func newMCPLogoutCommand() *cobra.Command {
	var agentCommand string
	command := &cobra.Command{Use: "logout <name>", Short: "Clear this host's saved MCP OAuth credentials", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, path, err := mcpRegistry(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			return runMCPAuthAgent(ctx, cmd, agentCommand, []string{"--mcp-registry", path, "mcp-logout", "--server", args[0]})
		},
	}
	command.Flags().StringVar(&agentCommand, "agent-command", "nemocua-agent", "Installed host agent executable")
	return command
}

type mcpAuthMessage struct {
	Event            string          `json:"event"`
	AuthorizationURL string          `json:"authorization_url"`
	Opened           *bool           `json:"opened"`
	OK               bool            `json:"ok"`
	Data             json.RawMessage `json:"data"`
	Error            *struct {
		Code string `json:"code"`
	} `json:"error"`
}

func safeAuthorizationURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" || strings.ContainsAny(value, "\r\n") {
		return false
	}
	loopbackHTTP := parsed.Scheme == "http" && (parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "localhost" || parsed.Hostname() == "::1")
	if parsed.Scheme != "https" && !loopbackHTTP {
		return false
	}
	for key := range parsed.Query() {
		switch strings.ToLower(key) {
		case "access_token", "refresh_token", "id_token", "client_secret", "code", "code_verifier":
			return false
		}
	}
	return true
}

func runMCPAuthAgent(ctx context.Context, cmd *cobra.Command, agentCommand string, args []string) error {
	process := exec.CommandContext(ctx, agentCommand, args...)
	process.Env = credentials.HostEnvironment()
	stdout, err := process.StdoutPipe()
	if err != nil {
		return fmt.Errorf("cannot read MCP authentication response")
	}
	if err := process.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("install nemocua-agent on this host or select it with --agent-command")
		}
		return fmt.Errorf("cannot start MCP authentication agent")
	}
	decoder := json.NewDecoder(io.LimitReader(stdout, 1<<20))
	result, decodeErr := readMCPAuthResponse(cmd, decoder)
	if decodeErr != nil {
		_ = process.Process.Kill()
	}
	runErr := process.Wait()
	if ctx.Err() != nil {
		return fmt.Errorf("MCP authentication interrupted or timed out")
	}
	if decodeErr != nil || result == nil {
		return fmt.Errorf("MCP authentication failed without a valid agent response")
	}
	if !result.OK && result.Error != nil {
		return fmt.Errorf("MCP authentication failed: %s", result.Error.Code)
	}
	if runErr != nil || !result.OK || len(result.Data) == 0 {
		return fmt.Errorf("MCP authentication failed")
	}
	return writeJSONPayload(cmd.OutOrStdout(), result.Data)
}

func readMCPAuthResponse(cmd *cobra.Command, decoder *json.Decoder) (*mcpAuthMessage, error) {
	var result *mcpAuthMessage
	for {
		var message mcpAuthMessage
		err := decoder.Decode(&message)
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil {
			return nil, err
		}
		switch message.Event {
		case "mcp_oauth_authorize":
			if err := writeMCPAuthorization(cmd, message); err != nil {
				return nil, err
			}
		case "mcp_oauth_browser_status":
			if err := writeMCPBrowserStatus(cmd, message); err != nil {
				return nil, err
			}
		case "":
			result = &message
		default:
			return nil, fmt.Errorf("unexpected authentication response")
		}
	}
}

func writeMCPAuthorization(cmd *cobra.Command, message mcpAuthMessage) error {
	if !safeAuthorizationURL(message.AuthorizationURL) {
		return fmt.Errorf("invalid OAuth authorization URL")
	}
	_, err := fmt.Fprintf(cmd.ErrOrStderr(), "Complete sign-in in your browser. If it did not open, visit:\n%s\n", message.AuthorizationURL)
	return err
}

func writeMCPBrowserStatus(cmd *cobra.Command, message mcpAuthMessage) error {
	if message.Opened == nil {
		return fmt.Errorf("invalid browser launch response")
	}
	status := "Browser launch requested; waiting for sign-in.\n"
	if !*message.Opened {
		status = "Could not open the browser automatically. Open the sign-in URL above to continue.\n"
	}
	_, err := fmt.Fprint(cmd.ErrOrStderr(), status)
	return err
}
