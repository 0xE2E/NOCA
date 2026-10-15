---
id: index
title: Docs
description: NeMoCUA CLI documentation topic map.
---

## Setup

For the end-to-end setup path, review the [Quickstart](../quickstart/index.md). Use this section for focused notes after the CLI, gateway, router, target-machine, and sandbox flow are in place.

## What each page covers

- [Playground](http://nemocua.nvidia.com/): try the hosted playground to see what NeMoCUA looks like before setting up the CLI locally.
- [NeMoCUA agent](./managed.md): default NeMoCUA agent runtime inside an OpenShell sandbox, target-machine link preflight, task launch, logs, status, unlink, and cleanup.
- [TUI](./tui.md): operator interface for setup, target-machine links, task runs, logs, inference routes, and settings.
- [Codex agent](./codex.md): `--codex` runtime selection, `nemocua/general` inference alias, and SQLite task events and log handling.
- [Agent Skills](./agent-skills.md): install the embedded `nemocua-cli` skill into local Codex, Claude, or generic agent directories. The hosted installer is pending migration.
- [Inference](./inference.md): provider records, chat/parser route aliases, parser enablement, probes, and `~/.nemocua/router.yaml`.
- [VM and BYOVM](./vm-byovm.md): local Multipass targets, registered external VMs or physical machines, service package deployment, and one-sandbox-to-one-target links.
- [Local state](./local-state.md): `~/.nemocua/` state files for sandboxes, target machines, inference routes, logs, and service caches.
- [Lite mode](./lite.md): `--lite` sandboxes, Lite sessions, and direct `task view` / `task send` service requests.
