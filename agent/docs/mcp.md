# MCP server discovery

MCP tools use the pinned Pydantic AI 2.38.0 `MCPToolset` and `ToolSearch`
mechanisms. The planner and executor receive only the configured server names
and short capability summaries. Executors also expose `search_tools`; MCP tools
remain deferred until a search reveals them.

The agent fetches the servers' current tool lists locally and builds a BM25
index over tool names, server summaries, full descriptions and parameter schemas.
It keeps private snapshots under `<state_dir>/mcp/catalog/<server>.json`, including
the server's initialization instructions. Those instructions and full tool
descriptions are not injected into the model context. Network connections and
stdio processes still initialize when execution starts; this feature defers
model context, not the MCP connection.

A server that cannot initialize or list tools is excluded from that execution
step. Missing `headers_env`/`env_vars` values are handled the same way. Other
servers and ordinary execution tools remain available. The executor records a
`mcp_connection_failed` warning with the server, safe error code and message;
missing-variable warnings name the configured variable, never its value. The
model receives the diagnosis so it can explain the blocker or request help when
that server is required. Discovery is not task evidence. A new step tries the
server again; `mcp-check` remains a strict check of the selected server. Failures
during an actual tool call still follow the executor's failure and recovery rules.

`LocalToolSearch` subclasses Pydantic AI's public `ToolSearch` capability and
returns no native search tools, forcing its local function-tool fallback even
for models with provider-native discovery. This matters because native tool
search can upload the deferred catalog to the provider. The custom search
function returns only tool names; the SDK owns visibility, argument validation,
dispatch and discovery state in message history.

By default a search reveals one matching tool with its original parameter
schema and at most 600 characters of usage description. `mcp.max_results` can
increase that bound to ten. Already discovered tools stay available for the
rest of the step and its continuations, as required by the SDK's additive
discovery mechanism. History compaction preserves typed availability parts so
approval and resume do not lose previously revealed tools.

The default usage description is the first paragraph, truncated to the configured
limit. For a tool whose necessary constraints occur later in the description,
set `tool_usage.<tool_name>` to an explicit concise instruction. Search does not
call a second model or retrieve the server's prompts/resources. BM25 is lexical:
the agent should retry with concrete keywords or a server name when a query has
no matches; it does not invent a fallback tool.

## Configuration

Use the outer CLI's `mcp add`, `mcp list` and `mcp remove` commands to manage
`~/.nemocua/mcp/servers.yaml`. For direct agent runs, select that registry:

```sh
nemocua-agent --config agent.toml --mcp-registry ~/.nemocua/mcp/servers.yaml \
  run --task-id docs-task --mode sequential --query 'Find the deployment guide'
```

Alternatively add a registry path in the agent TOML file:

```toml
[mcp]
registry_file = "servers.yaml"
max_results = 1
description_limit = 600
timeout_seconds = 30
```

Relative registry paths resolve against the TOML file. A configured registry must
be an existing file; missing paths, directories and invalid registries fail
configuration validation without connecting to servers. Use `servers: {}` for an
empty registry. No registry is selected by default for direct agent use.

The shared YAML format supports HTTP/SSE URLs and stdio commands:

```yaml
servers:
  docs:
    summary: Search documentation and read documents by identifier.
    url: https://docs.example.com/mcp
    headers_env:
      Authorization: DOCS_AUTH_HEADER
    tool_usage:
      get_document: Read a document by its identifier returned by search_documents.
  filesystem:
    summary: Read and search files under the configured workspace.
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "/workspace"]
    cwd: /workspace
    env_vars:
      API_TOKEN: FILESYSTEM_API_TOKEN
```

Servers may also be declared directly as `[mcp.servers.<name>]` in TOML; an inline
definition replaces a registry entry with the same name. Server names use 1–40
lowercase letters, digits, underscores or hyphens, beginning with a letter.
Tool identities become `mcp_<server>_<tool>` to avoid collisions across servers.
URLs ending in `/sse` select SSE; other HTTP URLs select Streamable HTTP.

