// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package managedgateway

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// defaultDockerHost is the Docker Engine endpoint used when DOCKER_HOST is unset.
const defaultDockerHost = "unix:///var/run/docker.sock"

// DockerHost resolves the managed Docker endpoint from the environment,
// defaulting to the local Docker Engine socket.
func DockerHost() (string, error) {
	raw := strings.TrimSpace(os.Getenv("DOCKER_HOST"))
	if raw == "" {
		raw = defaultDockerHost
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "unix" || !filepath.IsAbs(u.Path) {
		return "", errors.New("DOCKER_HOST must be an absolute unix:// endpoint")
	}
	return "unix://" + filepath.Clean(u.Path), nil
}

// validDockerHost reports whether host is a valid managed Docker endpoint: an
// absolute unix:// socket path.
func validDockerHost(host string) bool {
	u, err := url.Parse(host)
	return err == nil && u.Scheme == "unix" && filepath.IsAbs(u.Path)
}
