// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package vm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/NVIDIA/NemoCUA/internal/credentials"
	"golang.org/x/crypto/ssh"
)

func secureLinuxUnit(stage string) string {
	return "nemocua-services-" + credentials.RuntimeName(stage)[:16] + ".service"
}
func secureLinuxLaunchCommand(stage string) string {
	return "sudo -n systemctl start " + shellQuote(secureLinuxUnit(stage))
}

func (i RemoteServiceInstaller) runCredentialInput(ctx context.Context, client sshClient, script string, value []byte) error {
	if i.RunInput != nil {
		return i.RunInput(ctx, client, script, value)
	}
	if i.local {
		command := exec.CommandContext(ctx, "sh", "-c", script)
		command.Stdin = bytes.NewReader(value)
		command.Stdout = io.Discard
		command.Stderr = io.Discard
		if command.Run() != nil {
			return errors.New("credential input operation failed (diagnostics withheld)")
		}
		return nil
	}
	raw, ok := client.(interface{ rawClient() *ssh.Client })
	if !ok {
		return errors.New("secure credential delivery requires a streaming SSH session")
	}
	session, err := raw.rawClient().NewSession()
	if err != nil {
		return err
	}
	defer func() { _ = session.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = session.Close() })
	defer stop()
	session.Stdin = bytes.NewReader(value)
	session.Stdout = io.Discard
	session.Stderr = io.Discard
	if session.Run(script) != nil {
		return errors.New("credential input operation failed (diagnostics withheld)")
	}
	return nil
}