`headers_env` and `env_vars` refer to variables in the **agent process**. Values
are resolved only when executing, never printed by configuration inspection or
stored in the catalog. Set the named variables on the agent host/sandbox before
using the server. A stdio executable, its arguments and working directory must
exist on that host. Explicit `authorization` values in existing registries remain
supported and are redacted in configuration output. The client reads only the
selected NeMoCUA registry and environment references; it does not import another
client's configuration or browser session. OAuth login runs explicitly on the
host through `nemocua mcp login`. The CLI's managed host relay resolves these
references in its host process and exposes credential-free routes to sandboxes.

OAuth registrations contain only public `oauth.client_id`, `oauth.scopes`,
`oauth.callback_host` and `oauth.callback_port` settings. The callback host accepts
`localhost`, `127.0.0.1` (default) or `::1`; the listener binds only to loopback.
For `localhost`, IPv4 and IPv6 listeners share the advertised callback port;
systems with only one available address family use that family.
`mcp-login --server <name>` opens a host browser
using a loopback callback and the MCP SDK's PKCE flow. The SDK discovers OAuth
endpoints and dynamically registers the client when no pre-registered client ID
is configured. The CLI host may run macOS, Linux or Windows; the OAuth flow does
not depend on the target VM's OS. The authorization page opens directly in the
default browser,
where OAuth or SSO sign-in can use the browser's session; it is never fetched in
the background first. `mcp-logout --server <name>`
deletes local cached credentials. Tokens and dynamic client credentials are
encrypted in a private `auth` directory beside the selected registry. The registry's
parent chain must not contain symbolic links or Windows junctions/reparse points.
Use the physical registry path when an alias points to its directory. On POSIX
hosts the local encryption key has owner-only permissions; on Windows that key
is protected with current-user DPAPI. Credentials never enter the catalog or
registry. URL/client/scope
changes select a separate credential binding. Check/execution clients can refresh
saved tokens but never open a browser. A sandbox receives public configuration
through sync and needs its own authenticated transport; host credentials remain
on the CLI host. Browser launching and OS key protection live in `mcp_host.py`;
the MCP protocol, search, PKCE and callback logic use the same implementation
across host platforms. Without a desktop browser, login prints the authorization
URL for manual opening; the callback must still reach the CLI host's loopback
listener.

```text
CLI host (macOS / Linux / Windows)
  nemocua mcp login
    -> mcp_oauth.py: discovery + PKCE + loopback callback + token exchange
         -> mcp_host.py: host default browser -> OAuth / SSO provider
         -> encrypted credential store on this host
              POSIX: owner-only local key
              Windows: current-user DPAPI-protected local key

Host registry -> sandbox sync (public routes) -> agent local catalog
                                                   | search_tools
                                                   v
                                             approved MCP call
                                                   |
                                       sandbox private Unix socket
                                                   |
                                    managed SSH protocol channel
                                                   |
                                          nemocua mcp relay (host)
                                                   |
                         host environment / OAuth store -> SDK transport
                                                   |
                                             registered MCP server
```

`nemocua-agent --mcp-registry servers.yaml mcp-check --server docs` checks just
one server without model configuration or task creation. It initializes the
connection and lists tools, then returns the server name, transport and tool
count. No MCP tool executes and the full catalog is not printed. The outer CLI
exposes this as `nemocua mcp check docs`, with `--agent-command` for a local
installation or `--sandbox` to check the synced native agent.

MCP connection failures have stable error codes, including `mcp_auth_required`,
`mcp_access_denied`, `mcp_endpoint_not_found`, `mcp_http_error`, `mcp_tls_error`,
`mcp_unreachable` and `mcp_connection_timeout`. HTTP statuses are captured before
the SDK can replace them with a generic protocol error. The executor records
`mcp_connection_failed` with the server name, error code and HTTP status, without
upstream response bodies or credential-bearing exception text. Tool calls that
may have executed still follow the existing uncertainty and reconciliation policy.

Every MCP call follows the existing explicit approval policy; discovery itself
is read-only and needs no approval. MCP server read-only hints do not bypass the
policy. Results become persisted observations with original tool/call identities;
binary results are saved as task artifacts with their media types in the
observation's `artifact_media_types` mapping. Image inspection and assessment use
these types and retain the original bytes, including JPEG and animated GIF data.
Older observations without the mapping resolve media types from file extensions.
A failed or interrupted MCP operation does not become successful evidence, and
potentially mutating calls remain subject to reconciliation rather than automatic replay.

