// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandboxpkg

import (
	"os/exec"
	"runtime"
	"testing"
)

// pythonCommand selects a Python interpreter. Windows installs commonly
// expose it as "python" rather than "python3", so fall back to it there.
func pythonCommand(t *testing.T) string {
	t.Helper()
	names := []string{"python3"}
	if runtime.GOOS == "windows" {
		names = append(names, "python")
	}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	t.Fatalf("no Python interpreter found among %v", names)
	return ""
}

func TestCodexSignalAdapterPreservesChildCleanup(t *testing.T) {
	const script = `import runpy, signal, types
if not hasattr(signal, "SIGKILL"):
    signal = types.SimpleNamespace(SIGKILL=9, SIGTERM=signal.SIGTERM)
adapt=runpy.run_path('assets/prepare_codex_runtime.py')['adapt']
source='''def stop(process, child, force):
    child.create_time()
    child.send_signal(signal.SIGKILL if force else signal.SIGTERM)
    try:
        if True:
            os.killpg(process.pid, signal.SIGKILL if force else signal.SIGTERM)
    except ProcessLookupError:
        pass
'''
namespace={'signal':signal}
assert adapt(adapt(source)) == adapt(source)
exec(adapt(source),namespace)
class Process:
    def __init__(self, exited):
        self.returncode=0 if exited else None
        self.signals=[]
        self.identified=False
    def create_time(self):
        self.identified=True
    def send_signal(self, sig):
        self.signals.append(sig)
for exited in (False, True):
    for force in (False, True):
        parent,child=Process(exited),Process(False)
        namespace['stop'](parent,child,force)
        expected=signal.SIGKILL if force else signal.SIGTERM
        assert parent.signals==([] if exited else [expected])
        assert child.identified and child.signals==[expected]
for invalid in ('',source+source,source.replace('child.create_time()', 'pass')):
    try:
        adapt(invalid)
    except ValueError:
        continue
    raise AssertionError('unexpected source accepted')
`
	output, err := exec.Command(pythonCommand(t), "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("Codex signal adaptation: %v\n%s", err, output)
	}
}
