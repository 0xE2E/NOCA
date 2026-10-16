// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandboxcfg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/NVIDIA/NemoCUA/internal/openshell"
)

type inputRunner interface {
	RunWithInput(context.Context, io.Reader, ...string) (openshell.Result, error)
}

// SetSecureNativeServices delivers token bytes exclusively over stdin. Only the
// private tmpfs path is saved in TOML; the script first checks agent capability.
func SetSecureNativeServices(ctx context.Context, runner CommandRunner, sandboxID, host, header, token, ca string) error {
	transport, ok := runner.(inputRunner)
	if !ok {
		return errors.New("sandbox runtime does not support secure credential stdin delivery")
	}
	public, _ := json.Marshal(map[string]any{"config": ConfigPath, "host": host, "header": header, "ca": ca, "length": len(token)})
	script := SecureNativeServicesScript(string(public))
	result, err := transport.RunWithInput(ctx, strings.NewReader(token), "sandbox", "exec", "-n", sandboxID, "--no-tty", "--timeout", "10", "--", "python", "-c", script)
	if err != nil {
		return errors.New("secure sandbox credential delivery failed; compatible agent and stdin transport required")
	}
	if !strings.Contains(result.Stdout, "NEMOCUA_RUNTIME_CREDENTIAL_READY") {
		return errors.New("secure sandbox credential delivery was not acknowledged")
	}
	return nil
}

func SecureNativeServicesScript(publicJSON string) string {
	return fmt.Sprintf(`import os,sys,json,stat,tempfile,re,tomllib
from pathlib import Path
from nemocua_agent.config import ServiceSettings
from nemocua_agent.credentials import read_runtime_file
assert 'auth_token_file' in ServiceSettings.model_fields, 'credential_delivery_unsupported'
p=json.loads(%q)
root=Path('/dev/shm')/('nemocua-credentials-'+str(os.getuid()))
assert not root.is_symlink()
root.mkdir(mode=0o700,exist_ok=True)
assert root.stat().st_uid==os.getuid()
os.chmod(root,0o700)
secret=root/'service-token'
assert not secret.is_symlink()
token=sys.stdin.buffer.read(1048577)
assert len(token)<=1048576
assert len(token)==p['length'], 'credential_stdin_incomplete'
config=Path(p['config'])
assert not config.is_symlink()
text=config.read_text()
tomllib.loads(text)
lines=[];inside=False;found=False
for line in text.splitlines():
 if line.strip().startswith('['):
  inside=line.strip()=='[services]'
  if inside:
   found=True;lines.append(line)
   lines.append('base_host = '+json.dumps(p['host']))
   for name,port in [('computer_use',8000),('browser',8001),('terminal_use',8002)]:
    lines.append(name+'_port = '+str(port))
    lines.append(name+'_url = '+json.dumps('https://'+p['host']+':'+str(port)))
   if token:
    lines.append('auth_header = '+json.dumps(p['header']))
    lines.append('auth_token_file = '+json.dumps(str(secret)))
   if p['ca']: lines.append('ca_file = '+json.dumps(p['ca']))
   continue
 if inside and re.match(r'^\s*(base_host|auth_header|auth_token|auth_token_ref|auth_token_file|ca_file|computer_use_url|browser_url|terminal_use_url|computer_use_port|browser_port|terminal_use_port)\s*=',line): continue
 lines.append(line)
assert found
updated='\n'.join(lines)+'\n'
parsed=tomllib.loads(updated)
ServiceSettings.model_validate(parsed['services'])
old=read_runtime_file(secret) if secret.exists() else None
fd,tmp=tempfile.mkstemp(dir=config.parent)
with os.fdopen(fd,'w') as out:
 out.write(updated);out.flush();os.fsync(out.fileno())
keytmp=None
try:
 if token:
  keyfd,keytmp=tempfile.mkstemp(dir=root)
  with os.fdopen(keyfd,'wb') as out: out.write(token)
  read_runtime_file(keytmp)
  os.replace(keytmp,secret)
 os.replace(tmp,config)
 if not token and secret.exists(): secret.unlink()
except BaseException:
 if old is None:
  if secret.exists(): secret.unlink()
 else:
  keyfd,keytmp=tempfile.mkstemp(dir=root)
  with os.fdopen(keyfd,'wb') as out: out.write(old)
  os.replace(keytmp,secret)
 raise
finally:
 if os.path.exists(tmp): os.unlink(tmp)
 if keytmp and os.path.exists(keytmp):os.unlink(keytmp)
print('NEMOCUA_RUNTIME_CREDENTIAL_READY')
`, publicJSON)
}
