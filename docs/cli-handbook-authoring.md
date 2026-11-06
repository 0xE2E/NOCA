# CLI handbook authoring record

## Source and integration

- Implementation: `NVIDIA/NemoCUA` main at `b980509151d77a1ea6c02c4a3345ec2b85dd7765`.
- Working branch: `docs/cli-handbook`; local content preparation only.
- Presentation/explanation reference: PR #30 at `23c303b5d4a6cca29798a1dc5bf38740b122f645`. Its non-test Go implementation matches the selected main revision; the PR's reviewed content and diagrams were adapted to this handbook.
- The default preview now uses Fern 5.168.0 and PR #30's layout/theme configuration. Docusaurus and its existing package versions remain for the static Pages publisher, which calls `build:static`. The added Fern dependency entries and notices match PR #30. Hosting cutover remains separate.
- CLI, agent image, and signed controller package versions are independent. Source correspondence does not establish the contents of a previously deployed image or controller package.

## Coverage

The handbook has 27 navigation pages, with PR #30's dedicated Fern overview landing page. [The coverage ledger](cli-handbook-coverage.json) maps all 119 non-root public command entries to an owning guide and the generated reference. Hidden entrypoints are excluded from the public inventory; exposed unsupported commands are marked explicitly.

The principal behavior sources are:

- `cmd/sandbox.go`, `cmd/gateway_managed.go`, and `internal/managedgateway/`: gateway and sandbox lifecycle, ownership, and removal scope.
- `cmd/vm*.go` and `internal/vm/`: target creation/registration, signed downloads, SSH trust, platform requirements, and controller lifecycle.
- `cmd/task.go`, `internal/harnesscli/`, and `agent/src/nemocua_agent/`: task/session launch, control, request validation, state, and persistence.
- `cmd/inference.go`, `cmd/router_credentials.go`, and `internal/router/`: provider/alias configuration, API behavior, credential lifetime, and router probes.
- `cmd/mcp*.go`, `internal/mcphost/`, `internal/mcpbroker/`, `internal/relay*/`, and `internal/vmtransfer/`: MCP placement, host relay authorization, and native file transfer.
- `cmd/credentials.go` and `internal/credentials/`: Linux protected credentials, references, migration, and retirement.
- `cmd/guardrail.go` and `internal/guardrail/`: optional input-check service and fail-closed behavior.
- `internal/logview/source.go`: managed log-tail reads persisted task events, separate from process stdout/stderr.
- `internal/sandboxpkg/`: image selection, signing verification, registry credentials, and packaged runtime configuration.

## Executed documentation checks

- Clean locked npm install, zero-vulnerability audit, and all six existing patched-dependency regression checks.
- CLI build, generated-reference comparison across all 119 public entries, and a negative drift probe that correctly rejected a changed command heading.
- 211 CLI shell examples checked for command-path and flag membership without executing their normal handlers.
- Updated `internal/ciconfig` tests.
- Production Docusaurus build with internal-link checks.
- Headless Chrome traversal of all 28 built routes, internal page/fragment links, referenced images, and all 16 Mermaid diagrams.
- 390px viewport checks of the landing page, autonomous quickstart, and command reference; no document-wide horizontal overflow.
- Original documentation routes retained, including dedicated Codex and Lite pages.

These checks establish source correspondence, syntax, build integrity, navigation, and rendering. They do not establish successful installation on a fresh host or completion of a live VM/controller/model task.

## Next qualification

Choose an isolated supported host and intended artifact/provider versions. Follow onboarding as a fresh reader, then inspect task status, events, result payload, screenshot evidence, and resource cleanup. Keep those receipts with exact versions. Verify a separate Lite request history and controller response status. Additional platform/runtime paths need their own qualification before claiming parity.

Prepare the final framework/hosting integration with the open Fern work, preserving the working publisher and old URLs until its destination and access settings are verified. Publishing is not part of this local authoring result.

## PR #30 appearance update

The user requested matching PR #30's appearance. Fern is now the default `npm start` preview. It uses the same pinned CLI, runtime renderer, shared theme selector, header identity, Latest version, and four top-level navigation labels. The reference overview and hash-verified demo are reused. Expanded CLI guides and the generated command reference remain intact.

Private shared-theme access is unavailable in the authoring environment. Local light/dark NVIDIA-color branding provides an accessible fallback; it is not a claim that the authenticated global theme was verified. The preview and legacy static publisher use separate base paths.
