# NemoCUA Agent Architecture: Phase 1

Status: Proposed architecture; implementation pending.
Source: [`agent/` in NVIDIA/NemoCUA](https://github.com/NVIDIA/NemoCUA/tree/main/agent).

## 1. Objective and Scope

Phase 1 establishes a small, working agent architecture: a standalone CLI, an
orchestrator, Pydantic AI execution, real computer/browser/terminal service
integration, and SQLite persistence. The same package runs locally or inside an
agent sandbox launched by `nemocua-cli`.

`nvlumina` and `nvlumina-refactor` provide behavioral references and selectively
reusable code. Their directory structure, class hierarchy, file formats, and
entrypoints are not requirements for the new implementation.

NVLumina's current capability provides a regression baseline, not a ceiling for
NemoCUA. The agent should support existing workflows and new, more demanding tasks
through general planning and execution, without restrictions tied to the legacy
task catalog. Phase 1 limits the components and extensions implemented; it does
not impose a task-complexity ceiling or guarantee success on every task.
Acceptance requires full workflows, including multi-step planning and execution
across the relevant tools and profiles. Memory, skills, and self-evolution remain
deferred. Keep the implementation small while allowing task capability to grow.

The [implementation checklist](nemocua-agent-refactoring-subtasks.md) defines eight
steps with explicit completion conditions. It supersedes the previous migration
checklist.

### Design Rules

- Implement concrete responsibilities with the fewest components needed to test them.
- Use Pydantic AI as the only agent execution engine. No framework selector or legacy fallback.
- Keep scheduling inside the orchestrator initially. Use one process with async execution.
- Keep application state in SQLite and large artifacts in files referenced by the database.
- Use CLI commands for launch, queries, controls, and human responses. No agent HTTP server.
- Add an abstraction, process boundary, or dependency only for a demonstrated requirement.
- Keep future extensions out of Phase 1, including their registries and placeholder interfaces.

### Included in Phase 1

- Initial planning, user-requested replanning and bounded automatic plan adjustment.
- The `computer_use`, `browser_use`, and `terminal_use` profiles and their service clients.
- User-selected sequential or parallel step execution.
- Task progress, results, execution history, control requests, and events in SQLite.
- Pause, stop, human questions/confirmations, and bounded recovery after interruption.
- Basic logs, status, results, and artifact references.
- Installed-package, local, sandbox, and legacy-reference validation.

### Deferred or External

- Lite mode ships in this package as one-shot, model-free commands for direct
  service requests ([Lite mode](lite.md)); it adds no server.
- Persistent memory, knowledge retrieval, notebook infrastructure, skills, and
  self-evolution are Phase 2 work. Phase 1 uses task instructions and prior results.
- Historical checkpoint imports, old script aliases, and old JSON schemas are not
  Phase 1 requirements. Add compatibility only for an identified consumer need.
- Subprocess isolation, distributed scheduling,
  environment rollback, rich reporting, and plugin frameworks are deferred.
- The service implementations remain in `nemocua-services`.

## 2. Architecture and Ownership

![Revised NemoCUA Agent Architecture: Phase 1](diagrams/phase1-architecture.png)

[Open diagram](diagrams/phase1-architecture.png) · [SVG](diagrams/phase1-architecture.svg) · [Diagram source](diagrams/phase1-architecture.dot)

Boxes describe responsibilities, not mandatory classes or separate processes.
The initial implementation can use functions and a few concrete classes.

| Component | Responsibility |
| --- | --- |
| `nemocua-cli` | Launch/control the agent, supply model/service/storage configuration, select execution mode, display progress and human requests, and submit responses. |
| Agent CLI | Validate commands, start execution, read stored state, and submit controls through agent-owned code. It is also usable directly from a local shell. |
| Orchestrator | Own task lifecycle, plan activation, step eligibility, concurrency, human-request enforcement, results, and persistence. |
| Planner | Generate and validate an initial or replacement plan using Pydantic AI. Return a proposal for the orchestrator to activate. |
| Executor | Execute a step using Pydantic AI, profile configuration, tools, and task context. Return a result or interruption needing orchestration handling. |
| Profiles | Define the three sets of instructions, tools, model roles, and limits. Profile identity is separate from a worker display name. |
| Agent tools and clients | Translate tool calls into authenticated service requests and normalize observations, failures, sessions, and artifacts. |
| SQLite store | Provide concrete persistence operations and short transactions for task state, history, requests, and events. |
| `nemocua-services` | Perform computer, browser, and terminal operations against the controlled target environment. |

Pydantic AI is used by the planner and executor without a separate framework
integration layer. The orchestrator determines what work runs next. Model and
service configuration remain explicit dependencies.

## 3. Task Execution

1. The user starts a task with a query and an execution mode.
2. The agent validates configuration and acquires local execution ownership so a
   second process cannot start the same task concurrently.
3. The planner produces a small plan of steps, profile assignments, and dependencies.
4. The orchestrator validates and persists the plan, then selects eligible steps.
5. The executor runs each selected step through its profile and service tools.
6. The orchestrator records results and either continues, handles a control/human
   request, or finalizes the task.

### Sequential and Parallel Modes

The user selects `sequential` or `parallel` when starting the task; the choice is
persisted and reused on resume.

- Sequential mode executes one dependency-ready step at a time.
- Parallel mode executes independent ready steps up to a configured limit.
- Conflicting computer/browser operations on the same target remain serialized.
- Deferred steps remain pending and are reconsidered after resources are released.
- Failed prerequisites block dependent work. Unfinished required work cannot be
  reported as a successful task.

Phase 1 supports one active task per agent instance, with parallelism within that
task. The deployment must avoid competing agent instances controlling the same
target. This bounded scope avoids a distributed resource-locking system.

### Planning and Replanning

The planner returns step IDs, descriptions, profile assignments, and dependencies.
Validate unique IDs, known profiles, valid dependency references, and absence of
cycles before activating a plan.

Replanning uses task requirements and available results, triggered by new user
context or automatically when execution results or unmet completion checks require
an actionable plan change. Quiesce active execution before replacing the plan;
validate and activate it through the orchestrator. Preserve committed plans and
outcomes, and explicitly reuse verified results rather than copying completion by ID.
Planning, execution and verification share a finite task budget that does not reset
on replan/resume. Do not repeat unchanged failed plans or replay uncertain actions.
Ask for input when information/approval is missing; fail with partial results when
continuation is impossible or budget is exhausted. Advanced plan-edit frameworks
remain deferred. The [core contracts](task-1/contracts.md#task-transitions) define
transitions and completion checks, including requirement coverage and typed evidence.

### Profiles and Service Integration

| Profile | Required core behavior |
| --- | --- |
| `computer_use` | Desktop actions, fresh screenshots, image/tool-result association, and configured parser behavior where required. |
| `browser_use` | Browser-only navigation, sessions, interactions and download status/path verification. Host/target commands, local files and transfer tools are excluded; file/command work uses a separate terminal step. |
| `terminal_use` | Target command submission, state/output retrieval, exit status, timeouts and file/artifact operations. Explicit agent-host file/command work is available here under the caller's approval policy; it is distinct from target execution. |

Planning is handled by the Pydantic AI planner, not an execution profile.
Verification gathers evidence through the relevant execution profile; the
orchestrator enforces completion checks. No planner/verifier profiles or separate
verifier agent are needed.

Shared capabilities include termination, task context, and requesting human input.
Optional legacy tools such as MCP or auxiliary completion tools are brought over
only if a selected Phase 1 scenario requires them.

Preserve authentication, CA verification, service routes, tool-result correlation,
and session cleanup. Serialize side-effecting tool calls within an executor run
initially; step parallelism is controlled by the orchestrator.

## 4. Minimal Data and SQLite Persistence

Use a small set of typed data at actual boundaries:

| Data | Minimum purpose |
| --- | --- |
| Task | Query, execution mode, status, current plan, progress, and final result. |
| Plan/step | Step identity, description, profile, dependencies, status, and output. |
| Execution result | Completion/failure/interruption, observations, usage, and recoverable execution history. |
| Human request | Request identity, task/step association, question or confirmation details, status, and response. |

These concepts do not each require a manager, factory, repository interface, and
serializer. Start with concrete store methods and built-in SQLite access. Use JSON
for nested plan/history payloads where individual fields do not need querying;
add columns or tables only for a demonstrated query or consistency requirement.

Persist task/step progress, execution history, pending human and control requests,
and operational events. Related changes, such as a step result and its progress
event, commit in the same transaction. Add basic schema versioning for new releases;
there is no legacy data importer in Phase 1.

SQLite supports one write transaction at a time per database, even when agents
execute concurrently. Parallel executors return results to the orchestrator, which
serializes their persistence through the concrete store. Keep transactions short
and do not hold them across model calls, service requests, or user waits.
[SQLite transaction documentation](https://sqlite.org/lang_transaction.html).

Separate CLI commands that record controls or human responses also write to this
database. Use a bounded SQLite busy timeout for contention and report a clear
retryable error if the wait expires; never acknowledge a write that did not commit.
An in-process lock alone does not coordinate these separate command processes.
Validate simultaneous step completions and CLI writes without adding a writer
service or general-purpose queue framework.

The database lives on persistent local storage available to agent command
invocations. WAL is an option for concurrent queries and short writes after
validating the storage environment; it is not suitable for a shared network
filesystem. WAL allows readers to overlap a writer; it does not allow simultaneous
writers. [SQLite WAL documentation](https://sqlite.org/wal.html).

Screenshots, downloads, and other large artifacts remain files with database
references. Database transactions do not make external artifact writes atomic;
write artifacts before committing references and detect missing artifacts on read.
Storage must survive process restart. Sandbox deletion/replacement retention is
an explicit deployment policy, not an automatic property of SQLite.

The outer CLI does not read or modify the database directly. A simple local
ownership mechanism prevents duplicate execution; a distributed lease service,
event-sourced architecture, and generic persistence backend are unnecessary here.

## 5. CLI Controls and Human Interaction

The proposed command vocabulary is intentionally small. Final flag details are
settled with the outer-CLI integration, not inherited from all legacy scripts.

| Command | Purpose |
| --- | --- |
| `run --task-id ID --query TEXT --mode sequential\|parallel` | Start a new task and run it in the foreground. The outer CLI can launch this as a background process. |
| `status`, `result`, `events` with `--task-id ID` | Inspect persisted task state and output; structured output supports the outer CLI. |
| `pause`, `stop` with `--task-id ID` | Persist a control request for the active orchestrator. |
| `respond --task-id ID --request-id ID ...` | Record an answer or decision for a pending human request. |
| `resume --task-id ID` | Start a new execution process from valid persisted progress. |
| `replan --task-id ID --message TEXT` | Submit new context for an explicit replacement plan at a safe boundary. |

Commands execute agent-owned application code. An active orchestrator checks queued
controls at safe boundaries. A pause is acknowledged as complete only after active
work is quiesced and progress is committed. Stop ends execution; whether a stopped
task can be resumed is specified in the initial command contract. No HTTP listener
or long-running control server is introduced.

### Human Request Flow

1. A missing requirement, clarification, or action requiring confirmation produces
   a persisted request with a stable ID and relevant context/artifact references.
2. The orchestrator pauses the entire task. Active operations reach a safe boundary,
   and their known results are saved before the task becomes awaiting input.
3. `nemocua-cli` reads the request through agent commands and displays it to the user.
4. The user answers; the outer CLI invokes `respond`, followed by `resume` when ready.
5. The agent validates and consumes the response once, then continues or replans.

The initial implementation may exit its execution process after a durable pause or
human request. There is no need for a resident process waiting for a response.
Direct local use follows the same status/respond/resume command sequence.

The agent owns confirmation enforcement. A confirmation identifies the exact
proposed action and arguments and prevents execution until approved. A changed
plan/action invalidates its approval. A denial or clarification is task input,
not permission to execute a different action. Presentation remains in the outer
CLI, while the basic local interface prints the same request content.

## 6. Bounded Recovery

Phase 1 persists task progress and execution history; it does not snapshot or
restore the controlled desktop, browser, terminal, or external services.

| Situation | Required behavior |
| --- | --- |
| Graceful pause | Stop scheduling, reach safe boundaries, save known progress, and acknowledge the pause. |
| Restart after pause | Load progress, obtain fresh target observations, verify relevant sessions/preconditions, and continue eligible work. |
| Unexpected process death | Retain committed progress and classify unfinished execution as interrupted rather than successful. |
| Action may have completed before its result was saved | Reconcile through fresh observations or request human input before repeating it. |
| Target/session no longer supports continuation | Report the condition and replan when sufficient evidence is available, otherwise require clarification or restart. |

For example, a browser submission may succeed immediately before the agent crashes.
A saved message or screenshot cannot prove that the submission did not happen.
The agent must not automatically repeat an ambiguous consequential operation.
Confirmed completed work is retained; uncertain work is revalidated rather than
blindly replayed. Failed or missing target observations must not be treated as
proof that an action is safe to repeat.

This is a recovery contract with explicit limits, not a general exactly-once or
environment-rollback guarantee. Graceful pause and unexpected failure have separate tests.

## 7. Package and Deployment

Start with a small package layout. Split modules only as implementation complexity
requires it.

```text
nemocua-agent/
├── pyproject.toml
├── src/nemocua_agent/
│   ├── __init__.py
│   ├── __main__.py
│   ├── cli.py
│   ├── config.py
│   ├── models.py
│   ├── orchestrator.py       # lifecycle, scheduling, controls, outcomes
│   ├── planner.py
│   ├── executor.py          # concrete Pydantic AI execution
│   ├── profiles.py
│   ├── store.py             # concrete SQLite access
│   ├── lite.py              # model-free direct service requests
│   └── tools/               # tools and required service clients
├── tests/
├── docker/
└── docs/
```

Explicit configuration covers models, service URLs, authentication, CA paths,
execution limits, and storage. Imports, help, and stored-task queries require no
model call or enterprise credential lookup. Configuration inspection redacts secrets.

Build a non-editable wheel and install the same artifact locally and into the
agent image. `nemocua-cli` updates its command builders and launch/configuration
handling to use this executable. Changes to image entrypoints, storage, and log
retrieval are coordinated with that consumer. The agent host and controlled target
can be different machines; local agent execution does not imply a local target.

## 8. Validation and Completion

Select full workflows from existing NVLumina usage that represent its current task
complexity. Preserve their objectives and difficulty when validating the new agent.
Use these as regression checks, and include new, more demanding workflows to
evaluate capability beyond the legacy baseline. Define their expected outcomes
from user requirements; they do not require a successful legacy run as a reference.
Cover multi-step planning, dependent work, computer/browser/terminal operations,
parallel work where appropriate, replanning, interruptions, and user input across
the selected workflows. Each workflow needs observable end results and evidence
of completion. Basic click, navigation, or command checks validate individual
integrations; they are insufficient for Phase 1 acceptance.

Compare externally meaningful behavior: task outcomes, service actions and results,
step dependencies, human requests, failures, cleanup, and recovery. Exact model
wording, class structure, old JSON files, and identical
intermediate plans are not acceptance criteria. Review existing tests before
reusing them so legacy defects do not become required behavior.

Phase 1 is complete when:

- An installed CLI can plan and execute a task through real service integrations.
- Full workflows representative of NVLumina's current task complexity meet their
  acceptance criteria without reducing the original objectives to simpler tasks.
- New, more demanding workflows have explicit acceptance criteria and recorded
  outcomes; the legacy task catalog does not restrict supported tasks.
- All three profiles have deterministic and native-service scenario evidence.
- User-selected sequential and parallel execution produce correct required-step outcomes.
- SQLite retains inspectable progress and results across process restart.
- Clarification and confirmation work through both outer and direct local CLI flows.
- Pause, stop, fresh-process resume, failed replanning, and ambiguous actions have defined outcomes.
- Local and sandbox runs use the same package and supported configuration contract.

Memory, skills, self-evolution, advanced recovery, and additional abstraction layers
are evaluated only after these core flows work. They are not prerequisites for
Phase 1 and should not add implementation scaffolding now.
