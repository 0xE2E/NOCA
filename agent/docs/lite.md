# Lite mode

Lite mode sends direct requests to the target services without a model. An outside
caller, usually `nemocua task send|view|session` in `nemocua-cli`, decides each
action. Each command is one process that prints the standard JSON envelope; there
is no server. Lite needs the `[services]` configuration only, not a model.

| Command | Purpose |
|---|---|
| `lite-start [--session-id ID] [--force]` | Start a session. One session runs at a time; `--force` ends the running one as `interrupted`. |
| `lite-request --service S --method M --path P [--json BODY] [--param k=v]... [--timeout SECONDS]` | Send one request in the running session. |
| `lite-view` | Capture the desktop, save the PNG and return it with the `state_id` that `/actions` needs. |
| `lite-tools` | List the routes Lite requests can use. |
| `lite-status [--session-id ID] [--limit N]` | Show the running (or latest) session and its recent requests. |
| `lite-terminate [--status succeeded\|failed\|interrupted]` | End the running session. |

```sh
nemocua-agent lite-start --session-id demo
nemocua-agent lite-view
nemocua-agent lite-request --service terminal --method POST --path /command/execute \
  --json '{"command": "uname -a", "timeout": 30}' --timeout 60
nemocua-agent lite-terminate
```

## Requests

- **Routes:** `--path` must be one of the routes listed by `lite-tools` for that
  service and method. Path parameters such as `/operation/{operation_id}` accept
  1–128 letters, digits, `_ . : -`. Queries go in `--param`; paths with `?`, `#`,
  `%`, `\`, `//`, `.` or `..` segments are rejected as `invalid_path`.
- **Transport:** the configured service URL, CA file, auth header
  (`services.auth_header`) and bearer token are used, as for agent tasks. Redirects are not followed. `--timeout` (1–600 seconds)
  overrides `limits.request_timeout_seconds` for one request.
- **Responses:** `data` holds `status_code`, `headers` (without `set-cookie`) and
  `body`: parsed JSON, text, or `{"media_type", "base64"}` for binary content, up
  to 32 MiB. HTTP error statuses are returned as data, not command errors. A
  timed-out request that changes state may still have run on the target.

## Storage

Sessions and requests are kept in `state_dir/lite.sqlite3`, separate from
`tasks.sqlite3`, with `PRAGMA user_version=1`:

```sql
CREATE TABLE sessions (id TEXT PRIMARY KEY, status TEXT NOT NULL CHECK (status IN ('running','succeeded','failed','interrupted')), started_at TEXT NOT NULL, ended_at TEXT, replaced_by TEXT)
CREATE UNIQUE INDEX one_running_session ON sessions(status) WHERE status='running'
CREATE TABLE requests (seq INTEGER PRIMARY KEY AUTOINCREMENT, session_id TEXT NOT NULL REFERENCES sessions(id), started_at TEXT NOT NULL, duration_ms INTEGER, service TEXT NOT NULL, method TEXT NOT NULL, path TEXT NOT NULL, params TEXT NOT NULL DEFAULT '[]', body TEXT, status_code INTEGER, error TEXT, artifact TEXT)
CREATE INDEX session_requests ON requests(session_id, seq)
```

A request row is written before the call and completed after it, so an
interrupted call stays visible. Request bodies and query parameters are redacted
with the audit rules and truncated to 4000 characters; response bodies are not
stored. Screenshots from `lite-view` are saved as
`state_dir/lite/<session>/screenshots/<seq>.png`.

## Errors

Errors use the standard envelope. Exit codes: `2` for caller input
(`invalid_arguments`, `unknown_route`, `invalid_path`, `invalid_json`,
`invalid_param`, `missing_service_url`, `session_running`, `session_exists`,
`no_running_session`, `session_not_found`), `4` for local storage, and `5` for
target services (`service_timeout`, `service_transport_error`,
`response_too_large`, screenshot validation errors, and the Computer Interaction
service's own code when it rejects a `lite-view` screenshot, such as `state_expired`).
