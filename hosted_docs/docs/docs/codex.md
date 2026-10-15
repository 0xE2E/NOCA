---
id: codex
title: Codex Agent
description: Configure and run Codex sandboxes through NeMoCUA CLI.
---

## Create and link

```bash
nemocua gateway start
nemocua router start --foreground
nemocua sandbox create --codex
nemocua sandbox link <sandbox-name> <vm-name>
```

OpenShell sandboxes with the Codex agent runtime run on the operator machine, use the packaged Codex base image, and write `agent_runtime: codex` to `~/.nemocua/sandboxes.yaml`. Link the sandbox to a target machine before starting Codex tasks.

This runtime is based on the Codex CLI from [openai/codex](https://github.com/openai/codex).

The pinned Codex image is `ghcr.io/nvidia/nemocua:v0.0.2-codex`. For a private package, use the operator's Docker login or the same `NEMOCUA_REGISTRY_USERNAME` and `NEMOCUA_REGISTRY_TOKEN` flow used for native images. Codex images remain outside the native agent signing-key check.

## Model alias

The embedded Codex config uses the `nemocua/general` model alias. Configure that alias before launching Codex tasks.

The packaged Codex config uses the Responses API. Use a provider that supports that API, not just Chat Completions. This example uses OpenAI; replace the model placeholder with a vision-capable model available to your account and compatible with the Codex runtime.

```bash
printf 'OpenAI API key: '
read -r -s OPENAI_API_KEY
printf '\n'
export OPENAI_API_KEY
nemocua router provider create --name openai-prod --type openai --from-existing
nemocua router route add --alias nemocua/general --provider openai-prod --model '<available-vision-model-id>' --timeout 60
```

## Logs

```bash
nemocua task logs <sandbox-name> --task-id <task-id> --limit 100
```

For the Codex agent runtime, task and sandbox log commands include the harness log plus the Codex stdout/stderr paths recorded in the task manifest. For the full task command surface, see [CUA Task Management](../cua-task-management/index.md).

## Parser flag

Parser settings do not affect Codex execution. Codex does not call the packaged NeMoCUA agent parser client, so `--parser` only matters for default NeMoCUA-agent sandboxes.
