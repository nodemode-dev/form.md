# BUILD_NOTES · form.md

Build state and decisions that outlive one change. Rationale for code lives in the HASHOUT logs (`internal/`, `web/`, `src-tauri/`, `android/`).

## v0.78.1 · the translator without Intel's libraries (2026-12-29)

- `lock.json` names `formtranslate-worker-0.1.0` from formai-binaries for `linux/amd64`, `darwin/amd64` and `windows/amd64`; ARM keeps the Python and CTranslate2's own wheels, which hold no Intel library. See internal/HASHOUT_LOG.md #worker-0-78-1.
- The worker's own needs decide what runs: glibc 2.35, macOS 14 on Intel, Windows 10.
- For a new worker release, take the three archives' SHA-256 and size from the release's `formtranslate-worker.json`, and copy `formtranslate/` into `internal/helper/py/` at the same version for ARM.

## v0.78.0 · no other app needed, and teams (2026-12-29)

| Part | Where |
| --- | --- |
| Translation program and file conversion | `internal/helper/`, `internal/translation/programs.go`, `convert.go`; internal/HASHOUT_LOG.md #helper |
| Call sound in the apps | `internal/soundin/`, `internal/meeting/sound.go`, `src-tauri/src/system_sound.rs`; src-tauri/HASHOUT_LOG.md #system-sound |
| Parts and projects | `internal/translation/shares.go`, `projects.go`; internal/HASHOUT_LOG.md #parts-and-projects |
| Window | `web/src/extensions/translation/programs.ts`, `split.ts`, `parts.ts`, `projects.ts`, `web/src/extensions/blocks/meeting-native.ts`; web/HASHOUT_LOG.md #projects |

- Migrations: `0043_translation_origin.sql`, `0044_translation_shares.sql`, `0045_translation_projects.sql`.
- New Go dependency: `github.com/jfreymuth/pulse` v0.1.3 (MIT), a PulseAudio client without C.
- The helper is a Python 3.13 from python-build-standalone with pinned wheels, 78 MB for translation and 82 MB for conversion, 51 MB where Python is there already (translation changed in v0.78.1). `lock.json` holds every address, size and SHA-256.
- `internal/helper/py/app/` is FormTxt 0.43.0's file code and `py/formtranslate/` is formtranslate 0.1.0, both unchanged. Update them by copying, never by editing.
- `cargo check` passes for macOS (arm64 and x64) and Linux. The macOS recording has not run on a Mac.
- Agents: 52 tools, 26 of them read-only.
- Strings: `46-translation-projects.json` in every language folder (63 keys).

## v0.77.0 · files in and out of a translation (2026-12-29)

| Part | Where |
| --- | --- |
| Reading, writing back, new files | `internal/translation/carrier/`; internal/HASHOUT_LOG.md #translation-files |
| Delivery | `internal/translation/deliver.go`, `files.go` |
| Window | `web/src/extensions/translation/deliver.ts`; web/HASHOUT_LOG.md #translation-files |

- Migration: `0042_translation_files.sql` (`translation_files`, with the original file). Word jobs made before this version have no file and offer new files only.
- FormTxt's three demo documents were translated end to end: its own reader and checker accept the results, and nothing but words and the language changed.
- `.doc` and PDF are read by FormTxt, not here. Its engine gives documents only to its own window, so there is no live link between the two apps for this.
- A FormTxt document with 4000 paragraphs (9204 segments) started in 1.5 s and was delivered in 0.2 s on the build computer.
- Strings: `45-translation-files.json` in every language folder (10 keys).

## v0.76.0 · agents in meetings, translation quality (2026-12-29)

| Part | Where |
| --- | --- |
| Meeting tools | `internal/mcp/tools_meeting.go`, `internal/meeting/list.go`; internal/HASHOUT_LOG.md #quality |
| Checks, acceptance, gate, history | `internal/translation/quality.go`, `internal/translation/tm/across.go` |
| Window | `web/src/extensions/translation/quality.ts`, `editor.ts`; web/HASHOUT_LOG.md #quality |

- Migration: `0041_translation_quality.sql` adds `translation_jobs.strict`, `translation_accepted`, `translation_history` and the trigger that fills it.
- Agents: 51 tools, 25 of them read-only. Agents cannot accept a problem and cannot change what agents may read.
- Strings: `44-translation-quality.json` in every language folder (15 keys).

## v0.75.0 · names from the call (2026-12-29)

| Part | Where |
| --- | --- |
| Zoom, Google Meet, Teams | `internal/meeting/connect.go`, `routes_services.go`; internal/HASHOUT_LOG.md #meeting-services |
| Transcripts and names | `internal/meeting/official.go` |
| Files and the dialog | `web/src/extensions/blocks/meeting-files.ts`; web/HASHOUT_LOG.md #meeting-services |