## Host credentials and linked sandboxes

The CLI synchronizes host-authenticated registrations as credential-free `relay`
routes containing a socket path and server name. An in-process MCP SDK transport
signs each request; it never exports its private key to a connector subprocess.
A foreground `nemocua mcp relay
<sandbox>` command initiates the sandbox's managed SSH connection and hosts raw
MCP SDK transports. The host uses its own header/environment references and
encrypted OAuth store, including SDK token refresh. The Linux sandbox helper
exposes an owner-only Unix socket, without a TCP listener or exported tokens.
The CLI host can run macOS, Linux or Windows with OpenSSH installed.

Each authenticated channel has a separate upstream MCP session. Tool discovery,
schemas, content, errors and tool-list notifications retain their values. Other
protocol methods and server-initiated requests are denied until explicitly supported.
SDK discovery and deferred tool approval run in the sandbox agent. The host separately
stores the canonical proposal and authorizes the exact tool, schema and arguments only
after the host CLI records the user's decision. Failed sessions produce safe structured
errors and stay isolated from healthy servers. A missing relay reports
`mcp_relay_unavailable`; a missing host variable retains its name and the
`mcp_environment_missing` event code. Unknown or removed registrations are denied.
Restart the relay after adding registrations. Stopping it closes sessions and
removes the socket; a lock prevents replacement of a live listener. Signed host responses
also prevent a replacement socket from impersonating the broker.

The protected launcher requires an immutable Linux runtime, Python isolated mode, no
process capabilities, disabled core dumps and `PR_SET_DUMPABLE=0`. The CLI verifies the
image through the trusted Docker compute API before requesting bootstrap; checking from
inside a writable login shell would be insufficient. Bootstrap sends only the runtime's
public key, socket peer PID, UID, scope and generation directly to the trusted host CLI.
The private key lives only in protected runtime memory. Kernel peer credentials and
signed envelopes distinguish authorized requests from other processes with the sandbox UID.

OpenShell 0.1.4 must inspect process memory to check socket addresses. A process with
`PR_SET_DUMPABLE=0` cannot call `bind()` or `connect()` through that broker. Runtime
verification therefore checks immutable paths separately from process protection. The
relay listener forwards signed frames and holds no private key. It remains inspectable.

The protected launcher forks a socket supervisor, which forks the task before any
signing key exists. The supervisor closes all inherited descriptors except its private
IPC socket, then enables memory inspection in its own process. The launcher and task
keep dumpability disabled. The supervisor is the task's parent because OpenShell also
checks executable ancestry for external connections; a protected ancestor blocks that
check. The trusted bootstrap launcher exits before the host binds the identity.
Python DNS lookups and socket `connect`, `connect_ex`, and `bind` calls pass address data
and socket descriptors to the helper through an inherited Unix socket pair. The helper
uses the same OpenShell policy boundary. TLS, request signatures, and reply verification
run in the protected task. The helper has no signing API and receives no signing key.

The identity's `pid` is the helper PID reported by kernel peer credentials. Its
`runtime_pid` identifies the protected signing process; the launch result's top-level
`pid` also identifies that process for task control. Existing host peer checks still
apply. The helper cannot restart within a bound identity. If it fails, I/O fails closed.
The supervisor waits for and reaps the runtime, then exits with its status. A separate
wait thread also stops the supervisor if the runtime dies during a blocked DNS lookup.
The runtime receives `SIGKILL` if its supervisor dies, including a failed bootstrap.

Treat the helper as an untrusted network transport. It can disrupt traffic, but it
cannot create valid relay requests or host replies. Python stream transports use this
boundary; native libraries that issue their own address-bearing syscalls need a separate
integration. Direct protected-process socket probes still fail under OpenShell 0.1.4.

