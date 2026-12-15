# BUILD_NOTES · form.md

Build state and decisions that outlive one change. Rationale for code lives in the HASHOUT logs (`internal/`, `web/`, `src-tauri/`, `android/`).

## v0.68.0 · Android suite sprint (2026-12-15)

| Contract | Where |
| --- | --- |
| C1 FormPortal folders | `internal/formportal` (`PortalRoot`, `AppsFolder`, `InstallPath`); the extension loader and `family_list` use it |
| C2 providers | `internal/ai/providers.go`, `responses.go`; Admin settings, AI; settings key `providers` written by `Service.Sync` |
| C3 agent dock | `internal/agentlookup` (seven programs), `internal/claudecode/opencode.go`, the shared dock module, `web/src/dock-tabs.ts` |
| C4 menus and titlebar | `src-tauri/src/titlebar.rs`, `web/src/ui/titlebar.ts`, `web/index.html`; macOS `menu.rs` unchanged |
| C5 Android shell | `android/`, `setup/build_android`, `cmd/form-md/dns_android.go`, `web/src/android.ts` |
| C8 FormSlot | `internal/formslot`, `libformslot.so` in the APK, the GPL-3.0 line in `NOTICES.md` and the APK's notices |
| C9 engine discovery | `android/.../EngineProvider.kt` (shared file) |
| C10 skills | `.claude/skills/formmd-app` with android, providers and menus sub-skills |

- Android group C: the Go server, cross-compiled with `GOOS=android GOARCH=arm64 CGO_ENABLED=0`, runs as its own process; `minSdk 34`, `targetSdk 35`, `arm64-v8a`, applicationId `ai.nodemode.formmd`.
- FormSlot keeps GPL-3.0 and ships only in Android builds, as its own program reached over MCP on stdio, never linked: the owner's explicit decision (plan Q29). form.md's own licence (Apache-2.0) is unchanged.
- Provider keys stay in the instance's sealed store; the `providers` setting is derived from the rows and never holds a key.
- The assistant panel of C2 is for apps without a language model feature; form.md has its own AI tools, so it has no separate panel and no `assistant.enabled` switch.
- New window strings are in English in every language until the translation files catch up.
