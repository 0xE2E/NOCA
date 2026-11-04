# Computer Interaction service migration

This historical integration targets `nemocua-services main-ax`
at `852fe1ad37a04e520621b93f1625e84a546d5032`, including the merged MR 46 and
its follow-up capture-focus and browser dropdown fixes. It replaces the default
Computer Use binary on port 8000 with Computer Interaction. These services have
different request and response contracts despite sharing some route names.
The original `nemocua-cli` MR 80
at `9be644f9ff683a6652e8c08a90587b14107f07c9` updates installation and HTTPS
configuration; the agent does not depend on the CLI's Go code.

Compared with the original MR 46 head, this `main-ax` revision preserves the
public request/response schemas. The additional native capture identity checks
and browser option validation run inside the services. Browser 409/422 rejection
responses remain failures at the agent boundary and do not trigger automatic
action retries or replacement browser sessions.

## Configuration

```toml
[services]
base_host = "target.example"
ca_file = "/path/to/service-ca.pem"
```

Set the service token through `NEMOCUA_AGENT_SERVICES__AUTH_TOKEN`. Generated URLs
are HTTPS on ports 8000/8001/8002; explicit URLs still take precedence. TLS
verification stays enabled. Use the CA from the CLI-managed deployment.

This branch supports only the `main-ax` Computer Interaction API. The legacy
desktop client, parser-index click mapping, and `computer_api` selector have been
removed. Remove that option from any configuration generated during development
of this branch. No automatic API detection or fallback occurs after a failed
action. Finish or reconcile active tasks before changing the service/API
underneath them; retained states belong to the service instance.

The original OSWorld adapter translated legacy requests and cannot be used with
these tools. The matching benchmark integration now uses the visual Computer
Interaction bridge, preserving separate execution context and archive recall.
It translates actions into OSWorld PyAutoGUI calls and does not contact the native
NemoCUA services. Benchmark passes therefore do not qualify native service behavior.

## Agent tools compared with the old interface

These are tools exposed by the agent harness to the model. The services implement
HTTP endpoints and desktop behavior; the agent chooses the tool names, input
schemas, instructions, and how results are presented. They are related interfaces,
not interchangeable components. The comparison below uses the original agent's
desktop tools on agent main, including its merged benchmarking changes.

| Capability | Old agent tools | This branch's agent tools |
| --- | --- | --- |
| Tool organization | `computer(action=...)` for observation and mutation | `computer` for observation; `computer_action` for mutation; `accessibility` for semantic reads |
| Screenshot and geometry | Screenshot plus `screenshot_id`; screen width/height | Screenshot with retained `state_id`, geometry and coordinate transforms |
| Clicks | `click`, `right_click`, `double_click`; separate `triple_click` | `computer_action`: `click`, button and count 1–3 |
| Move, drag, scroll | Coordinates supplied directly to each computer action | Explicit point/region target and coordinate space, plus observed state ID |
| Text and keyboard | `type`, `key`, `hotkey`, separate `key_down` / `key_up` | `type_text`, `key_press`, `hotkey`, bounded `hold_key` |
| Clipboard | Separate desktop read/write | Text `clipboard_write_and_paste`; desktop clipboard-read is not exposed |
| Element targeting | Screenshot coordinates or parser-index clicks | Screenshot coordinates or native accessibility refs; parser output remains advisory |
| Accessibility inspection | No native accessibility tool | Discover roots/windows; snapshot, search, expand, inspect, read text |
| Semantic actions | No native semantic actions | Press, focus, set text/value, increment/decrement, select, expand/collapse, invoke |
| Zoom | `computer(action="zoom")` | Agent-local `zoom_screenshot` crops saved observations; no service route required |
| Action results | Action acknowledgements and follow-up screenshot | Per-action execution, verification, cleanup, and successor-state evidence |
| Browser and terminal | `browser`, `terminal` | Same tool interfaces; terminal command failures retain output and exit code |
| Shared agent helpers | Wait, image inspection, human input, termination; profile-specific files/commands/transfers | Unchanged |

