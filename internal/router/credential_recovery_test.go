// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package router

import (
	"context"
	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type credentialRecoveryBackend struct {
	mu      sync.Mutex
	failure error
	key     string
	reads   int
}

func (b *credentialRecoveryBackend) read(ctx context.Context, _ string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reads++
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return []byte(b.key), b.failure
}
func (b *credentialRecoveryBackend) set(key string, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.key, b.failure = key, err
}
func installRecoveryBackend(t *testing.T) *credentialRecoveryBackend {
	t.Helper()
	b := &credentialRecoveryBackend{failure: credentials.ErrLocked}
	previous := readProviderCredential
	readProviderCredential = b.read
	t.Cleanup(func() { readProviderCredential = previous })
	return b
}
func recoveryConfig(endpoint, ref string) Config {
	return Config{Providers: map[string]Provider{"test": {Type: "openai", BaseURL: endpoint, APIKeyRef: ref}}, Routes: map[string]Route{"model": {Provider: "test", Model: "model", Timeout: 10}}}
}

func TestCredentialRecoveryRestoresHealthAndInference(t *testing.T) {
	backend := installRecoveryBackend(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer recovered-key" {
			t.Error("credential not forwarded")
		}
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer upstream.Close()
	proxy := NewProxy(recoveryConfig(upstream.URL, "ref"))
	if getHealth(proxy).Code != http.StatusServiceUnavailable {
		t.Fatal("locked provider reported healthy")
	}
	backend.set("recovered-key", nil)
	if response := postJSON(proxy, "/v1/chat/completions", `{"model":"model","messages":[{"role":"user","content":"test"}]}`); response.Code != http.StatusOK {
		t.Fatal(response.Code, response.Body.String())
	}
	if getHealth(proxy).Code != http.StatusOK {
		t.Fatal("health did not recover")
	}
	backend.mu.Lock()
	reads := backend.reads
	backend.mu.Unlock()
	for range 3 {
		getHealth(proxy)
	}
	backend.mu.Lock()
	defer backend.mu.Unlock()
	if backend.reads != reads {
		t.Fatal("successful credential not cached")
	}
}

func TestCredentialRecoveryKeepsOldSnapshotUntilReloadReady(t *testing.T) {
	backend := installRecoveryBackend(t)
	backend.set("old-key", nil)
	proxy := NewProxy(recoveryConfig("http://old.invalid", "old"))
	backend.set("", credentials.ErrUnavailable)
	proxy.ReloadConfig(recoveryConfig("http://new.invalid", "new"))
	if proxy.config.Providers["test"].BaseURL != "http://old.invalid" {
		t.Fatal("failed reload replaced working configuration")
	}
	backend.set("new-key", nil)
	var group sync.WaitGroup
	for range 12 {
		group.Go(func() { getHealth(proxy) })
	}
	group.Wait()
	if getHealth(proxy).Code != http.StatusOK {
		t.Fatal("reload did not recover")
	}
	if provider := proxy.config.Providers["test"]; provider.BaseURL != "http://new.invalid" || provider.resolvedAPIKey != "new-key" {
		t.Fatal("recovered snapshot not published")
	}
	backend.set("rotated-key", nil)
	proxy.ReloadConfig(recoveryConfig("http://new.invalid", "new"))
	if proxy.config.Providers["test"].resolvedAPIKey != "rotated-key" {
		t.Fatal("explicit rotation not applied")
	}
}
