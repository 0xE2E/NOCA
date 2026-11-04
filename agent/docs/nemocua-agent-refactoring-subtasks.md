# NemoCUA Agent Phase 1 Implementation Checklist

Status: Steps 01–07 implemented; native service failure qualification (03.4) remains open. Step 08 deployment integration is implemented and final workflow/platform qualification is in progress. See the evidence and blockers below.
Design: [NemoCUA Agent Architecture: Phase 1](nemocua-agent-revised-design.md).

This checklist replaces the previous 14-step migration plan. It establishes the
core architecture in eight steps. `nvlumina` and `nvlumina-refactor` are reference
implementations, not required source trees or compatibility contracts.

NVLumina's current capability is a regression baseline, not a ceiling. Preserve
existing workflow capability and evaluate new, more demanding tasks through the
same general planning and execution path. Phase 1 bounds implementation scope,
not task complexity. Basic tool checks support development but do not establish
release readiness. Memory, skills, and self-evolution remain deferred as agreed.

Each checkbox has a concrete completion condition. A subtask can be delivered in
one or more changes; it does not imply another component or abstraction. Record the
implementation change and relevant test or scenario evidence when marking work complete.

## Implementation Order

| Step | Deliverable | Dependencies |
| --- | --- | --- |
| 01 | Core contracts and reference scenarios | None |
| 02 | Installable CLI and explicit configuration | 01 |
| 03 | Pydantic AI executor, profiles, and real service integration | 02 |
| 04 | SQLite persistence | 02; can proceed alongside 03 |
| 05 | Planning, orchestration, and execution modes | 03, 04 |
| 06 | Human interaction and task controls | 05 |
| 07 | Bounded recovery | 06 |
| 08 | Deployment and end-to-end validation | 07; consumer integration can begin earlier |

![Phase 1 implementation dependencies](diagrams/phase1-dependencies.png)

[Open dependency diagram](diagrams/phase1-dependencies.png) · [SVG](diagrams/phase1-dependencies.svg) · [Source](diagrams/phase1-dependencies.dot)

## Step 01: Define Core Contracts and Reference Scenarios

**Outcome:** a small, testable scope before implementation grows.

Task 1 specifications (complete; live validation remains in later tasks):

- [Commands and data contracts](task-1/contracts.md) — 01.1 and 01.3.
- [Functionality baseline](task-1/scenarios.md) — 01.2, workflow references and known issues.
- [Recovery and deployment](task-1/recovery.md) — 01.4.

- [x] **01.1: Define task commands and lifecycle.** Specify run, status/result/events,
  pause, stop, respond, resume, and user-requested/automatic replan behavior. Define execution-mode
  selection, task ownership, and whether stopped tasks are resumable.
  **Complete when:** expected outcomes for each command and invalid transition are
  documented without requiring an HTTP server or old script compatibility.
- [x] **01.2: Select full workflows for regression and capability validation.** Choose actual workflows
  representative of the task complexity NVLumina handles today. Preserve their
  objectives and difficulty; cover multi-step planning, dependent work, relevant
  computer/browser/terminal operations, parallel work where appropriate, replanning,
  interruptions, and user input across the selected workflows. Reuse useful tests
  while excluding known legacy defects. Include new, more demanding workflows with
  expected outcomes based on user requirements, independent of legacy support.
  **Complete when:** each workflow has an observable expected outcome and recorded
  baseline behavior where available, independent of exact prompts, class structure,
  or old file formats. Coverage includes existing and new workflows and demonstrates
  full task capability, not only isolated tool calls.
- [x] **01.3: Define the minimum boundary data.** Specify task/plan/step data,
  execution results/history, and human requests/responses. Include only fields
  required by the selected scenarios and queries.
  **Complete when:** examples cover success, failure, and awaiting input, without
  a factory/manager/interface for every data type.
- [x] **01.4: Define recovery and deployment scope.** Record supported host/target
  combinations, persistent storage, one active task per agent instance, and exclusive
  target assignment. Distinguish progress recovery from environment restoration.
  **Complete when:** interruption scenarios and the Phase 1 exclusions are explicit.

## Step 02: Create the Standalone Package and CLI

**Outcome:** the installed application starts with explicit configuration.

Implementation and evidence: [Task 2 usage/configuration and validation](task-2/README.md).
The installed wheel passes 37 tests, including offline/read-only and legacy comparisons;
25 existing legacy CLI/routing tests also pass. Task handlers arrive in later steps
and currently return an explicit unsupported error without changing state.

- [x] **02.1: Create the minimal package.** Add package metadata, `nemocua_agent`,
  the `nemocua-agent` executable, and `python -m nemocua_agent`. Begin with the
  small module layout in the design.
  **Complete when:** both entrypoints show help from a non-editable wheel outside
  the checkout, with no adjacent-repository imports.