`computer_action` requires a `state_id` and supports up to 20 actions in one
compatible lane. Native semantic actions depend on the target's advertised
capabilities. This table describes the implemented agent tool surface, not a
claim that every feature has been qualified on a live target.

## Computer profile tools

- `computer`: PNG screenshot, display geometry, and visual capabilities.
  Screenshots retain the service state header and coordinate transforms.
- `accessibility`: discover roots/windows, inspect capabilities, capture retained
  actionable/tree snapshots, search, expand, inspect fields, and read text.
- `computer_action`: typed action batches through `/actions`, with a required
  observed `state_id`, explicit targets, deadline and optional idempotency key.
  Includes single/double/triple clicks, motion/drag/scroll, keyboard and bounded
  key holds, text clipboard paste, and native semantic actions.
- `zoom_screenshot`: crop/enlarge a saved observation locally with original image
  dimensions and a mapping back to original pixels. It neither captures a new
  desktop state nor changes the target. Invalid bounds, nested zooms, and output
  dimensions above 2048 pixels are rejected. Parser-index actions remain absent.

Observe first. Visual points/regions specify their coordinate space; use
`capture_px` for screenshot pixels and `desktop_px` for desktop coordinates.
Capture a discovered window root for focused keyboard input. Semantic actions
use refs from their retained accessibility state. Actions in a batch must share
one lane. Follow successor evidence or take a fresh observation before acting
again. The agent does not silently obtain a replacement state for a mutation.

HTTP `ok` acknowledges a transaction, not successful execution. Tool results
retain per-action execution, verification, cleanup, errors and successor state
IDs. Mutations are never automatically retried. If supplied, an idempotency key
belongs to one exact request and must not be reused for a different intent.

Inline and service-hosted PNG artifacts are checked against the declared size
and SHA-256 digest and passed through the existing model image/evidence storage.
Artifact fetch failures preserve transaction facts and report `observation_error`.
Configured parser output remains advisory; parser element indices are not native
accessibility refs. Legacy zoom and clipboard-read endpoints are not present on
the new HTTP surface. XML exports, browser JavaScript actions, and custom action
verification expressions are not exposed by these tools.

Browser routes remain compatible. Synchronous terminal commands now retain
nonzero-exit results, including `success`, `return_code`, `output`, `error`, and
working directory, instead of turning them into generic service failures.

## Validation

`python -m unittest discover -s tests -v` covers mocked HTTP contracts and agent
execution. Live desktop behavior still requires a configured new service and
target credentials; the default suite does not operate a desktop.

To additionally compare request serialization with the service's checked-in
OpenAPI and golden action examples, install `jsonschema` in the test environment
and run:

```sh
NEMOCUA_SERVICES_ROOT=/path/to/services-main-ax \
  python -m unittest discover -s tests -p test_interaction_contract.py -v
```

For a real desktop smoke test without model credentials, configure an exclusively
assigned test desktop and run:

```sh
NEMOCUA_NATIVE_INTERACTION_CONFIG=/path/to/agent-config.toml \
  python -m unittest discover -s tests -p test_native_interaction.py -v
```

This moves the pointer and checks observation, authenticated screenshot retrieval,
action outcomes, idempotency replay, missing-state rejection, and executor image
persistence. It uses a scripted model to drive the actual executor and real HTTP
client. It does not qualify a model's ability to choose tools autonomously.

### Live qualification, September 23, 2026

Tested the pinned `main-ax` source in a separate Ubuntu 24.04.4 ARM64 VM clone,
with X11/XTest and AT-SPI. HTTPS certificate verification and bearer authentication
were enabled. Neither the original agent worktree nor existing VMs were changed.

