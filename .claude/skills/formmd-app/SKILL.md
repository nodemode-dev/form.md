---
name: formmd-app
description: "Builds and changes the form.md app itself across its platforms: the Android build (Go server cross-compiled for android/arm64 and started by a Kotlin WebView shell, FormSlot carried as its own program, Termux agents, the shared engine provider, form factors), the AI providers (OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio and your own, and the family providers setting), the agent dock programs, and the window's menus and titlebar on Linux, Windows, macOS and Android. Use when a task touches android/, setup/build_android, internal/ai, internal/agentlookup, internal/claudecode, internal/formslot, internal/formportal, src-tauri, web/src/ui/titlebar.ts or the dock adapter. Not for editing pages or databases in a workspace, which the form-md MCP tools cover, and not for packing context, which contextual-compression covers."
---

# form.md app

form.md is one Go server with a TypeScript window. Every platform runs the same server and the same window; what differs is the shell around them. Route by the part the task touches:

| Task touches | Read |
| --- | --- |
| `android/`, `setup/build_android`, `cmd/form-md/dns_android.go`, `web/src/android.ts`, `web/src/dock-tabs.ts` | `sub-skills/android/SUB-SKILL.md` |
| `internal/ai`, the `providers` setting, Admin settings, AI | `sub-skills/providers/SUB-SKILL.md` |
| `src-tauri/src/menu.rs`, `src-tauri/src/titlebar.rs`, `web/src/ui/titlebar.ts`, the command list, the agent dock programs | `sub-skills/menus/SUB-SKILL.md` |

## Rules that hold everywhere

- One command list: menus, shortcuts, the command palette, agents (`window_command_run`) and the Android menu row all read `engine.commands`. A new action is a command first.
- FormPortal's folders come from `internal/formportal` (`PortalRoot`, `AppsFolder`, `InstallPath`), never from a path built by hand.
- Keys for AI providers stay sealed in the instance's encrypted store and go only to the provider's own address.
- Hand-made edits only, no tests beyond the ones the test plan names, no emoji, no em dash in Markdown.
- Checks: `make check`, `go test ./...`, `cd web && npm run build`, `cargo check` in `src-tauri`, and `setup/build_android` for the APK.