Relay tests use the production listener entry point. Set
`NEMOCUA_TEST_IMMUTABLE_RUNTIME=1` in an immutable qualification image to retain all path
checks. Development tests waive path ownership checks only. The runtime I/O tests check
protected Unix/TCP connections, DNS, helper cleanup, and same-UID attempts to access
process memory and sensitive descriptors. The protected launch test covers bootstrap,
host peer binding, readiness, and MCP tool discovery without a model request.
The protection fixtures clear Linux capabilities in test subprocesses, so root CI
jobs use the same capability limits as the shipped agent. Memory-access probes also
clear the test thread's effective capabilities for the duration of the check, then
restore them. The production hardening checks remain enabled.

Qualification on 2026-10-22 used an immutable test image with the agent's production
dependencies, OpenShell 0.1.4, and managed SSH on macOS ARM64 with Colima. All 28
runtime, authorization, and relay tests passed through the syscall broker. Protected
HTTPS returned 200 with both `httpx` and `httpx2`, using OpenShell's CA bundle; an
unlisted endpoint stayed blocked. Dumpability remained zero. No live model request
was made. The broader Linux suite ran 641 tests with 43 skipped and no failures;
the final process-failure test was then included in the 28 targeted checks.

`mcp_authorization_store.py` keeps an encrypted, host-owned SQLite ledger with atomic call
claims. Approval binds the sandbox instance, task, registration, schema and arguments;
denials and outcomes are persisted for `nemocua mcp audit`. Completed retries return the
saved response. Ambiguous dispatches become `unknown` and are never automatically retried.
Revocation, relay leases, nonce replay protection and signed response sequences close
stale channels. Sandbox-local approval records are execution history, not host authority.
The host runs on macOS, Linux or Windows; its store uses POSIX permissions or a Windows
current-user DACL and DPAPI. The protected agent/helper currently run in Linux managed
Docker sandboxes. Privileged host/kernel compromise and sandbox availability disruption
are outside this authorization boundary.

`execution_host` is a public CLI routing setting (`auto`, `host` or `agent`).
The CLI keeps OAuth, credential references and loopback URLs on the host by
default; explicitly selected agent execution uses independently provisioned
sandbox credentials. The agent itself executes the selected registry transport.
See the CLI repository's `docs/mcp-support.md` for the registration and relay
commands.

## Validation

```sh
python -m pip install -e '.[test]'
python -m unittest discover -s tests -p test_mcp.py -v
python -m unittest discover -s tests -p test_mcp_host.py -v
python -m unittest discover -s tests -p test_mcp_oauth.py -v
python -m unittest discover -s tests -p test_mcp_relay.py -v
python -m unittest discover -s tests -p test_mcp_runtime_io.py -v
python -m unittest discover -s tests -p test_mcp_authorization.py -v
python -m unittest discover -s tests -p test_compaction.py -v
```

The tests run local stdio and HTTP MCP servers, inspect actual OpenAI-compatible
request bodies, verify hidden descriptions and schemas, and exercise discovery,
approval, history reload, dispatch, compaction and persisted evidence. They do
not require a model account, target desktop or enterprise credentials.
The fixtures use the MCP SDK, so they also run against the installed production
package without FastMCP's optional server dependencies.
Host adapter tests cover macOS, Linux and Windows browser dispatch, Windows key
protection, and credential-store failures. The native DPAPI roundtrip runs only
on Windows; other platforms exercise its API contract with test doubles.

For a live CLI demonstration, [examples/mcp_server.py](../examples/mcp_server.py)
provides arithmetic and weather tools with deliberately long descriptions. Run
it with `--receipt <path>` to record each arithmetic call's arguments, result and
unique receipt. Comparing that receipt with a persisted MCP observation verifies
that the server executed the call. Its deterministic weather response is demo
data. Install the script on the agent host before registering its stdio command;
registry synchronization does not upload it.

[examples/inventory_mcp_server.py](../examples/inventory_mcp_server.py) provides a POSIX
inventory fixture with stock lookup, a locked durable reservation and server receipts.
Its synthetic `INVENTORY_DEMO_KEY` can be supplied through a host environment reference
to test that credentials stay outside the sandbox. Compare its receipt and stock file
with the host audit and the linked target's reservation read-back.

Framework references: [deferred loading and custom search](https://pydantic.dev/docs/ai/tools-toolsets/tools-advanced/)
and [MCP clients](https://ai.pydantic.dev/mcp/client/).
