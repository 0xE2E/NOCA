// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package scriptsh

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fcntlStub stands in for the POSIX fcntl module that Windows Python lacks.
// Windows has no flock(2); msvcrt byte-range locking approximates the
// advisory serialization the generated transaction scripts expect. The
// generated payload exercises config rewriting, not lock enforcement.
const fcntlStub = `import msvcrt

LOCK_SH = 1
LOCK_EX = 2
LOCK_NB = 4
LOCK_UN = 8


def flock(fd, operation):
    handle = fd.fileno() if hasattr(fd, "fileno") else fd
    try:
        if operation & LOCK_UN:
            msvcrt.locking(handle, msvcrt.LK_UNLK, 1)
        elif operation & LOCK_EX:
            msvcrt.locking(handle, msvcrt.LK_LOCK, 1)
    except OSError:
        pass
    return 0
`

// innerDispatch is the generated transaction's shell dispatch, and
// innerDispatchFile is its Windows replacement. Windows Python builds the
// child command line with list2cmdline, and the shell's command-line parse
// then halves backslash runs inside the -c argument, corrupting the awk
// payload. Delivering the inner command through a file preserves it
// byte-for-byte, exactly as the Linux container does via direct argv.
const (
	innerDispatch     = `result=subprocess.run(["sh","-c",sys.argv[2]],env=dict(os.environ,NOCA_CONFIG=str(p)),capture_output=True)`
	innerDispatchFile = `_fd,_nm=tempfile.mkstemp(suffix=".sh")
os.write(_fd,sys.argv[2].encode())
os.close(_fd)
result=subprocess.run(["sh",_nm],env=dict(os.environ,NOCA_CONFIG=str(p)),capture_output=True)
os.unlink(_nm)`
)

// Command returns a command that runs args under a POSIX shell on Windows.
// The generated payload is python3 + awk + sh, but Windows hosts commonly
// lack python3 and Windows Python has no fcntl module, so the command
// receives a PATH shim that maps python3 onto the host interpreter, a
// PYTHONPATH entry providing the fcntl stub, and file-based script delivery
// so no command-line layer can mangle backslashes. Tests skip cleanly when
// no shell or interpreter is available.
func Command(t *testing.T, ctx context.Context, args ...string) *exec.Cmd {
	t.Helper()
	if len(args) == 0 {
		t.Fatal("scriptsh requires a script argument")
	}
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skipf("a POSIX shell (sh) is required to run generated config scripts: %v", err)
	}
	dir := t.TempDir()
	env := withoutEnv(os.Environ(), "PATH", "PYTHONPATH")
	if _, err := exec.LookPath("python3"); err != nil {
		interp, err := exec.LookPath("python")
		if err != nil {
			t.Skipf("python3 or python is required to run generated config scripts: %v", err)
		}
		// MSYS-style shells execute an extensionless script through its
		// shebang; quoting keeps interpreter paths containing spaces intact.
		shim := "#!/bin/sh\nexec \"" + filepath.ToSlash(interp) + "\" \"$@\"\n"
		if err := os.WriteFile(filepath.Join(dir, "python3"), []byte(shim), 0o755); err != nil {
			t.Fatalf("write python3 shim: %v", err)
		}
		env = append(env, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	if err := os.WriteFile(filepath.Join(dir, "fcntl.py"), []byte(fcntlStub), 0o644); err != nil {
		t.Fatalf("write fcntl stub: %v", err)
	}
	pythonPath := dir
	if existing := os.Getenv("PYTHONPATH"); existing != "" {
		pythonPath = dir + string(os.PathListSeparator) + existing
	}
	env = append(env, "PYTHONPATH="+pythonPath)

	script := args[len(args)-1]
	if !strings.Contains(script, innerDispatch) {
		t.Fatal("generated script lacks the expected transaction shell dispatch")
	}
	scriptPath := filepath.Join(dir, "script.sh")
	rewritten := strings.Replace(script, innerDispatch, innerDispatchFile, 1)
	if err := os.WriteFile(scriptPath, []byte(rewritten), 0o644); err != nil {
		t.Fatalf("write config script: %v", err)
	}

	// Rebuild the shell arguments: drop the -c command-string flag, keep any
	// remaining flags such as -l, and run the script file.
	shArgs := make([]string, 0, len(args))
	for _, flag := range args[:len(args)-1] {
		if trimmed := strings.ReplaceAll(flag, "c", ""); trimmed != "" {
			shArgs = append(shArgs, trimmed)
		}
	}
	cmd := exec.CommandContext(ctx, shell, append(shArgs, scriptPath)...)
	cmd.Env = env
	return cmd
}

// withoutEnv drops case-insensitive key matches so the appended replacement
// entries are the only occurrences in the child environment.
func withoutEnv(environ []string, keys ...string) []string {
	result := make([]string, 0, len(environ))
	for _, entry := range environ {
		separator := strings.IndexByte(entry, '=')
		if separator < 0 {
			result = append(result, entry)
			continue
		}
		drop := false
		for _, key := range keys {
			if strings.EqualFold(entry[:separator], key) {
				drop = true
				break
			}
		}
		if !drop {
			result = append(result, entry)
		}
	}
	return result
}
