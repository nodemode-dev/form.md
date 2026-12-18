# BUILD_NOTES · form.md

Build state and decisions that outlive one change. Rationale for code lives in the HASHOUT logs (`internal/`, `web/`, `src-tauri/`, `android/`).

## v0.69.0 · editing sprint: tags, database views, pages (2026-12-17)

| Part | Where |
| --- | --- |
| Tags | `internal/page/tree.go` (`tagged`, `RenameTag`), `internal/mcp/tools_write.go`, `web/src/ui/tag-menu.ts`, `web/src/ui/colour/` (the picker from FormVis by way of FormMorpheus 0.89.0); web/HASHOUT_LOG.md and internal/HASHOUT_LOG.md #tags-0-69 |
| Database views | `web/src/engine/collections.ts` (`viewSaved`), `web/src/extensions/database/views/` (board, list, table, calendar, timeline, map), `editors.ts`; web/HASHOUT_LOG.md #views-editing-0-69 |
| Pages | `web/src/extensions/blocks/` (handle, blockedit, linkedit), `web/src/ui/` (page-view, tab-drag, topbar, templates-dialog, library-view); web/HASHOUT_LOG.md #pages-editing-0-69 |
| Merge | one wait for a view's saved config, the option editor's colour list; web/HASHOUT_LOG.md #editing-0-69-0 |

- Start bundle: 271.9 KB gzip of the 272 KB bundlecheck budget, 0.1 KB left. The next change that adds to the start page has to move something into a lazy chunk first or raise the budget with its reason in internal/HASHOUT_LOG.md.
- Strings: `34.json` (tags), `34-views.json` and `34-pages.json` in every language folder; the catalogs merge in name order and share no key.

Known follow-ups, not fixed in 0.69.0:

- Group labels made by the server are English in every language ("No" and the property, Checked, Unchecked, To do, In progress, Complete; `internal/collection/query.go`).
- Five strings of the files cell editor from 0.62.0 are missing from all 25 catalogs (the upload progress and result messages).
- Database edits (cells, options, views) have no undo in the window; agents undo through `undo_run`.
- Renaming a property in the property editor still needs Done; a click elsewhere drops it.
- Map pins cannot be dragged; the calendar has no list of undated items; collapsed groups in table and list, and collapsed board lanes, last only until the view is reopened.
- Charts and the published site's board colour options only by preset name, so a custom option colour shows there as the default colour.
- Choosing Viewing hides the header's Add buttons and the tag field, which moves the page up by one row.
- Typing over a selected leaf block replaces it, and after the block menu closes the block stays selected.
- The code language menu has no type-to-find; there is no Move to another page in a menu; tabs cannot be renamed.
- The page menu's Style entry does nothing when the menu is opened from the sidebar or the Library while another view is open.
- Not tried in a real WebKitGTK window, on Windows or on Android: the picker's eyedropper shows only where the browser has `EyeDropper`, so it is hidden in WebKitGTK.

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
