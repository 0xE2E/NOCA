---
id: vm-byovm
title: VM and BYOVM Targets
description: Create, register, link, tunnel, and remove target machines.
---

## Register an existing machine

```bash
nemocua vm add
```

**This is the recommended path.** `vm add` registers an existing Multipass instance, external VM, or physical machine, stores the SSH/desktop metadata, and prepares the target machine where computer, browser, and terminal services run. BYOVM service packages are cached under `~/.nemocua/cache/services/`.

## Service package downloads

The CLI resolves signed service packages from [NVIDIA/NemoCUA Releases](https://github.com/NVIDIA/NemoCUA/releases), not from a package registry. Service release tags use `services-v<version>` and are separate from CLI tags such as `vX.Y.Z`.

Pin a version with `--service-tag` on either `vm add` or `vm create`. Both `0.0.66-dev-v44` and `v0.0.66-dev-v44` select `services-v0.0.66-dev-v44`. With no version, or with `latest`, the CLI selects the newest compatible published service release, including prereleases.

Each archive must have its matching signed `.manifest.json` asset. The CLI verifies the pair on download, cache reuse, and before deployment. An explicit version with a valid cached pair needs no GitHub request. A reused Multipass base is not retroactively verified by this archive check.

Public releases are requested anonymously. If GitHub returns `401`, `403`, or `404`, the CLI retries once using `GH_TOKEN`, `GITHUB_TOKEN`, or the active `gh auth` credential. For private releases, run `gh auth login --hostname github.com`. These credentials are separate from Docker credentials used for GHCR images.

With `AWS_ENV=1`, use an explicit service version and an S3 prefix containing both original signed files. Set `NEMOCUA_SERVICE_PACKAGE_S3_BASE_URI` for your bucket or prefix. The AWS CLI uses its own credential chain; this path does not contact GitHub.

## Create a local Multipass VM

```bash
nemocua vm create
```

`vm create` provisions a local Ubuntu 24.04 Multipass VM target, deploys NeMoCUA services, stores generated SSH/VNC credentials, and starts a detached localhost noVNC tunnel.

```text
created vm vm-... at 192.168.2.x
View desktop: http://127.0.0.1:5901/vnc.html
```

The localhost tunnel avoids direct browser access to the Multipass guest IP on macOS. If the tunnel process exits, run the printed `vm tunnel` command again and leave it running.

## Desktop credentials and tunnel

```bash
nemocua vm credentials <vm-name>
nemocua vm tunnel <vm-name>
```

`vm credentials` prints SSH, VNC, noVNC, and `NOVNC_TUNNEL` details for the target machine. Multipass noVNC uses a localhost URL backed by `vm tunnel`; BYOVM noVNC can use the target-hosted URL directly when the network allows it.

Prefer `vm tunnel` for BYOVM desktops as well: by default, its HTTP listener is bound to
local loopback and forwards traffic over verified SSH to target port `6080`.
A direct target-hosted HTTP noVNC URL does not provide that network encryption.
Tool-service APIs are separate: computer, browser, and terminal use HTTPS on
ports `8000`, `8001`, and `8002`.

## SSH security and diagnostics

Managed VM creation applies a modern SSH cipher/key-exchange/MAC allowlist on
the base VM and every clone. BYOVM algorithm settings are left to the owner.
To inspect the actual negotiated connection without running a remote command:

```bash
nemocua vm test <vm-name> --ssh-details
nemocua vm test <vm-name> --ssh-details --output json
```

SSH host keys are trusted on first use and subsequent mismatches are rejected.
To avoid trusting the first network connection, obtain a raw SSH host public
key through a trusted console or administrator channel, verify its fingerprint,
then pin it **before** registering or connecting to the target:

```bash
nemocua vm trust --host <target-address> --port 22 --host-key-file ./vm-host.pub
```

Use the same address and port as registration. A conflicting existing pin is
never replaced. Do not use an unverified `ssh-keyscan` result as a trusted key.

## Link a sandbox

```bash
nemocua sandbox create
nemocua sandbox link <sandbox-name> <vm-name>
```

A target machine may be linked to only one sandbox at a time. `vm list` shows the linked sandbox as a derived view from sandbox records.

## Unlink or remove

```bash
nemocua sandbox unlink <sandbox-name>
nemocua vm remove <vm-name>
nemocua vm destroy <vm-name>
```

`unlink` restores the sandbox tool-service host to `services-vm`. `remove` deletes only the local VM registry record. `destroy` deletes a managed Multipass VM and removes its record.

## Dashboard

```bash
nemocua vm dashboard
```

The dashboard opens a local web view for registered VM desktops.
