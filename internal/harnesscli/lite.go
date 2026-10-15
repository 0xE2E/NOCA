// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package harnesscli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/NVIDIA/NemoCUA/internal/sandboxpkg"
)

const (
	// liteDefaultTimeout matches the agent's default service request timeout.
	liteDefaultTimeout = 60
	// liteExecMargin covers agent start-up around the service request.
	liteExecMargin = 30
)

// nativeLite runs one of the native agent's lite-* commands.
func (c *Client) nativeLite(ctx context.Context, target string, timeout int, args ...string) (json.RawMessage, error) {
	result, err := c.nativeExec(ctx, target, timeout, "", args...)
	var native *nativeError
	// Only an unknown lite-* command means the image predates Lite; other argument
	// errors are the caller's.
	if errors.As(err, &native) && native.Code == "invalid_arguments" && strings.Contains(native.Message, "invalid choice: 'lite-") {
		return nil, errors.New("the sandbox's nemocua-agent image does not support Lite mode; recreate the sandbox with a newer agent image")
	}
	if err != nil {
		return nil, err
	}
	return json.RawMessage(result.Stdout), nil
}

// legacyLite runs the NeMoCUA agent's run_lite.py in sandboxes created before
// Lite moved to the native agent. Such sandboxes are deprecated.
func (c *Client) legacyLite(ctx context.Context, target string, args ...string) (json.RawMessage, error) {
	if c.AgentRuntime == sandboxpkg.RuntimeCodex {
		return nil, nativeUnsupported("Lite commands")
	}
	result, err := c.Runtime.Run(ctx, liteExecArgs(target, args...)...)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(strings.TrimSpace(result.Stdout)), nil
}

func errLegacyLite(command string) error {
	return fmt.Errorf("%s requires a Lite sandbox on the native agent; recreate this legacy sandbox with `nemocua sandbox create --lite`", command)
}