Final combined regression, contract, and live smoke run: **303 tests, 271 passed,
32 optional tests skipped, zero failures**. The inline-image smoke run also passed
both tests separately. `git diff --check` passed.

- Both inline PNGs and service-hosted screenshot artifacts passed the live smoke
  tests, including image persistence through the executor.
- Real pointer movement, clicks, hotkeys, typing, and saving succeeded. A separate
  VM file read confirmed the exact text saved through the GUI.
- Accessibility roots/windows/capabilities, retained snapshots, search, expansion,
  inspection, and text reads succeeded. A native `set_text` action was confirmed
  through a fresh accessibility snapshot and text read.
- Reusing an idempotency key returned the same transaction without redispatch.
  A missing state requested fresh observation. Invalid bearer credentials and an
  untrusted TLS certificate were rejected.
- Contract tests cover every exposed action discriminator against the service's
  golden examples, plus all exposed observation/accessibility routes.

The VM needed its graphical session's D-Bus address and installed system AT-SPI
bindings exposed to the service environment. Without them, the service correctly
advertised semantic observation as unavailable.

This does not qualify every action on every platform. macOS/Windows native
behavior, OSWorld integration, and autonomous model-driven workflows were not
exercised in this run. Their applicable unit
tests remain part of the regression suite; optional live tests require their own
configured targets.

### Live browser and terminal follow-up

The same isolated Ubuntu VM also ran the pinned `main-ax` browser and terminal
source behind authenticated HTTPS. Browser automation used Chromium through the
service's Linux shared-CDP mode and a fresh profile. The source-mode environment
needed `pydantic-settings`, the VM desktop's X11 authorization, and a fresh profile
to avoid a Chromium lock inherited from the cloned base VM.

Passed live checks:

- Browser: session creation, navigation, DOM/content observations through the
  real executor, input, dropdown options/selection, button clicks with visible
  result verification, link navigation, back, refresh, and session cleanup.
- Browser: malformed dropdown selection returned HTTP 422 and did not replace
  the agent's browser session.
- Terminal: synchronous and asynchronous successful commands and exit-code-7
  failures, output preservation, Unicode file write/read and independent byte
  verification through a shell command, file/directory checks, and cleanup.
- Terminal executor: a failed command preserved `success=false`, output, and
  exit code 7 as tool evidence rather than failing with a generic service error.
- Both services rejected invalid bearer credentials (HTTP 403) and certificates
  not trusted by the agent.

Result: all four tests in `test_native_service_smoke.py` passed, plus the existing
live synchronous/asynchronous terminal-failure test (five live tests total).
The three model-driven tests in `test_native_executor.py` remained skipped.

**Browser image limitation found:** `browser_service/services/browser_service.py`
captures a screenshot in `get_current_state`, but
`browser_service/api/state_routes.py` returns only `result.output` and omits
`result.screenshot`. The agent therefore receives DOM/text evidence but no browser
image from that endpoint. The live image-persistence assertion exposed this gap;
the browser smoke test now checks the DOM contract and does not claim screenshot
coverage. Fixing it requires a browser-service response change. No service source
was modified during qualification.

To repeat, serve `tests/fixtures/browser_service_smoke` on the target VM (for
example with `python3 -m http.server 18080 --bind 127.0.0.1` from that directory),
then run on the agent host:

```sh
NEMOCUA_NATIVE_SERVICES_CONFIG=/path/to/agent-config.toml \
NEMOCUA_NATIVE_BROWSER_FIXTURE_URL=http://127.0.0.1:18080/ \
  python -m unittest discover -s tests -p test_native_service_smoke.py -v

NEMOCUA_NATIVE_TERMINAL_CONFIG=/path/to/agent-config.toml \
  python -m unittest discover -s tests -p test_native_executor.py -v
```

The fixture URL is resolved by the browser on the VM. These tests use real HTTP
and real browser/shell execution; scripted model responses drive the executor
checks without requiring a model API. This is not autonomous model qualification.