- [x] **02.2: Implement configuration loading.** Resolve explicit configuration and
  environment values for models, limits, service URLs, auth, CA paths, and storage.
  Document precedence, browser model overrides and the shared model-request budget;
  redact secrets in inspection output.
  **Complete when:** valid settings load predictably and missing execution settings
  produce useful errors without import-time network requests.
- [x] **02.3: Define command input/output behavior.** Implement parsing, validation,
  structured results, and diagnostic separation for the agreed commands. Connect
  handlers as their execution/persistence implementations become available.
  **Complete when:** command-contract tests establish argument validation, error
  output, and execution-mode selection without legacy adapters.
- [x] **02.4: Verify package portability.** Include required resources and use external
  paths for state/artifacts. Keep optional enterprise integrations out of startup.
  **Complete when:** imports, help, and config inspection work with network access
  disabled and an unwritable package installation directory.

## Step 03: Implement the Executor, Profiles, and Services

**Outcome:** Pydantic AI can perform native operations through all three services.

[Implementation and evidence](task-3/README.md): installed-wheel checks and all three
native profile scenarios pass on a Linux arm64 target from a macOS arm64 agent host.
Executor implementation and basic scenarios pass. The [failure qualification](task-3/README.md#expanded-audit-and-terminal-failure-qualification)
found a live terminal-service exit-code defect, leaving failure qualification open.
Full workflow and deployment-matrix acceptance remains in 08.3.

- [x] **03.1: Implement one concrete executor.** Accept a step, profile, model/client
  dependencies, and task context; return a typed result or interruption. Support
  termination, usage limits, ordered side-effecting tools, approval deferral and cleanup.
  **Complete when:** deterministic execution cases pass without framework selection
  or legacy agent construction.
- [x] **03.2: Add the required service tools and clients.** Reuse or adapt selected
  computer/browser/terminal clients, preserving auth, CA verification, request/result
  handling, image association, command/session identity, and cleanup.
  **Complete when:** client contract tests cover successful and failed requests
  for all three services. No service server or Lite bridge is included.
- [x] **03.3: Define and exercise the three profiles.** Provide explicit instructions,
  tool sets, model-role keys, and limits for `computer_use`, `browser_use`, and
  `terminal_use`. Browser use has no shell, local file or transfer tools; explicit
  file/command work belongs to terminal steps. Separate profile identity from display labels.
  **Complete when:** each profile passes a native-service scenario: desktop action
  with screenshot, browser navigation/session operation, and terminal command/output.
  These are integration checks; full workflow acceptance remains required in 08.3.
- [ ] **03.4: Validate execution failures and evidence.** Cover service errors,
  provider failures, timeouts, tool-result IDs, pending operations, and artifacts.
  **Complete when:** failures remain distinguishable from success, resources are
  cleaned up, and execution evidence identifies profile, environment, and outcome.
  **Open dependency:** services `0.0.66-dev-v33` reports exit code 0 for a command
  that exits 7, both synchronously and asynchronously. Client fault tests pass;
  native failure qualification requires a terminal-service fix and rerun.

## Step 04: Add SQLite Persistence

**Outcome:** task state is consistent and inspectable after process restart.

[Implementation and evidence](task-4/README.md): SQLite storage, local ownership,
request primitives and persisted queries are implemented. Installed-wheel checks
pass on macOS; managed lifecycle integration remains in Steps 05–07.

- [x] **04.1: Implement the smallest useful schema and store.** Persist tasks/plans,
  step progress, history, pending human/control requests, and events. Use nested JSON
  where separate queryable fields are unnecessary; add basic schema versioning.
  **Complete when:** concrete store operations round-trip representative task data
  without a generic persistence backend or legacy importer.
- [x] **04.2: Commit related state together.** Write step outcomes, task progress,
  and corresponding events in short transactions. Serialize executor-result writes
  through the orchestrator/store; keep model/tool/user waits outside transactions.
  Account for separate CLI control/response writers with a bounded busy timeout
  and a clear retryable error on contention timeout. WAL does not enable multiple writers.
  **Complete when:** failure during a transaction cannot leave a partially committed
  step transition; simultaneous step completions and CLI writes preserve committed
  results, timeouts never report false success, and concurrent status queries return
  valid committed data.
- [x] **04.3: Implement local execution ownership and controls.** Prevent duplicate
  task runners, queue control requests, and define safe stale-owner recovery.
  **Complete when:** simultaneous run/resume attempts cannot create competing
  executors and repeated control/response submissions have defined outcomes.
- [x] **04.4: Connect persisted queries and artifacts.** Wire status, result, and
  events to the store; retain artifact files through references and validate missing
  artifacts. Configure storage outside the installed package.
  **Complete when:** a fresh command process can inspect completed and interrupted
  tasks without invoking a model, and artifact writes have clear failure handling.

## Step 05: Implement Planning and Orchestration

**Outcome:** a task executes end to end in the user-selected mode.

[Implementation and validation](task-5/README.md): typed planning, activation, managed
execution, mode/conflict scheduling, completion checks and bounded replanning are
implemented. Installed-package regressions and native sequential/parallel workflows
passed. Step 05 implementation is complete and ready for review. The validation
record identifies external service defects; continuation/recovery acceptance is
tracked in Step 07 and is not claimed as complete.

- [x] **05.1: Implement initial planning.** Use Pydantic AI to produce a small plan.
  Validate IDs, profile assignments, dependency references, and cycles before storing it.
  **Complete when:** valid plans activate and invalid plans fail clearly without
  launching workers or corrupting prior state.
- [x] **05.2: Implement the orchestrator execution loop.** Select eligible steps,
  invoke the executor asynchronously, and commit outcomes. Assemble context from
  task instructions and prior results; no notebook/memory subsystem is required.
  **Complete when:** a multi-step task produces persisted, inspectable results through
  one lifecycle owner, without separate scheduler/finalizer manager hierarchies.
  Test the Task 1 transition table and completion checks, including completion/control
  races, unresolved outcomes, unmet requirements and typed evidence references.
- [x] **05.3: Implement sequential and parallel scheduling.** Persist the user's mode,
  enforce concurrency limits and shared-target conflicts, and reconsider deferred
  steps when resources are released. Propagate failed prerequisites.
  **Complete when:** two conflicting ready steps both run in sequence, independent
  steps can overlap in parallel mode, and unfinished required work cannot report success.
- [x] **05.4: Implement bounded replanning.** Accept new user context and automatically
  request plan changes for failed/unexpected results or unmet completion checks when
  enough information is available. Quiesce work, validate and activate replacements
  through the orchestrator; preserve previous plans/outcomes on rejection.
  **Complete when:** tests cover both triggers, reuse of verified results, invalid
  replacements, clarification, unchanged failed plans and budget exhaustion. Usage
  survives plan changes; uncertain action outcomes block further execution. Compare
  automatic adjustment with NVLumina's checkpoint behavior and test correction of
  missing work after the final planned step.
  Resume with preserved usage and reconciliation before replay are tracked in
  07.1 and 07.3, with their combined acceptance test in 07.4.

## Step 06: Add Human Interaction and Controls

**Outcome:** user input and action confirmations work through CLI commands.

Implementation and validation: [human interaction notes](task-6/README.md).
Graceful respond/resume is included here; crash recovery and ambiguous-action
reconciliation remain Step 07. The companion outer-CLI change is required for 06.3.

- [x] **06.1: Implement durable human requests.** Represent requirements gathering,
  clarification, and action confirmation with request IDs and relevant context.
  Pause the whole task at safe boundaries before awaiting input.
  **Complete when:** active work is accounted for, requests survive process exit,
  and the executor does not treat a human request as a successful tool result.
- [x] **06.2: Enforce responses and confirmations.** Validate task/request identity,
  consume responses once, and bind confirmations to the proposed action/arguments.
  Invalidate approvals when the action or plan changes.
  **Complete when:** denied, duplicate, stale, or mismatched responses cannot authorize
  execution, and valid clarification/approval allows the intended continuation.
- [x] **06.3: Connect outer and local CLI interaction.** Have `nemocua-cli` display
  pending requests and context via agent queries, then invoke respond/resume.
  Provide the equivalent direct local command sequence.
  **Complete when:** both paths can complete a clarification and confirmation scenario
  without direct outer-CLI database access or an agent HTTP server.
- [x] **06.4: Implement pause and stop behavior.** Consume queued controls, stop
  scheduling, settle active work at safe boundaries, and persist the agreed terminal
  or paused state. The execution process can then exit.
  **Complete when:** acknowledgement follows durable progress, active actions are
  not described as rolled back, and commands follow the lifecycle defined in 01.1.

## Step 07: Implement Bounded Recovery

**Outcome:** continuation after interruption has explicit, testable limits.

Implementation and validation: [bounded recovery notes](task-7/README.md).

- [x] **07.1: Resume persisted task progress.** Load the plan, mode, confirmed results,
  pending human state, cumulative request usage, and recoverable execution history
  in a new process, including tasks that were replanned before pausing.
  **Complete when:** a graceful pause can resume without duplicating confirmed
  completed work, consuming a response twice, or resetting the request budget.
- [x] **07.2: Revalidate the controlled target.** Obtain fresh screenshots/state and
  check relevant session/operation references before continuing interrupted work.
  **Complete when:** changed or unavailable target state causes explicit clarification,
  replan, or failure rather than continuation based only on stale observations.
- [x] **07.3: Handle ambiguous side effects.** Distinguish an operation's confirmed
  result from an action that may have happened before a crash. Reconcile through
  available observations or request human input before repeating it.
  **Complete when:** a simulated submission/command success followed by lost result
  persistence does not trigger blind replay or claim environment restoration;
  resuming or replacing a plan cannot bypass reconciliation of uncertain actions.
- [x] **07.4: Validate the recovery matrix.** Exercise graceful pause, killed process,
  failed model/service calls, lost session, missing artifact, and uncertain action
  for the relevant profiles.
  **Complete when:** each case has a recorded outcome and no task with unresolved
  required work is reported successful. Include replan followed by pause/process
  interruption and resume: usage stays cumulative, confirmed work is not duplicated,
  and uncertain actions are reconciled before replay (moved from 05.4).

Container-build draft: the wheel-based Dockerfile and initial image validation
were brought forward in a separate change and are now included with Step 07; see
the [container build notes](container.md). CI builds both Linux architectures; full
outer-CLI/image integration remains Step 08.

## Step 08: Validate Deployment and Core Behavior

Implementation, commands and acceptance gaps: [deployment qualification](task-8/README.md).

**Outcome:** the architecture works through the actual CLI, image, model, services,
and SQLite persistence path.

- [x] **08.1: Complete outer-CLI and image integration.** Update command builders,
  image selection, config delivery, storage mounts, and log/result handling in
  the actual outer CLI (`NemoCUA` checkout). Coordinate image lifecycle rather than assuming `/app/run*.py`.
  **Complete when:** the outer CLI launches and controls the installed agent,
  including human responses, without Lite or old scripts in this package.
- [ ] **08.2: Run local and sandbox artifact validation.** Install the non-editable
  wheel outside the source tree and use the same artifact in the image. Exercise
  supported target environments and process-restart persistence.
  **Complete when:** both deployments pass the core command/service scenarios;
  local remote-service execution needs no Docker daemon or internal CSS lookup.
- [ ] **08.3: Validate existing and new full workflows.** Execute
  the workflows selected in 01.2 with their original objectives and difficulty.
  Cover all profiles, both modes, user-requested/automatic replan, clarification/confirmation,
  failures, cleanup, and recovery. Compare meaningful outcomes against the recorded
  NVLumina behavior where available; investigate capability regressions instead of
  simplifying tasks. Evaluate new, more demanding workflows against their own
  acceptance criteria without requiring legacy support.
  **Complete when:** full workflows meet their acceptance criteria and evidence records
  package/dependency versions, environment, expected/actual outcomes, and remaining
  limitations. Basic tool checks alone cannot satisfy this subtask.
- [ ] **08.4: Finalize scope and operational documentation.** Publish the implemented
  CLI/configuration, service requirements, deployment/storage behavior, and recovery
  limits in the repository. Remove unused scaffolding and dependencies.
  **Complete when:** the release criteria below pass and the package contains no
  legacy engine, framework selector, HTTP server, separate Lite runtime, or unused Phase 2 framework.

## Phase 1 Release Criteria

| Area | Required evidence |
| --- | --- |
| Architecture | One concrete Pydantic AI executor; a small orchestrator; no mandatory subprocess or framework-selection layer. |
| Task capability | Existing regression workflows and selected new, more demanding workflows meet their acceptance criteria. NVLumina is a baseline, not a ceiling; isolated tool checks are insufficient. |
| Services | Native computer, browser, and terminal operations with authentication, TLS where configured, useful errors, and cleanup. |
| Execution modes | User-selected mode persists; conflicts serialize, deferred steps execute, and required-step failures prevent false success. |
| SQLite | Transactional state changes, inspectable results after restart, no duplicate runner, and documented persistent storage. |
| Human interaction | Local and outer CLI clarification/confirmation, durable requests, scoped decisions, and stale/duplicate-response handling. |
| Recovery | Graceful resume and crash recovery tested separately; fresh target observations; no blind replay of ambiguous operations. |
| Distribution | Installed wheel and sandbox image execute the same core scenarios without source-checkout assumptions. |
| Simplicity | Every retained component/dependency serves a Phase 1 flow; no historical-format migration or unused extension infrastructure. |

## Deferred Work

Memory and knowledge retrieval, notebook infrastructure, skills, self-evolution,
rich reporting, subprocess isolation, distributed scheduling, advanced environment
recovery, and compatibility migration require a separate demonstrated need and
scope. Lite mode is limited to the model-free `lite-*` commands in [Lite mode](lite.md). These capabilities do not add subtasks,
interfaces, or placeholders to this Phase 1 implementation.
