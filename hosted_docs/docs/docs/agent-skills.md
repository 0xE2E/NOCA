---
id: agent-skills
title: Agent Skills
description: Install and remove the local NeMoCUA CLI skill.
---

## Install from the CLI

Choose one command. Use the first command to install for all supported local agents.

```bash
nemocua agent-skill install

# Or install for one target only:
nemocua agent-skill install --agent codex
nemocua agent-skill install --agent claude
nemocua agent-skill install --agent agents
```

Use this path when the CLI is already installed. The default target is `all`, which installs into local Codex, Claude, and generic agent skill directories.

## Install from a hosted script

The script and archive URLs below are placeholders pending GitHub migration. Do not run the placeholder download commands.

```bash
curl -LsSfO https://docs-migration-pending.invalid/nemocua-cli/install-agent-skill.sh
# Verify the downloaded installer checksum or signature before running it.
sh install-agent-skill.sh

# Optional single-agent install:
sh install-agent-skill.sh --agent codex
```

Use this path as an alternative to the CLI command. Download the installer first, verify its checksum or signature, then run it.

The hosted installer will use the archive URL below after migration:

```text
https://docs-migration-pending.invalid/nemocua-cli/skills/nemocua-cli.tar.gz
```

The checked-in script downloads checksummed assets from GitHub Releases. Use `NEMOCUA_AGENT_SKILL_VERSION` to pin a CLI release. `NEMOCUA_AGENT_SKILL_BASE_URL` selects a repository-style HTTPS base whose release paths match GitHub; it is not a direct skill-archive URL.

## Installed paths

```text
~/.codex/skills/nemocua-cli
~/.claude/skills/nemocua-cli
~/.agents/skills/nemocua-cli
```

Install and uninstall only touch the exact `nemocua-cli` skill directory for the selected target.

## Uninstall

```bash
nemocua agent-skill uninstall

# Or uninstall one target:
nemocua agent-skill uninstall --agent codex

# Or use the hosted script after its URL is updated:
curl -LsSfO https://docs-migration-pending.invalid/nemocua-cli/install-agent-skill.sh
# Verify the downloaded installer checksum or signature before running it.
sh install-agent-skill.sh --uninstall
```
