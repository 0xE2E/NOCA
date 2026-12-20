// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package managedgateway

import (
	"errors"
	"net/url"
	"os"
	"path"
	"strings"
)

// defaultDockerHost is the Docker Desktop named pipe used when DOCKER_HOST is unset.
const defaultDockerHost = "npipe:////./pipe/docker_engine"

// npipePrefix is the canonical Docker Desktop named-pipe endpoint prefix. The
// pipe name follows it and carries no further path separators.
const npipePrefix = "npipe:////./pipe/"

// DockerHost resolves the managed Docker endpoint from the environment,
// defaulting to the Docker Desktop named pipe. Absolute unix:// socket paths
// stay valid for WSL-style setups.
func DockerHost() (string, error) {
	raw := strings.TrimSpace(os.Getenv("DOCKER_HOST"))
	if raw == "" {
		raw = defaultDockerHost
	}
	if !validDockerHost(raw) {
		return "", errors.New("DOCKER_HOST must be a Docker Desktop npipe endpoint or an absolute unix:// endpoint")
	}
	return raw, nil
}

// validDockerHost reports whether host is a valid managed Docker endpoint on
// Windows: a Docker Desktop named pipe or an absolute unix:// socket path.
// Keeping endpoint resolution behind this seam lets a future managed
// container runtime plug in without touching manifest validation.
func validDockerHost(host string) bool {
	if name, ok := strings.CutPrefix(host, npipePrefix); ok && validPipeName(name) {
		return true
	}
	u, err := url.Parse(host)
	return err == nil && u.Scheme == "unix" && path.IsAbs(u.Path)
}

// validPipeName enforces a strict allowlist of [A-Za-z0-9._-] so the pipe
// name cannot smuggle literal or percent-encoded separators, query or
// fragment characters, whitespace, or drive syntax past validation (for
// example docker_engine%2f..%2fother, which a URL-decoding client would
// resolve to a different pipe path). "." and ".." are rejected as well.
func validPipeName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for i := 0; i < len(name); i++ {
		switch c := name[i]; {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '.', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}