- Migration: `0040_meeting_services.sql` (`meeting_links`). Settings: `meeting.zoom`, `meeting.meet` and `meeting.teams`, each with `client_id` and `client_secret`.
- Zoom's paid Developer Pack is not needed: its live feed is not used.
- Checked against stand-ins for the three services, not against the real ones: no app is registered with them yet.
- The return address has the port of the server in it, so a desktop app that starts on another port needs the new address registered.
- Strings: `43-meeting-services.json` in every language folder (22 keys).

## v0.74.0 · meetings (2026-12-29)

| Part | Where |
| --- | --- |
| Speech programs and models | `internal/speech/`; internal/HASHOUT_LOG.md #meetings |
| Meetings, summary, who saw what | `internal/meeting/`, `internal/ai/ask.go` |
| Recording and transcript | `web/src/extensions/blocks/meeting-*.ts`, `web/src/styles/meeting.css`; web/HASHOUT_LOG.md #meetings |

- Migration: `0039_meetings.sql` (meetings, speakers, channels, lines, access). Sound is in `meetings/` in the data folder, programs and models in `speech/`; neither is in backups.
- Models: Whisper base or small (MIT), Silero VAD (MIT), pyannote segmentation 3.0 (MIT), WeSpeaker voxceleb resnet34 (CC BY 4.0, credited on the wiki's Meetings page). Downloaded by the user, never part of the binary.
- Strings: `42-meetings.json` in every language folder (59 keys).
- Diarization on three public samples gave the right number of speakers (4, 2, 2). Short interjections can still land on the wrong person. There is no measured error rate against labelled meetings.
- WebKit, in the macOS and Linux desktop windows, cannot capture the sound of a call. Since v0.78.0 the server does it there.

## v0.73.0 · repeated text, word counts, look-up (2026-12-28)

| Part | Where |
| --- | --- |
| Repeated segments | `internal/translation/repeat.go`, `segments.go`, `jobs.go`; internal/HASHOUT_LOG.md #translation-reuse |
| Word count and phrase search | `internal/translation/analysis.go`, `internal/translation/tm/phrase.go`, `web/src/extensions/translation/analysis.ts` |
| Look up, and FormCite's PDFs | `internal/cite/files.go`, `web/src/extensions/translation/lookup.ts` |
| Citation language | `web/src/extensions/blocks/cite-panel.ts`; web/HASHOUT_LOG.md #translation-reuse |

- Migration: `0038_translation_reuse.sql` adds `translation_jobs.repeats` and `translation_segments.solo`. Jobs that exist stay on `off`.
- Start bundle: 270.8 KB gzip of 272 KB with Go 1.26.9, the same as v0.72.0; the editor, the look-up and the word count load with the translations view.
- Strings: `41-translation-reuse.json` in every language folder (26 keys).
- Looking in PDFs needs a FormCite that lists `file-search` and `file-text` in `/status`; an older one is asked to be updated.
- FormCite is found through `engine.json` in its data folder. A folder moved by a setting only FormCite sees, and Android, where each app's storage is private, need a change in both apps.

## v0.72.0 · translation and citations (2026-12-26)

| Part | Where |
| --- | --- |
| Translation, server | `internal/translation/` (jobs, segments, files, the machine translation program's client), `internal/translation/tm/` (memory, terms, exchange files, checks), `internal/doc/nodes.go`, `internal/mcp/tools_translation.go`, `cmd/form-md/translate.go`; internal/HASHOUT_LOG.md #translation-memory and #translation-jobs |
| Translation, window | `web/src/extensions/translation/`; web/HASHOUT_LOG.md #translation |
| Citations | `internal/cite/`, `internal/doc/cite.go`, `web/src/extensions/blocks/cite.ts`, `cite-panel.ts`; internal/HASHOUT_LOG.md and web/HASHOUT_LOG.md #formcite |

- Migrations: 0034 the memory and terms, 0035 the jobs, 0036 FormCite, 0037 what was last written to a translated page.
- Start bundle: 270.5 KB gzip of 272 KB with Go 1.26.9, the version `go.mod` names (271.4 KB at 0.71.1). Go 1.27 compresses less and goes over the budget with the same files, so build with the version CI uses.
- Strings: `38-translation.json` (159 keys), `38-citations.json` (46 keys) and `server-translation.json` in every language folder.
- Machine translation: form.md only talked to the formtranslate program here. Since v0.78.0 it installs it (see above).

## v0.71.2 · who can open what, and work that is kept (2026-12-25)

| Part | Where |
| --- | --- |
| Access | `internal/auth/confirm.go`, `internal/page/` (`write.go`, `access.go`, `shares.go`, `teams.go`), `internal/workspace/workspace.go` (`dropMember`), `internal/collection/eval.go` (`visible`), `internal/site/published.go`, `internal/files/files.go`, `internal/webhook/webhook.go`; internal/HASHOUT_LOG.md #access-and-kept-work-0-71-2 |
| Work that is kept | `web/src/engine/collections.ts`, `pages.ts`, `doc/docs.ts`, `web/src/ui/offline-copy.ts`, `internal/doc/` (`room.go`, `service.go`, `versions.go`); web/HASHOUT_LOG.md #kept-work-0-71-2 |
| Databases, import, export | `internal/collection/` (`cache.go`, `query.go`, `formula/funcs.go`, `csv.go`, `schemaops.go`), `internal/transfer/` |
| Shell | `STOP_WAIT` in `src-tauri/src/main.rs`; src-tauri/HASHOUT_LOG.md #last-sync-0-71-2 |

- Migrations: `0032_search_pages.sql` (which edit of each page the index holds) and `0033_version_label.sql` (`page_versions.label`). A folder made by v0.71.1 was opened by this version: every page, row, share, file and version was as before, and a second start changed nothing but the time of the last start. v0.71.1 still opens the folder afterwards.
- A new column changes the cloud sync digest, so the first start after the update sends one new snapshot, as with every such migration.
- Start bundle: 271.7 KB gzip of 272 KB in 25 files, measured with Go 1.26.9; the inbox view and `push.ts` load just after the start. Measured with Go 1.27 the same files come out about 8 KB larger and fail the check.
- Strings: `38.json`, `38-private.json`, `39-export.json`, `39-offline.json`, `39-unsaved.json` and `40-private-pages.json` in every language folder (8 keys).

## v0.71.1 · right-click and recordings (2026-12-23)

| Part | Where |
| --- | --- |
| Right-click | `web/src/ui/browser-menu.ts` for the page, `src-tauri/src/browser_menu.rs` for the frames it cannot reach, one line in `src-tauri/splash/index.html`; web/HASHOUT_LOG.md and src-tauri/HASHOUT_LOG.md #right-click-0-71-1 |
| Recordings | `web/src/extensions/blocks/meeting.ts` (`recordingUnsaved`), `web/src/ui/reload-guard.ts`, `web/src/ui/close-guard.ts`, `src-tauri/src/close_guard.rs`, the Quit and Reload items in `src-tauri/src/menu.rs` |

- `browser-menu.ts`, `reload-guard.ts` and `browser_menu.rs` are the Form family's and stay the same in every app: change them everywhere or nowhere.
- Start bundle: 0.4 KB gzip more than v0.71.0.
- Strings: `37.json` in every language folder (2 keys).

## v0.71.0 · the family's window and one MCP command (2026-12-21)

| Part | Where |
| --- | --- |
| MCP | `cmd/form-md/bridge.go`, `token.go`, `internal/mcp/offline.go`, `internal/startup/address.go`; internal/HASHOUT_LOG.md #mcp-run-0-71 |
| Window | `web/src/ui/settings-dialog.ts`, `wired.ts`, `menubar-keys.ts`, `shell-extras.ts`, `web/src/dock-tour.ts`, the themes in `tokens.css` and `engine/prefs.ts`; web/HASHOUT_LOG.md #family-window-0-71 |
| Shell | `src-tauri/src/window_store.rs`; src-tauri/HASHOUT_LOG.md #window-store-0-71 |

- Start bundle: 270.9 KB gzip of 272 KB in 25 files, after the tabbed settings window moved out of `dialog.ts`.
- Strings: `36.json` in every language folder (9 keys).

Keys for AI providers and connections stay in the instance's own encrypted store, not the computer's password store: a form.md server can have many people and no desktop session, and its data folder is backed up and synced as a whole.

## v0.70.0 · the 0.69.0 follow-ups (2026-12-18)

| Part | Where |
| --- | --- |
| Undo for database edits | `web/src/engine/collections.ts` (`record`, `undo`, `recordSchema`), `web/src/extensions/database/index.ts` (`db.undo`, `db.redo`), `internal/collection/schemaops.go` (`restore`); web/HASHOUT_LOG.md and internal/HASHOUT_LOG.md #editing-followups-0-70 |
| Group labels | `internal/collection/query.go` (`label_key`, `label_arg`), `web/src/engine/collections.ts` (`groupLabels`) |
| Views | collapsed groups and lanes in `views/shared.ts`, the property name on close in `propedit.ts`, custom colours in `chartdraw.ts`, `graph.ts` and `internal/site/render.go` |
| Tags | `web/src/engine/pages.ts` (`tagList`, `retag`) |

- Start bundle: 271.5 KB gzip of 272 KB in 25 files, after the Trash view and the shared space dialog became lazy (271.9 KB in 24 files at 0.69.0). The budget is unchanged.
- Strings: `35.json` in every language folder (9 keys, among them the files cell editor's six messages from 0.62.0).

Still open from 0.69.0, not in this release: map pins cannot be dragged; the calendar has no list of undated items; Viewing moves the page up by one row; typing over a selected leaf block replaces it; the code language menu has no type-to-find; no Move to in menus; tabs cannot be renamed; the page menu's Style entry from the sidebar or the Library; nothing tried in WebKitGTK, on Windows or on Android.

Found in 0.70.0, not fixed: date, number and true or false group labels are still English; Show pages tagged lists only loaded pages, so a tag carried only by rows lists none there; the database undo history is per window and ends with it; about 80 other window strings (the diagram view, extensions, What went wrong, a few settings) are missing from all 25 catalogs.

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
