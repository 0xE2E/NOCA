// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package router

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/NVIDIA/NemoCUA/internal/credentials"
)

var defaultBaseURLs = map[string]string{
	"nvidia":    "https://inference-api.nvidia.com",
	"nvcf":      "https://api.nvcf.nvidia.com",
	"openai":    "https://api.openai.com",
	"anthropic": "https://api.anthropic.com",
}

func DefaultBaseURL(providerType string) string {
	return defaultBaseURLs[providerType]
}

func ResolveBaseURL(p Provider) (string, error) {
	if p.BaseURL != "" {
		return p.BaseURL, nil
	}
	base := DefaultBaseURL(p.Type)
	if base == "" {
		if p.Type == "local" {
			return "", fmt.Errorf("provider type \"local\" requires an explicit base_url")
		}
		return "", fmt.Errorf("no default base URL for provider type %q and no base_url configured", p.Type)
	}
	return base, nil
}

func ResolveAPIKey(p Provider) (string, error) {
	if p.APIKeyRef != "" {
		if p.APIKeyEnv != "" {
			return "", credentials.ErrConflict
		}
		if p.credentialLoaded {
			return p.resolvedAPIKey, p.credentialError
		}
		value, err := credentials.Default().Read(context.Background(), p.APIKeyRef)
		if err == nil && strings.ContainsAny(string(value), "\r\n\x00") {
			return "", credentials.ErrCorrupt
		}
		return string(value), err
	}
	if p.APIKeyEnv == "" {
		return "", nil // no key needed (e.g. local providers)
	}
	key := os.Getenv(p.APIKeyEnv)
	if key == "" {
		return "", &ErrCredentialsMissing{EnvVar: p.APIKeyEnv}
	}
	return key, nil
}

// ErrCredentialsMissing indicates a required API key env var is not set.
type ErrCredentialsMissing struct {
	EnvVar string
}

func (e *ErrCredentialsMissing) Error() string {
	return fmt.Sprintf("environment variable %q is not set", e.EnvVar)
}

// prepareCredentials resolves saved references once per runtime snapshot.
func prepareCredentials(cfg Config) (Config, error) {
	providers := make(map[string]Provider, len(cfg.Providers))
	var first error
	for name, p := range cfg.Providers {
		if p.APIKeyRef != "" {
			p.credentialLoaded = false
			p.resolvedAPIKey = ""
			p.credentialError = nil
			p.resolvedAPIKey, p.credentialError = ResolveAPIKey(p)
			p.credentialLoaded = true
			if p.credentialError != nil && first == nil {
				first = p.credentialError
			}
		}
		providers[name] = p
	}
	cfg.Providers = providers
	return cfg, first
}