## Local zoom validation (2026-09-28)

Zoom was exercised in five fresh OSWorld runs with Opus 5 and no compaction.
GIMP, Calc, Writer and VS Code scored 1; Amazon scored 0 after its plan revisited
Amazon during verification and recreated cookies. This matched the prior 4/5
service-update smoke result. No zoom errors were recorded. All five VMs terminated.
Parser inference was disabled in those runs; parser-index clicking is not part
of this change. Full traces and the comparison are in the benchmark worktree at
`results_nemocua/visual-tools-smoke-20260928T161220Z/results.md`.

## Verification and execution context

Hosts can supply `Orchestrator(..., execution_context=...)` for environment
capabilities and restrictions. These reach planning, execution and assessment
separately from the original user query and requirement list. The context is
bound to the checkpoint configuration: resume must supply the same context.
Existing callers that omit it retain their configuration fingerprint.

Planning and execution should preserve the requested end state during verification.
Assessment must consider whether subsequent actions invalidate earlier evidence,
while retaining earlier evidence when later work is unrelated. This is a general
model instruction, not a deterministic proof of arbitrary desktop state; live
evaluator results remain the qualification. No service API or evaluator changes
are involved.

Ten fresh Opus 5 smoke attempts with this change produced nine evaluator scores
of 1 and one preflight error. Seven were clean agent completions: Impress passed
evaluation but stopped on an ineligible evidence citation after replanning; VS Code
passed evaluation but entered recovery after a screenshot connection failure.
Amazon passed cleanly without revisiting the site during final verification.
Details and preserved traces: benchmark `results_nemocua/verification-smoke-20260928T165702Z/results.md`.

### Review follow-up: evidence, admission and resume

- Preserve both browser `result` and interaction `data` when screenshot decoding or
  artifact storage fails; remove image payloads but retain the acknowledged outcomes.
- Canonical interaction 4xx envelopes represent rejected admission. Correctable
  arguments/stale state become model feedback; authentication, policy, capacity and
  unknown rejections fail definitively. Transport failures, malformed responses and
  server failures remain uncertain for mutating calls.
- Recovery fingerprints include service/root identity, resource epoch, geometry and
  focus alongside pixels. Capture IDs and timestamps are excluded because each
  observation mints a new ID. Pending approval still authorizes only its exact saved
  arguments: an expired state is rejected and a replacement action requires its own
  approval. Existing checkpoints with the old pixel-only fingerprint conservatively
  require renewed recovery/approval on their first resume.
- Observation arguments retain validated nested action names, never their sensitive
  text, targets or payloads.
- Services MR !47 supplies browser-state screenshots. The executor contract test
  covers that response and image-failure paths; the native browser smoke now requires
  the screenshot too. The earlier live qualification above predates that service fix
  and does not qualify the updated screenshot path.

### Bounded planner recovery

Planning, replanning and completion assessment give clearer schema feedback for
malformed list fields, missing fields and unexpected fields, with up to two
corrections per output tool. Transient provider failures now use the shared bounded
retry policy described in [budgets and audit](budgets-and-audit.md#provider-and-tool-recovery),
without adding a correction prompt. Provider retries are counted separately from
output corrections. Every attempt still reserves and records a request, respects any
configured global cap, and leaves execution tools untouched.

Before validation, `propose_plan` arguments in which the model leaked its tool-call
markup are repaired deterministically. Two recorded forms are handled: a whole field
embedded in another (for example `requirements` holding `<parameter name="steps">[...]`)
and lists split into positional fields (`<parameter name="$0">...` followed by `$1`,
`2`, ...). The repaired arguments still go through normal plan validation. Ambiguous
or flattened structures, such as step fields spilled to the top level, are left to the
model's correction round. A repair can lose the planner's own derived requirements
when the leak replaced them; the user's query always remains requirement `r1`. Each
repair is recorded as a `plan_arguments_repaired` audit event with the lost fields.
