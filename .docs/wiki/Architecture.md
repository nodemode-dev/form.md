# Architecture

form.md is one Go program, `form-md`, that serves the web client, the REST API, the MCP endpoint and the realtime sync socket from one port, with one SQLite database and an uploads folder in one data directory. The window is vanilla TypeScript with ProseMirror and Yjs. Everything else is a shell around that program: the Tauri desktop app, the Android WebView, a browser, or an agent. [[Development]] has the full folder table; this page shows how the parts fit.

```
  browser / src-tauri window / Android WebView          agents: HTTP /mcp, REST /api, or form-md mcp (stdio)
             |   HTTP + the sync WebSocket                              |
             v   127.0.0.1:8750 (or FORMMD_ADDR)                        v
  +-------------------------------------------------------------------------------+
  | internal/server  wires every module          internal/httpx  router, middleware |
  | auth, policy, oauth     workspace, page, order     doc  (CRDT rooms, sync)      |
  | collection (databases)  search, comment, inbox, site, analytics, webhook, audit |
  | mcp, agent, agentrun, ai, aifill, answer, contextpack, family, formslot         |
  | claudecode, agentlookup (terminal panel)   transfer, files, templates           |
  | store (SQLite + migrations) over cryptvfs (at-rest encryption)   secrets        |
  | ops (backup, restore, doctor), tunnel, mail, cloudsync, scim                    |
  +-------------------------------------------------------------------------------+
             |
       data directory: form-md.db, uploads, key files
```

## The parts

| Part | Where | Role |
| --- | --- | --- |
| Command | `cmd/form-md/` | `serve` (default), `version`, `help`, `where`, `mcp`, `cli`, `sync`, and the operator tools `keygen`, `encrypt`, `backup`, `restore`, `doctor`, `admin` |
| Launcher | `form-md`, `form-md.bat` | The dev loop, plus `claude`, `mcp` and `agents` helpers |
| Server | `internal/server/`, `internal/app/` | Wiring, lifecycle, TLS and ACME, the health route |
| Documents | `internal/doc/` | Page bodies as CRDT rooms on the server, merged with every client and agent |
| Databases | `internal/collection/` | Schema, values, the query engine, views, forms, CSV, formulas ([[Data-views]]) |
| Storage | `internal/store/`, `internal/crypt/`, `internal/cryptvfs/`, `internal/secrets/` | SQLite, migrations, encryption at rest ([[Encryption]]) |
| Agents and AI | `internal/mcp/`, `internal/agent/`, `internal/agentrun/`, `internal/ai/`, `internal/contextpack/`, `internal/claudecode/`, `internal/agentlookup/`, `internal/formslot/` | [[Agents-and-MCP]] |
| Operations | `internal/ops/`, `internal/tunnel/`, `internal/mail/`, `internal/cloudsync/` | [[Operations]], [[Tunnel]], [[Mail]], [[Cloud-sync]] |
| Window | `web/src/engine/` (headless core), `web/src/extensions/` (features), `web/src/ui/` (DOM), `web/src/dock/` (the family dock) | One command registry and keymap for menus, keys and the palette |
| Desktop shell | `src-tauri/` | Starts the server as a sidecar, the window, `menu.rs` (the macOS menu bar), `titlebar.rs` (own titlebar on Windows and Linux), `ui_scale.rs`, `win_job.rs`, `system_wayland.rs`, `desktop_entry.rs` |
| Android shell | `android/`, `setup/build_android` | The server as `libformmd_server.so` behind a WebView ([[Android]]) |
| Skills | `.claude/skills/`, `agents/manifest.json` | formmd-app and contextual-compression |
| Packaging | `install.sh`, `deploy/`, `Dockerfile`, `build_app`, `build_app.bat`, `Makefile` | [[Install]], [[Releasing]] |

## How an edit flows

1. A person types in a page; the client's Yjs document sends an update over the sync WebSocket (the /sync route).
2. `internal/doc` applies it to the page's room on the server, stores it, and broadcasts it to every other client in the room.
3. An agent's MCP write (by block id) goes through `internal/mcp` into the same room, so it merges with the person's typing rather than overwriting it.
4. Search, the inbox, webhooks and analytics hear about the change through the server's events; the window patches what is on screen.

## How a command flows

Every action in the window is a command in `web/src/engine/commands.ts` with an id, a label and a group. The menus (`web/src/ui/titlebar.ts` on Windows and Linux, `src-tauri/src/menu.rs` on macOS, which calls `window.__formmdRun`), the keymap (`web/src/engine/keymap.ts`), the command palette and agents (through `window_command_run`) all run commands by id.

## Related

[[Development]] · [[Agents-and-MCP]] · [[Android]] · [[Getting-Started]]