func (i RemoteServiceInstaller) installSecureLinuxCredentials(ctx context.Context, client sshClient, opts InstallOptions, stage string) error {
	if !regexp.MustCompile(`^/opt/nemocua/services/[A-Za-z0-9][A-Za-z0-9._-]*$`).MatchString(stage) {
		return errors.New("invalid secure service stage")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`).MatchString(opts.Connection.Username) {
		return errors.New("invalid secure service user")
	}
	capability := `python3 -c 'import json,sys;c=json.load(open(sys.argv[1]));assert c["version"]==1 and c["token_format"]=="sha256-v1" and c["runtime_tls"] is True' ` + shellQuote(path.Join(stage, "credential-contract.json"))
	if _, err := i.runCommand()(ctx, client, capability); err != nil {
		return errors.New("signed service package does not support secure credential delivery")
	}
	tls := opts.ServiceTLS
	if tls == nil || tls.ServerPrivateKey == "" {
		return errors.New("service TLS material required")
	}
	for name, value := range map[string]string{"ca.pem": tls.CACertificate, "server-cert.pem": tls.ServerCertificate} {
		if err := i.uploadText()(ctx, client, path.Join(stage, serviceTLSDirectoryName, name), value, 0o600); err != nil {
			return err
		}
	}
	encrypted := path.Join(stage, serviceTLSDirectoryName, "server-key.cred")
	temporary := encrypted + "." + randomSecret(16) + ".new"
	cleanup := "sudo -n rm -f -- " + shellQuote(temporary)
	encrypt := "trap " + shellQuote(cleanup) + " EXIT; sudo -n systemd-creds encrypt --with-key=host --name=nemocua-tls-key - " + shellQuote(temporary) + " && sudo -n mv -- " + shellQuote(temporary) + " " + shellQuote(encrypted)
	if err := i.runCredentialInput(ctx, client, encrypt, []byte(tls.ServerPrivateKey)); err != nil {
		return err
	}
	if err := i.writeSecureVerifier(ctx, client, stage, opts.ServiceAuthToken); err != nil {
		return fmt.Errorf("stage service verifier: %w", err)
	}
	launcher := `#!/bin/sh
set -eu
: "${CREDENTIALS_DIRECTORY:?systemd credential delivery is required}"
export NEMOCUA_SECURE_CREDENTIALS=1
export NEMOCUA_SERVICE_CREDENTIAL_FORMAT=sha256-v1
export NEMOCUA_SERVICE_AUTH_TOKEN_FILE=` + shellQuote(path.Join(stage, "service-auth-token")) + `
export NEMOCUA_SERVICE_TLS_CERT_FILE=` + shellQuote(path.Join(stage, serviceTLSDirectoryName, "server-cert.pem")) + `
export NEMOCUA_SERVICE_TLS_KEY_FILE="$CREDENTIALS_DIRECTORY/nemocua-tls-key"
cd ` + shellQuote(stage) + `
exec bash ./run_executables.sh
`
	launcherPath := path.Join(stage, "secure-launch.sh")
	if err := i.uploadText()(ctx, client, launcherPath, launcher, 0o700); err != nil {
		return err
	}
	quote := func(value string) string { return strconv.Quote(strings.ReplaceAll(value, "%", "%%")) }
	unit := fmt.Sprintf("[Unit]\nDescription=NeMoCUA services with encrypted credentials\nAfter=network.target\n[Service]\nType=simple\nUser=%s\nWorkingDirectory=%s\nLoadCredentialEncrypted=nemocua-tls-key:%s\nExecStart=/bin/sh %s\nRestart=on-failure\nUMask=0077\n[Install]\nWantedBy=multi-user.target\n", opts.Connection.Username, stage, encrypted, quote(launcherPath))
	unitPath := path.Join(stage, secureLinuxUnit(stage))
	if err := i.uploadText()(ctx, client, unitPath, unit, 0o600); err != nil {
		return err
	}
	install := "sudo -n install -m 0644 -- " + shellQuote(unitPath) + " " + shellQuote("/etc/systemd/system/"+secureLinuxUnit(stage)) + " && sudo -n systemctl daemon-reload"
	if _, err := i.runCommand()(ctx, client, install); err != nil {
		return fmt.Errorf("install credential service unit: %w", err)
	}
	return nil
}

// RetireServiceAuth removes previous verifier generations only after the caller
// has moved dependent clients and the active token has passed live TLS checks.
func (i RemoteServiceInstaller) RetireServiceAuth(ctx context.Context, opts ServiceLifecycleOptions) error {
	if !opts.SecureCredentials || !isLinuxServicePlatform(opts.Platform) {
		return errors.New("credential retirement requires a secure Linux deployment")
	}
	_, err := i.runServiceLifecycle(ctx, opts, true, func(ctx context.Context, i RemoteServiceInstaller, client sshClient, stage string) (ServiceLifecycleStatus, error) {
		secure, err := i.secureLinuxDeployment(ctx, client, stage)
		if err != nil {
			return ServiceLifecycleStatus{}, err
		}
		if !secure {
			return ServiceLifecycleStatus{}, errors.New("credential retirement requires a secure Linux deployment")
		}
		if err := i.verifySecureLinuxServices(ctx, client, stage, opts.ServiceAuthToken); err != nil {
			return ServiceLifecycleStatus{}, err
		}
		digest := sha256.Sum256([]byte(opts.ServiceAuthToken))
		verifier := "sha256:" + hex.EncodeToString(digest[:]) + "\n"
		if err := i.uploadText()(ctx, client, path.Join(stage, "service-auth-token"), verifier, 0o600); err != nil {
			return ServiceLifecycleStatus{}, err
		}
		if err := i.verifySecureLinuxServices(ctx, client, stage, opts.ServiceAuthToken); err != nil {
			return ServiceLifecycleStatus{}, err
		}
		return i.observeServices(ctx, client, opts.Platform, stage)
	})
	return err
}

func (i RemoteServiceInstaller) writeSecureVerifier(ctx context.Context, client sshClient, stage, token string) error {
	digest := sha256.Sum256([]byte(token))
	verifier := "sha256:" + hex.EncodeToString(digest[:])
	// Existing verifier entries support staged rotation. Explicit retirement removes
	// a previous generation only after its dependent clients have acknowledged it.
	script := `import os,stat,tempfile,hashlib
from pathlib import Path
p=Path(` + strconv.Quote(path.Join(stage, "service-auth-token")) + `)
lines=[]
try:
 fd=os.open(p,os.O_RDONLY|os.O_NOFOLLOW)
 with os.fdopen(fd,'r') as f:
  info=os.fstat(f.fileno());assert stat.S_ISREG(info.st_mode) and info.st_uid==os.getuid()
  os.fchmod(f.fileno(),0o600)
  for line in f.read(1048577).splitlines():
   if not line.strip():continue
   token,sep,scopes=line.strip().partition('\t')
   if not token.startswith('sha256:'):token='sha256:'+hashlib.sha256(token.encode()).hexdigest()
   lines.append(token+(sep+scopes if sep else ''))
except FileNotFoundError:pass
lines.append(` + strconv.Quote(verifier) + `)
fd,tmp=tempfile.mkstemp(dir=p.parent)
try:
 with os.fdopen(fd,'w') as f:f.write('\n'.join(dict.fromkeys(lines))+'\n');f.flush();os.fsync(f.fileno())
 os.replace(tmp,p)
finally:
 if os.path.exists(tmp):os.unlink(tmp)
`
	script = "python3 -c " + shellQuote(script)
	_, err := i.runCommand()(ctx, client, script)
	return err
}

func (i RemoteServiceInstaller) verifySecureLinuxServices(ctx context.Context, client sshClient, stage, token string) error {
	script := `import sys,ssl,urllib.request,time
token=sys.stdin.buffer.read().decode()
context=ssl.create_default_context(cafile=` + fmt.Sprintf("%q", path.Join(stage, serviceTLSDirectoryName, "ca.pem")) + `)
deadline=time.monotonic()+60
for port,route in [(8000,'/health/ready'),(8001,'/health'),(8002,'/health')]:
 while True:
  try:
   request=urllib.request.Request('https://127.0.0.1:'+str(port)+route,headers={'Authorization':'Bearer '+token})
   with urllib.request.urlopen(request,context=context,timeout=5) as response: assert response.status==200
   break
  except Exception:
   if time.monotonic()>=deadline: raise SystemExit(1)
   time.sleep(1)
`
	return i.runCredentialInput(ctx, client, "python3 -c "+shellQuote(script), []byte(token))
}

func (i RemoteServiceInstaller) runCredentialCapture(ctx context.Context, client sshClient, script string, value []byte) (string, error) {
	var output bytes.Buffer
	if i.local {
		command := exec.CommandContext(ctx, "sh", "-c", script)
		command.Stdin = bytes.NewReader(value)
		command.Stdout = &output
		command.Stderr = io.Discard
		if command.Run() != nil {
			return "", errors.New("credential operation failed (diagnostics withheld)")
		}
		return output.String(), nil
	}
	raw, ok := client.(interface{ rawClient() *ssh.Client })
	if !ok {
		return "", errors.New("credential operation requires streaming SSH")
	}
	session, err := raw.rawClient().NewSession()
	if err != nil {
		return "", err
	}
	defer func() { _ = session.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = session.Close() })
	defer stop()
	session.Stdin = bytes.NewReader(value)
	session.Stdout = &output
	session.Stderr = io.Discard
	if session.Run(script) != nil {
		return "", errors.New("credential operation failed (diagnostics withheld)")
	}
	return output.String(), nil
}

func (i RemoteServiceInstaller) withRuntimeToken(token string) RemoteServiceInstaller {
	previous := i.runCommand()
	i.RunCommand = func(ctx context.Context, client sshClient, script string) (string, error) {
		if !strings.Contains(script, "auth_token") && !strings.Contains(script, "token=$(tail") && !strings.Contains(script, "NEMOCUA_SERVICE_RUNTIME_TOKEN") {
			return previous(ctx, client, script)
		}
		payload, _ := json.Marshal(map[string]string{"token": token, "script": script})
		wrapper := "import os,sys,json,subprocess;p=json.load(sys.stdin);env=os.environ.copy();env['NEMOCUA_SERVICE_RUNTIME_TOKEN']=p['token'];raise SystemExit(subprocess.run(['sh','-c',p['script']],env=env).returncode)"
		return i.runCredentialCapture(ctx, client, "python3 -c "+shellQuote(wrapper), payload)
	}
	return i
}

// An existing deployment chooses its credential mode, independently of the
// controller's local credential backend. Partial/tampered secure installations
// fail closed instead of being treated as legacy installations.
func (i RemoteServiceInstaller) secureLinuxDeployment(ctx context.Context, client sshClient, stage string) (bool, error) {
	unit := shellQuote(path.Join(stage, secureLinuxUnit(stage)))
	installed := shellQuote(path.Join("/etc/systemd/system", secureLinuxUnit(stage)))
	script := "if [ -s " + unit + " ]; then cmp -s -- " + unit + " " + installed + " && printf secure; else test ! -e " + shellQuote(path.Join(stage, "secure-launch.sh")) + " && test ! -e " + shellQuote(path.Join(stage, serviceTLSDirectoryName, "server-key.cred")) + "; fi"
	output, err := i.runCommand()(ctx, client, script)
	if err != nil {
		return false, errors.New("cannot verify target credential deployment; repair the secure service installation before continuing")
	}
	switch strings.TrimSpace(output) {
	case "secure":
		return true, nil
	case "":
		return false, nil
	default:
		return false, errors.New("unrecognized target credential deployment")
	}
}

func (i RemoteServiceInstaller) preflightSecureInstall(ctx context.Context, client sshClient, opts InstallOptions) error {
	if !opts.SecureCredentials || !isLinuxServicePlatform(opts.Package.Platform) {
		return nil
	}
	raw, err := readTarGzEntry(opts.Package.LocalPath, "credential-contract.json")
	var contract struct {
		Version     int    `json:"version"`
		TokenFormat string `json:"token_format"`
		RuntimeTLS  bool   `json:"runtime_tls"`
	}
	if err != nil || json.Unmarshal(raw, &contract) != nil || contract.Version != 1 || contract.TokenFormat != "sha256-v1" || !contract.RuntimeTLS {
		return errors.New("secure service deployment requires a signed package with credential-contract.json v1 (sha256-v1 and runtime TLS); select a compatible service version before retrying")
	}
	return i.preflightSecureLinuxTarget(ctx, client)
}

func (i RemoteServiceInstaller) preflightSecureLinuxTarget(ctx context.Context, client sshClient) error {
	// Verify prerequisites without writing credentials, staging files or units.
	script := "test -d /run/systemd/system && command -v python3 >/dev/null && command -v systemd-creds >/dev/null && sudo -n true && systemctl show --property=Version --value | python3 -c 'import sys; assert int(sys.stdin.read().split()[0].split(\".\")[0]) >= 250'"
	if _, err := i.runCommand()(ctx, client, script); err != nil {
		return errors.New("secure service deployment requires systemd 250 or newer, systemd-creds, Python 3 and passwordless sudo on the target; configure these prerequisites before retrying")
	}
	return nil
}

func (i RemoteServiceInstaller) secureAuthRefreshRequired(ctx context.Context, client sshClient, opts ServiceAuthOptions, stage string) (bool, error) {
	if !isLinuxServicePlatform(opts.Platform) {
		return false, nil
	}
	secure, err := i.secureLinuxDeployment(ctx, client, stage)
	if err != nil {
		return false, err
	}
	if !secure && !opts.SecureCredentials {
		return false, nil
	}
	return true, i.preflightSecureLinuxTarget(ctx, client)
}
