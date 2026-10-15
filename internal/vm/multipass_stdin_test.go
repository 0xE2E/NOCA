// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package vm

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type stdinCommandRunner struct {
	recordingCommandRunner
	input string
	err   error
}

func (r *stdinCommandRunner) RunWithStdin(_ context.Context, input io.Reader, name string, args ...string) (string, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return "", err
	}
	r.input = string(data)
	r.calls = append(r.calls, commandCall{Name: name, Args: append([]string(nil), args...)})
	return "", r.err
}

func TestMultipassCredentialScriptUsesStdinAndSuppressesSensitiveDiagnostics(t *testing.T) {
	const secret = "distinctive-multipass-password"
	script := guestPasswordSetupCommand("ubuntu", secret)
	for _, fail := range []bool{false, true} {
		runner := &stdinCommandRunner{}
		if fail {
			runner.err = errors.New(script + base64.StdEncoding.EncodeToString([]byte(secret)))
		}
		client := &MultipassClient{Runner: runner}
		err := client.ExecWithStdin(context.Background(), "vm-test", script, "bash", "-s")
		if (err != nil) != fail {
			t.Fatalf("failure = %t, err = %v", fail, err)
		}
		if err != nil && strings.Contains(err.Error(), secret) {
			t.Fatal("credential-bearing command error leaked its input")
		}
		if runner.input != script+"\n" || strings.Join(runner.calls[0].Args, " ") != "exec vm-test -- bash -s" {
			t.Fatal("script was not delivered only through stdin")
		}
	}
}

func TestMultipassCredentialStdinRequiresSupportingRunner(t *testing.T) {
	runner := &recordingCommandRunner{}
	client := &MultipassClient{Runner: runner}
	if err := client.ExecWithStdin(context.Background(), "vm-test", "private", "bash", "-s"); err == nil || len(runner.calls) != 0 {
		t.Fatal("unsupported runner must fail without falling back to argv")
	}
}

func TestMultipassCredentialScriptSubprocessDoesNotExposeInput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("subprocess fixture uses a POSIX shell")
	}
	dir := t.TempDir()
	fixture := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$MULTIPASS_ARG_TRACE\"\ncat >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "multipass"), []byte(fixture), 0o700); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "args")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("MULTIPASS_ARG_TRACE", trace)
	const secret = "secret-from-private-stdin"
	err := NewMultipassClient().ExecWithStdin(context.Background(), "vm-fixture", secret, "bash", "-s")
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("expected failure without leaking input: %v", err)
	}
	args, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	if string(args) != "exec\nvm-fixture\n--\nbash\n-s\n" {
		t.Fatalf("unexpected subprocess arguments: %s", args)
	}
}
