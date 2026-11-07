---
title: NeMoCUA CLI
description: Operate sandboxed agents connected to desktop, browser, and terminal controllers.
---

NeMoCUA CLI connects an agent sandbox to a machine it can operate. Use `nemocua` to prepare targets, manage OpenShell sandboxes, configure inference, run tasks, and inspect persisted results.

## Know where components run

```mermaid
flowchart LR
  Operator[Operator host: CLI and TUI] --> Gateway[Managed OpenShell gateway]
  Gateway --> Sandbox[Agent sandbox]
  Sandbox --> Router[Host inference router]
  Router --> Provider[Model provider]
  Sandbox --> Target[Linked target: desktop, browser, terminal controllers]
```

The **operator host** runs the CLI, gateway, router, and native host relay. The **agent sandbox** contains the runtime, task state, and uploaded inputs. The **target** contains the applications, desktop session, and files being controlled. A target may be the operator machine, an existing remote machine, or a Multipass VM.

Creating a sandbox does not create a target. Linking gives the sandbox access to one registered target's HTTPS controllers. Stopping a task does not undo changes made to that target.

## Choose a starting path

The [CLI guide](/docs/docs) connects the setup, operation, integration, and recovery workflows in one place.

| Your goal | Start with |
| --- | --- |
| Run a native autonomous task | [First autonomous task](/docs/quickstart) |
| Let a local coding agent choose individual actions | [First Lite session](/docs/docs/lite) |
| Use the Codex sandbox runtime | [Runtime capabilities](/docs/docs/managed#choose-a-runtime), then [Codex setup](/docs/docs/managed#codex) |
| Operate through a terminal UI | [TUI](/docs/docs/tui) |
| Integrate scripts or inspect options | [CLI reference](/docs/docs/cli-reference) |

Before execution, check [platform requirements](/docs/quickstart/requirements), [artifact access](/docs/quickstart/access), and [installation](/docs/quickstart/installation).

## Verify each boundary

A running gateway establishes gateway availability. A router probe establishes sandbox-to-router access. An SSH check establishes target connectivity. These checks do not establish model-backed task completion or desktop capture.

Inspect task status, persisted events, and the saved result for autonomous tasks. For Lite, inspect session/request history and each response's `status_code`. See [Resource lifecycles](/docs/docs/lifecycles) and [Diagnostics](/docs/docs/diagnostics).

CLI binaries, agent images, controller packages, and model-provider access have separate versions and delivery paths. Updating the CLI does not update an existing sandbox's runtime.
