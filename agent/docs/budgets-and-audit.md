# Prediction limits and audit traces

`max_steps` limits attempted plan steps. `max_model_requests` is an optional
task-wide ceiling on all managed model attempts, disabled by default (`None`).
Omit it from TOML for uncapped requests; set a positive integer to enforce it.
Usage is recorded regardless of whether a cap is enabled.
`max_substeps` is a **per-executor prediction limit**, defaulting to 400. Configure it in TOML or with
`NEMOCUA_AGENT_LIMITS__MAX_SUBSTEPS`; for example, set it to 30 for shorter runs.

One substep is one attempted executor model prediction. A prediction proposing
several tools counts once; final answers, clarification requests and validation
retries count too. A prediction whose provider attempts all fail still consumes one
substep; transient failures retried within that prediction (see below) are charged to
the global request allowance, not as additional substeps. Executing an already
approved tool after resume consumes no new prediction. Vision calls are recorded
separately, as are planning and assessment; they consume the global allowance
only when a global cap is configured.
These counters are not counts of clicks or tool executions. A benchmark harness
must distinguish prediction attempts from successful responses and actions.

Concurrent executors use their own caps rather than equal shares of the remaining
budget. Before each request, the store atomically records global usage and the
executor substep, enforcing only configured caps. With a global cap, one request
is retained for planning/completion. Without one, scheduling is not constrained
by remaining global requests.
An explicit cap prevents overspending but does not guarantee every branch can finish.
Exhaustion returns `substep_budget_exhausted` for that step; ordinary orchestration
failure handling still applies, and it never declares success from exhaustion.

The per-step count is cumulative across pause, approval and fresh-process resume.
The checkpoint retains the original cap: raising configuration cannot increase a
running task's allowance; lowering it applies the stricter cap. Failed persistence
cannot silently reset reserved counts. A crash between reservation and transmission
may conservatively count an unsent attempt. Older checkpoints without prediction
counts conservatively use their recorded executor request counts (which may include
vision). Unknown effects still follow the existing recovery process.

## Provider and tool recovery

Transient provider failures are retried inside the same logical request for the
planner, assessor, executor, vision and compaction calls. Retryable failures are
HTTP 408, 409, 425, 429, 500, 502, 503, 504 and 529, connection errors and timeouts.
Other provider errors, content filtering and rejected output are not retried.
`model_retries` (default 4, `0` disables) bounds the attempts after the first;
`model_retry_seconds` (default 120) bounds the time from the first attempt within
which a retry may still start. Backoff is exponential with jitter, honours a numeric
`Retry-After` inside that window and is interrupted by task cancellation. Each
retry reserves a request like the first attempt, so a configured global cap still
applies, and is recorded as a `model_retry` audit event. The SDK's own provider
retries remain disabled so that no attempt goes unaccounted. Benchmark prediction
gating runs once per logical request, so a retry does not consume a harness
prediction.

Tool failures are classified by effect. Screenshots, accessibility reads, zooms,
image analysis, archive recall, waits and read-only terminal, browser and
workspace commands cannot change the target; if one fails, the model receives a
correction to observe again instead of the step failing, and nothing is marked
uncertain. Unknown tools and commands count as possibly mutating. A possibly
mutating call whose outcome is unknown, or a service that reports a possible side
effect, still ends the step with `uncertain_call_id` and requires reconciliation.
Rejections before dispatch never leave a call marked uncertain. `tool_retries`
(default 3) bounds consecutive corrections per tool. When they are exhausted the
step fails with the last read-failure code (for example `service_transport_error`,
so unavailable services are still reported) or `tool_retries_exhausted`. Interrupted
read-only calls are answered in the saved history so the step can resume.

## Inspecting model and tool exchanges

Use the existing event command; no external tracing service is required:

```sh
nemocua-agent --state-dir ./agent-state events --task-id example --after 0 --limit 1000
```

Events with `kind = "audit"` contain UTC timestamps, phase (`planner`, `executor`,
`vision`, or `assessment`), step ID when applicable, a request ID, and turn number.
Executor turns are cumulative substep IDs. Planner/vision turn numbers are local
to their invocation; request IDs distinguish invocations. Tools resumed from a
checkpoint may have no current request ID; their call ID and substep associate
them with the original prediction.

The trace records new request messages and instructions, model responses and usage,
tool starts/results, validation/provider/tool error types, and executor outcomes.
Screenshot tool results reference the existing image artifacts; binary request
content and encrypted reasoning signatures are omitted. Responses and tool events
are persisted as they arrive, independently of the eventual result checkpoint.
The original SDK history remains unchanged for continuation. Use the last event's
`seq` as `--after` to fetch subsequent pages; the trace is not token streaming.

Configured credentials, sensitive structured fields, bearer credentials, and URL
credentials/query parameters are filtered from audit events. Error bodies are not
logged. Free-form task/chat content and screenshots can still contain private data:
treat the state directory as sensitive, just like its existing recovery histories.
Audit records are diagnostic; they neither authorize replay nor prove task success.
If an audit write fails, the run surfaces the failure instead of silently continuing
without the trace. Persistent storage failure can still prevent complete logging.

## Benchmark prediction boundary

An embedding harness can supply `Orchestrator(..., before_prediction=callback)`.
The async callback receives the step ID and runs immediately before each main
executor request is reserved. Awaiting it lets a harness release one prediction
at a time without charging the next turn while paused. Cancellation is checked
again after it returns. Planner, assessment and auxiliary vision requests are
not gated; their normal task-wide accounting remains unchanged. Direct
`execute_step` callers can supply the same callback without a step-ID argument.
The default is `None`, preserving ordinary CLI and service behavior.

On resume, an existing global cap cannot be removed or raised by changing config.
An uncapped checkpoint may adopt an explicit cap; a lower cap takes effect against
all previously consumed requests. Benchmark episode limits remain harness-owned.
