# Agents and MCP

The one-page map of how agents reach form.md: the MCP server and its tools, the transports, the skills, the terminal panel (the family dock), providers, and how to connect each agent program the repository supports. The details live on [[API-and-agents]] (tokens, OAuth, rate limits, read-only rules), [[Terminal-and-Claude-Code]] (the panel), [[Context-and-knowledge]] (context packs and the knowledge bank) and [[Form-family]] (routing to sibling apps).

## Layout

| Path | What lives there |
| --- | --- |
| `internal/mcp/` | The MCP server: `server.go`, the tools in `tools*.go`, the downloadable skill in `skill.go` |
| `cmd/form-md/bridge.go` | `form-md mcp`, the stdio bridge for clients that start a command |
| `agents/manifest.json` | The generated manifest: 52 tools (twelve of them for [[Translation]], two for [[Meetings]]), 26 read-only, transports http and stdio, the skills |
| `.claude/skills/formmd-app/`, `.claude/skills/contextual-compression/` | The skill packs (formmd-app with android, menus and providers sub-skills; contextual-compression with seven). form.md keeps no `.agents` mirror; the server also offers the skill as a download |
| `examples/agents/` | Config files for Claude Code, Codex, Cursor and Antigravity |
| `internal/agentlookup/`, `internal/claudecode/`, `internal/agentrun/` | Finding the seven agent programs, Claude Code and OpenCode tabs, the terminal engine |
| `web/src/dock/`, `web/src/dock-adapter.ts`, `web/src/dock-tabs.ts` | The family dock module and form.md's adapter and own tabs (Providers, Android's Ollama and Termux tabs) |
| `internal/ai/` | Providers (`providers.go`, `responses.go`) and the AI features in the editor |
| `internal/formslot/` | FormSlot, the family's codebase memory, reached over MCP on stdio (shipped in the Android app) |
| `form-md` | The launcher: `./form-md claude`, `./form-md mcp`, `./form-md agents install`, `./form-md agents manifest [--check]` |

## Transports

| Transport | Where | Who uses it |
| --- | --- | --- |
| HTTP | `/mcp` on the server, with an OAuth token or a personal API token | Any client that speaks MCP over HTTP; the terminal panel's tabs |
| stdio | `./form-md run mcp` in a checkout, or `form-md run mcp` (the binary; the installed app's is `form-md-server run mcp`). `mcp` and `--mcp` mean the same | Codex, Claude Desktop and other clients that start a command |

`form-md run mcp` answers the first message and lists its tools without a running form.md. A tool that reads or changes your pages needs form.md open and a personal API token: `form-md run mcp --save-token` puts the token you paste in this computer's password store, `--forget-token` takes it out, and `FORMMD_MCP_TOKEN` or `--token` go before it. `form-md run mcp --check` prints the app, its version and the number of tools, then stops.

## Connecting the agent programs

| Program | How | Tried |
| --- | --- | --- |
| Claude Code | `./form-md agents install` registers form.md for every project, with the header `Authorization: Bearer ${FORMMD_MCP_TOKEN}`; or `./form-md claude` starts it with form.md's tools; or `examples/agents/claude-code.mcp.json` | Checked with a real Claude Code turn (v0.14.0) |
| Codex | `examples/agents/codex.config.toml` (stdio) | Config checked by parsing, not inside the app |
| Cursor | `examples/agents/cursor.mcp.json` | Config checked by parsing |
| Antigravity | `examples/agents/antigravity.mcp_config.json`; a dock tab gets its own `formmd_tab` entry | Config checked by parsing |
| Grok Build | A dock tab gets a `formmd_tab` entry in its folder's `.mcp.json` (Grok Build reads Claude Code's project file); `./form-md agents install` prints where the config goes | Dock tab only |
| OpenCode | A dock tab (`internal/claudecode/opencode.go`); outside the dock, add the HTTP endpoint with a bearer token in OpenCode's own settings | Not tried outside the dock |

Every client needs a personal API token (Account settings, API tokens) in `FORMMD_MCP_TOKEN`, or signs in with OAuth.

## The dock

**Show or hide the terminal** (Mod+J) opens the family dock: a shell, Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama, missing programs under Not found with an Install button, and the Providers tab. Each agent tab gets a token of its own that ends when the tab closes. The dock is for the owner on a local form.md; on a server it is off unless `FORMMD_TERMINAL=on`. On Android the dock offers Providers, Ollama by address and the Termux agents.

## Providers

Admin settings, AI holds the providers (Anthropic, OpenAI, Google, OpenCode, OpenCode Go, xAI, OpenRouter, Ollama, LM Studio, your own); keys stay in the instance's encrypted store and the family's `providers` setting is derived from them, never holding a key. form.md has its own AI tools, so it has no separate assistant panel. Verified against a local stand-in only.

## The contract

1. A new tool goes in `internal/mcp`, declares whether it is read-only, and the manifest is regenerated with `./form-md agents manifest`; CI's `make check` runs the skill check.
2. Agents edit by block id and pass `run_id` and `idempotency_key` as [[API-and-agents]] describes, so their changes merge and retries do not double.
3. Never edit `web/src/dock/`; it is the family module.
4. No test may start a real agent program.

## Related

[[API-and-agents]] · [[Terminal-and-Claude-Code]] · [[Manual-Agents-and-AI]] · [[Architecture]]
