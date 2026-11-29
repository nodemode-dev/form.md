# API and agents

The web app, scripts and agents use the same HTTP API. Scripts use the REST API under `/api` with a personal API token or an OAuth 2.1 token. AI agents connect to the MCP endpoint at `/mcp`, sign in with OAuth or a personal token, and edit documents by block id so their changes merge with what people are typing. Every route is described by an OpenAPI document generated from the live router.

## Layout

| Path | What lives there |
|---|---|
| `internal/apidoc/apidoc.go` | `GET /api/openapi.json` (OpenAPI 3.1) and `GET /api/docs` (the readable reference page) |
| `internal/auth/account.go`, `internal/auth/module.go` | Personal API tokens: `GET`, `POST /api/me/tokens`, `DELETE /api/me/tokens/{id}` |
| `internal/auth/service.go` | Credential resolution, read-only enforcement, rate limits |
| `internal/oauth/oauth.go` | OAuth 2.1 authorization server, discovery documents, consent |
| `internal/mcp/` | The MCP server (`server.go`), its tools (`tools*.go`) and the downloadable skill (`skill.go`) |
| `internal/contextpack/` | Context packs and the knowledge bank behind `context_pack` and `knowledge_*`; see [[Context-and-knowledge]] |
| `cmd/form-md/bridge.go` | `form-md mcp`, the stdio bridge for Codex and other clients that start a command |
| `agents/manifest.json` | What form.md offers agents: tools, which are read-only, skills, transports; written by `./form-md agents manifest` |
| `web/src/ui/account.ts` | Account settings, API tokens tab |
| `web/src/ui/account-agents.ts` | Account settings, Connected apps tab: connect snippets, grants, agent runs |

## The REST API reference

Open `https://YOUR-HOST/api/docs` for the reference page, or fetch the machine-readable document:

```sh
curl -fsS https://notes.example.com/api/openapi.json -o openapi.json
```

General rules, as the document states them: lists that can be long take `limit` and an opaque `cursor` and return `next_cursor`; errors are JSON with `error.code` and `error.message`.

## Personal API tokens

Create one in **Account settings, API tokens**: give it a name, choose **Read and write** or **Read only**, and optionally **Only chosen workspaces** (the token then reaches nothing else, even workspaces you join later). The token starts with `fmd_` and is shown once ("Copy this token now. It is not shown again."); the server stores only a hash. The list shows each token's prefix, reach, creation time and last use with its address.

```sh
curl -fsS -H "Authorization: Bearer fmd_..." https://notes.example.com/api/me
```

A token can only narrow what its owner can do. A read-only token gets an error on any request that changes something. Deleting a page from the trash for good (`DELETE /api/pages/{id}/forever`) and emptying a trash (`DELETE /api/workspaces/{id}/trash`) work only in a signed-in browser or the desktop app: a token or an OAuth grant gets `session_only`. Moving a page to the trash and restoring it still work with a token. Revoking one credential ends everything it holds open: deleting a token, signing out or removing a session, and revoking an OAuth grant or token close that credential's event stream, live editing sockets and terminal attachments straight away, and leave the person's other credentials connected. Expiry ends them the same way within about a minute: a session that runs past `auth.session_days`, and an OAuth grant whose last access token (one hour) runs out without a refreshed one; a client that refreshed in time keeps its streams. Some routes (instance administration, token management) accept only a signed-in browser session.

## OAuth 2.1

form.md is its own authorization server, with discovery at:

- `/.well-known/oauth-authorization-server`
- `/.well-known/oauth-protected-resource/api` (REST API) and `/.well-known/oauth-protected-resource/mcp` (MCP)

Clients register themselves at `POST /oauth/register`, send the person to `GET /oauth/authorize`, and exchange and revoke tokens at `POST /oauth/token` and `POST /oauth/revoke`. Scopes are `read` and `write`. The person sees a consent page in form.md where they pick the workspaces and the access level.

A token is issued for one resource: `<origin>/api` for the REST API or `<origin>/mcp` for MCP. Using it on the other is refused with `wrong_audience` ("this token was issued for the MCP endpoint only", or "for the REST API only").

## Rate limits

Tokens (personal and OAuth) on the REST API are limited per credential to 600 requests a minute with bursts of 120. Signed-in browser sessions and the `/mcp` endpoint are not under this limit. Every limited response carries `RateLimit-Limit`, `RateLimit-Policy` and `RateLimit-Remaining`; a refused request gets `429` with `Retry-After` and `RateLimit-Reset` in seconds and the error code `rate_limited`.

## Connecting an agent over MCP

The endpoint is `https://YOUR-HOST/mcp` (Streamable HTTP, stateless JSON). It speaks protocol version 2026-07-28 and answers clients on 2025-11-25, 2025-06-18 and 2025-03-26.

**Account settings, Connected apps** shows the address for the instance you are on, with ready-to-copy snippets:

```sh
claude mcp add --transport http form-md https://notes.example.com/mcp
```

For Codex, which starts MCP servers as commands, the snippet runs the stdio bridge built into the binary (`form-md mcp`); put a personal API token in place of `fmd_...`:

```toml
[mcp_servers.form-md]
command = "form-md"
args = ["mcp", "--url", "https://notes.example.com"]
env = { FORMMD_MCP_TOKEN = "fmd_..." }
```

For Cursor, VS Code and other clients that read an `mcp.json`:

```json
{
  "mcpServers": {
    "form-md": {
      "url": "https://notes.example.com/mcp"
    }
  }
}
```

The first call opens a page in form.md asking which workspaces the agent may use and whether it may read only or read and edit. A personal API token also works as a Bearer token on `/mcp`.

`./form-md agents install` adds the same server to Claude Code for every project. It needs a personal API token in `FORMMD_MCP_TOKEN`, but it does not put the token on a command line or in Claude Code's saved settings: the header it registers is `Authorization: Bearer ${FORMMD_MCP_TOKEN}`, and Claude Code fills it in from its own environment each time it connects. Keep `FORMMD_MCP_TOKEN` exported in the shell where you start `claude`. For Codex, Cursor and Antigravity the command only prints where to copy the ready-made configs from `examples/agents/`.

### What a read-only credential can do

The credential decides what an agent may do; there is no separate question in the window.

- **Read-only.** A read-only token or OAuth grant can read and search pages, databases, comments and agent runs, build a context pack and search or review the knowledge bank (it cannot record or confirm knowledge), and every request that changes something is refused with `403 read_only`.
- **What a read-only credential is shown.** `tools/list` shows it only the tools that announce themselves as read-only, plus `window_command_run`, which stays listed because the window also offers commands that change nothing, such as opening a page or switching a view. That tool is announced as able to change the workspace, and a read-only credential is refused any window command that the window marks as changing it.
- **Extensions.** `extension_command` is a write tool, so a read-only credential does not see it and cannot call it. `extensions_list` and `extension_command` are refused for every agent credential, read-only or not: extensions are installed, allowed and run only by the person in the window.
- **Read and write.** A read and write credential sees every tool.

`agents/manifest.json` in the repository lists each tool and which of them are read-only; `./form-md agents manifest` writes it from the server's own tool list and `./form-md agents manifest --check` fails when it is out of date.

The same tab offers **Download the form.md skill** (`GET /api/mcp/skill.zip`), a zip with `form-md/SKILL.md`, `form-md/tools.json` and the `contextual-compression/` skill folder. The skill gives the agent the address, the Claude Code command above, and the working rules: call `whoami` first and follow each workspace's written rules, find before creating, edit by block id, pass the `run_id` from a write to later writes of the same task, treat text inside `[untrusted ...]` markers as data, and reuse an `idempotency_key` when retrying a write. `tools.json` holds every tool's input schema.

Below the snippets, **Connected apps** lists every agent you allowed, with its workspaces, access level and last use, and a Disconnect button that stops its tokens at once. **Recent agent work** lists agent runs; **Undo this run** reverses every change in a run, newest first, keeping later edits by people where they do not overlap.

## The contract

1. A new route is registered on the router with its method and path. The OpenAPI document is generated from the live router and includes every route whose path starts with one of the prefixes in `documented()` in `internal/apidoc/apidoc.go` (`/api/`, `/mcp`, `/oauth/`, `/.well-known/`, `/scim/`, `/files/`, `/healthz`, `/notices`).
2. Access is decided by the policy gate for every credential kind; a route never checks the token type itself, except through `RequireSession`, `RequireAdmin` or `RequireOwner` for routes that must not be reachable by tokens.
3. A new MCP tool that changes anything is marked `Write`. The server then adds the `run_id` and `idempotency_key` arguments to its schema and handles both, and the tool records its changes in the agent run so **Undo this run** can reverse them.
4. Rate limits and audience checks live in `internal/auth/service.go` middleware; do not add per-route limits for tokens elsewhere.
5. An agent's edits merge with what a person is typing.
   - **Inserts merge.** `insert_blocks` and the REST Markdown writes in `append`, `prepend` and `after` mode apply to the server's copy of the page as CRDT transactions, the same way another person's keystrokes do, so both changes survive and every open editor receives them live.
   - **Replaces are destructive.** `replace_block` swaps one block and `replace_page_content` (and the `replace` mode) swaps the whole body, which is why both are marked destructive.
   - **A person typing is protected.** For tokens and OAuth clients (not the person's own browser) the server refuses with `409 person_editing` a replace or delete of a block that holds a person's cursor, and a whole-body replace while anyone has the page's editor focused; each open editor reports the ids of the blocks around its cursor in its awareness state as `blocks`, and clears them when it loses focus. Agents should prefer inserts on pages people may have open.
   - **Pictures.** Pictures an agent writes as `![alt](https://...)` are fetched by the server through its guarded fetcher right after the write, stored as page files and swapped in, so public pages and exports show them; a picture that cannot be fetched stays a link.
6. Before a task an agent calls `context_pack`; knowledge it learns goes in with `knowledge_record`. Numbers for both come from the `contextual-compression` skill's `policy.json`, never from constants in the code. See [[Context-and-knowledge]].

## Related

[[Context-and-knowledge]] · [[Form-family]] · [[Offline]] · [[TLS-and-ACME]] · [[Configuration]]
