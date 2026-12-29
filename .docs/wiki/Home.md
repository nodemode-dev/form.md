# form.md Wiki

form.md is a self-hosted workspace where people and AI agents write documents, run databases and edit together in realtime.

This wiki is for the people who install and run an instance and for the people who change its code.

## At a glance

**Current version:** v0.78.1 · every version is on [[Releases]]

| | |
|---|---|
| **What it is** | One static Go binary (`form-md`) with the TypeScript web client embedded |
| **Where your data lives** | One data directory: a SQLite database (`form-md.db`), the uploaded files and a few small key files. There is no separate database server, cache or object store |
| **People and agents together** | The server holds the collaborative document itself, so an agent writing through MCP or the REST API merges with what a person is typing |
| **Stack** | Go 1.26, pure-Go SQLite, vanilla TypeScript and Vite, ProseMirror and Yjs; Rust and Tauri 2 for the desktop app, Kotlin for the Android app |
| **Platforms** | macOS, Windows and Linux (desktop app, or the server), web (any browser against a server), Android 14 or later on arm64 (in testing) |
| **Team** | one owner (nodemode-ai) |
| **Releases** | Built by formcompiler; the update check and the installer read its form.md-updates release |

## Where to go

### The user manual

For the person using form.md: [[User-Manual]], then [[Manual-Workspace]] · [[Manual-Pages-and-Editor]] · [[Manual-Sharing-and-Publishing]] · [[Manual-Import-and-Export]] · [[Manual-Settings]] · [[Manual-Agents-and-AI]] · [[Manual-Desktop-and-Offline]] · [[Manual-Android-and-Touch]] · [[Manual-Keyboard-Shortcuts]].

### Get it running

- The desktop app, the APK, the dev loop and the builds: [[Getting-Started]]

- Put an instance on a server: [[Install]]
- Your own copy on your own domain for a small team, start to finish: [[Self-hosting]]
- Every environment variable and the settings they seed: [[Configuration]]

### Keep it safe and reachable

- Encrypt the data directory at rest: [[Encryption]]
- HTTPS with your own certificate, built-in ACME, or a reverse proxy: [[TLS-and-ACME]]
- Reach the server through Cloudflare without opening a port: [[Tunnel]]
- Sign people in through Auth0: [[Auth0]]
- Sending mail through SMTP, Gmail or Microsoft 365: [[Mail]]
- Back up and restore: [[Backup-and-restore]]
- Keep one workspace on several computers through Google Drive or iCloud Drive: [[Cloud-sync]]
- Health checks, the data directory, logs, updates, memory, fail2ban and upgrades: [[Operations]]

### Use it

- Charts, heatmaps, the graph view, dashboards and boards: [[Data-views]]
- What works without a connection, and the installable app: [[Offline]]
- REST API, tokens, OAuth, rate limits and connecting agents: [[API-and-agents]]
- Context packs and the knowledge bank for agents: [[Context-and-knowledge]]
- The terminal and Claude Code inside the app: [[Terminal-and-Claude-Code]]
- The other Form apps on the same computer: [[Form-family]]
- Extensions: [[Extensions]]

### Change it

- How the parts fit: [[Architecture]]
- Repo layout, dev loop and conventions: [[Development]]
- Conventions, CI and pull requests: [[Development-Workflow]]
- Agents, MCP, skills and the terminal panel on one page: [[Agents-and-MCP]]
- The Android app: [[Android]]
- Branches, commits and releases: `BRANCHING.md` at the repo root and `.docs/BRANCHING.md`
- How a release is made: [[Releasing]]
- What each version brought: [[Releases]]
- Something broke: [[Troubleshooting]]

## What's new

- **v0.78.1** installs a translation program that holds none of Intel's libraries (see [[Translation]]).
- **v0.78.0** installs machine translation with one button, translates PDF and old Word files, keeps a file's layout in every format, splits a language between translators, and adds projects with a board of who has what (see [[Translation]]). The macOS and Linux apps now record the sound of a call (see [[Meetings]]).
- **v0.77.0** translates files and gives them back with their layout: a FormTxt document first of all, and Word, OpenDocument, RTF, HTML, EPUB and text files; and makes a new file in any of those formats from a translated page (see [[Translation]]).
- **v0.76.0** lets your own agents work in a meeting you allow them to read, and tightens translation: the same text translated in two ways is reported, a problem can be accepted with a reason, approval can wait until no problem is open, and every segment keeps its earlier versions (see [[Meetings]] and [[Translation]]).
- **v0.75.0** takes names from the call: connect Zoom, Google Meet or Teams to bring in a finished meeting's transcript or to put its names on lines you recorded, or open a recording or a transcript file (see [[Meetings]]).
- **v0.74.0** writes meetings down as they happen: a live transcript with who said what, worked out on the computer form.md runs on, for people in a room or in a call; a summary whose points name the line they come from; and a list of every agent and provider that got something from the meeting (see [[Meetings]]).
- **v0.73.0** translates a repeated sentence once: confirming it fills in the others, with one Undo; counts what repeats, is in the memory or is new before the work starts; finds words inside earlier translations and in the PDFs of your FormCite library while you translate; and offers citations on a translated page in that page's language (see [[Translation]]).
- **v0.72.0** translates pages in the workspace: jobs with a translator, a reviewer and a due date, a memory of approved translations, terms, checks, and XLIFF, TMX, TBX and CSV files (see [[Translation]]; machine translation needs a separate program that is not published yet); and cites sources from FormCite with a bibliography, readable by everyone who opens the page and kept in its exports.
- **v0.71.2** is a fix release about who can open what and about keeping what you typed: sign-up by email domain confirms the address by mail (it needs mail and a Public address), a person removed from a workspace loses its groups' access, private rows are private, Make private says what is still open, published databases show only what their views show, and text, cells and titles survive a lost connection or a failed save.
- **v0.71.1** is a small fix release: right-clicking the window no longer opens the browser's menu, and a meeting recording is no longer lost by a refresh or a closed window.
- **v0.71.0** brings the Form family's window: Settings as two joined panels, menus by keyboard, an arrow on the sidebar's edge, the terminal panel's tour once, and all 26 family themes; and `form-md run mcp`, which answers agents even when form.md is closed and can keep your token in the computer's password store.
- **v0.70.0** finishes the 0.69.0 follow-ups: database edits undo and redo with Mod+Z, Shift+Mod+Z and the Edit menu; group labels such as "No Status", Checked and To do show in your language; collapsed groups and board lanes stay collapsed; a property rename saves when you click away; the sidebar's Tags list includes tags only database rows carry; custom option colours show in charts, the graph view and published boards.
- **v0.69.0** makes what looks editable editable: tag colours that stay (tags only database rows carried lost theirs), renaming a tag everywhere, custom colours for tags and options, hiding a view's "No ..." group, board columns renamed, recoloured, added and dragged, list and gallery items edited on the card, Escape that cancels a cell edit, Replace, Rename and Edit link on pictures, files, link cards and embeds, links whose address can be changed, a read-only Viewing mode, tabs that reorder, and workspace templates that can be edited again.
- **v0.68.0** brings form.md to Android 14 and newer (the same server and window, Termux agents, files from other apps into Import), the family's AI providers (OpenCode, OpenCode Go, xAI, OpenRouter, Ollama and LM Studio beside Anthropic, OpenAI, Google and your own), OpenCode, Grok Build and Ollama in the terminal panel, and the window's own titlebar with its menus on Linux and Windows.
- **v0.67.1** fixes page covers: a picked gradient now shows (it stayed grey on every platform), Upload image and every other file picker work in the Linux app, and gradient covers show on board, gallery and published cards (issue #40).
- **v0.67.0** adds cloud sync: one workspace on several computers through a folder Google Drive or iCloud Drive already syncs, with encrypted snapshots, no account, and a choice when two computers both changed it (see [[Cloud-sync]]).
- **v0.66.0** opens the terminal panel's tabs on Windows: the shell, Claude Code, Codex, Cursor, Antigravity and Grok tabs and the Install buttons now work in the Windows app, in a Windows pseudo console (ConPTY, Windows 10 version 1809 or newer).
- **v0.65.0** adds Grok (xAI's Grok Build) as the fifth agent in the terminal panel with a tab of its own, an Install button that runs a missing program's official installer in a tab, Claude Code as the tab the panel opens on, and Chat messages that reach Claude Code on standard input so any sentence can be sent on Windows; an interface size from 50 to 200 % in Preferences, the View menu and Ctrl or Cmd with plus, minus and 0; 26 themes, with FORM-DARK and a coral accent for new users (saved choices stay as they are) and AMOLED Black true black everywhere; the Linux AppImage starting on Wayland desktops and adding itself to the applications menu; a Windows installer that stops a running server first; and the form.md mark on Home's side panel.
- **v0.64.0** keeps a page that is rewritten often loading by compacting it (comments and suggestions stay on their text and open editors reload it), draws large Mermaid diagrams, opens Mermaid as a preview on a canvas you can pan, zoom and open full screen, and gives a sankey Flows and Nodes tables and a choice of the largest 25, 50 or 100 flows.
- **v0.63.0** keeps long menus, right-click menus, the breadcrumb's page list and the slash and @ lists to three quarters of the window, with a menu that hangs from the top bar or a toolbar opening under it, and shows a fade and a small pill at the bottom while more rows are below.
- **v0.62.0** makes uploads work in the Windows desktop app, where every upload, a picture into a gallery's Files and media property among them, answered "Internal error."; lets a Files and media property take several files at once and every PNG, JPEG, GIF and WebP image inside a zip; gives an error toast a ? that opens what went wrong, with the request id and, in the desktop app, the cause; and keeps the desktop server's warnings and errors in `form-md.log` in the data folder.
- **v0.61.1** lets an account that has no password, such as the desktop app's owner, set its first one without being asked for a current one, and adds [[Self-hosting]], [[Auth0]] and the `deploy/gcp` scripts.
- **v0.61.0** brought a desktop app whose window signs in with a key the server makes at each start and accepts only once, so a sign-in from outside the app's window is refused, and third-party notices that a build writes exactly as they are kept, the demo media and the extension kit included.

Everything before that, version by version: [[Releases]].

## Status at a glance

How to read the State column:

| Word | Meaning |
|---|---|
| Stable | Built, in use, and not expected to change shape |
| Working | Built and checked the way the row says |
| **in testing** | Works against a stand-in or a test service, not yet against the real one |
| **not yet run**, **not yet tried** | Written, and not exercised where the row says |

### The core

| Area | State |
|---|---|
| Server, storage, accounts, workspaces, editor, databases, search, sharing | Stable, built through Phases 1 to 10 |
| REST API with `/api/docs` and OAuth, MCP endpoint | Stable · see [[API-and-agents]] |
| Interface and mail in 26 languages | Since v0.14.0; es-MX and fr-CA want a native read |
| Automated tests | No self-written tests by design; the 37 Go test files and the Playwright window smoke the owner asked for run in CI beside format, vet, type check, a build and a smoke run · see [[Development-Workflow]] |

### Writing and pages

| Area | State |
|---|---|
| Page styles with a workspace default, focus mode, word counts | Working since v0.15.0; checked in Chrome under CPU and network throttling |
| Image annotations, per-block alignment | Working since v0.16.0; checked in Chrome under CPU and network throttling |
| Custom workspace fonts, typewriter scrolling | Working since v0.17.0; checked in Chrome under CPU and network throttling |
| Board block, five creative embed providers, pictures on fresh public pages | Working since v0.18.0; checked in Chrome under CPU and network throttling |
| Phone block toolbar, renaming and removing uploaded fonts, the person_editing guard for agent replaces | Working since v0.21.0; checked in Chrome under CPU throttling · see [[API-and-agents]] |
| Picking, moving, recolouring and deleting single annotation marks, uploaded fonts on published pages, timeline windowing | Working since v0.23.0; checked in Chrome under CPU throttling |
| Annotation marks in Markdown and PDF exports, uploaded fonts in HTML exports, the list view loading as you scroll | Working since v0.24.0; checked in Chrome and by rasterizing the PDF |
| Saved styles, offline row deletes, faster bulk row updates (template lookup) | Working since v0.25.0; checked in Chrome and timed against v0.24.0 |

### Databases and views

| Area | State |
|---|---|
| Charts, heatmaps, the graph view, KPI dashboards and kanban upgrades | Working since v0.12.0 · see [[Data-views]] |
| Bulk row tools for agents about twice as fast again (six times faster than v0.24.0 for updates) | Since v0.27.0; timed against v0.26.0 · see [[Data-views]] |

### Offline

| Area | State |
|---|---|
| Recent pages kept offline, 1000-row offline databases, phone-width top bar and code blocks, described window commands | Working since v0.19.0; checked in Chrome · see [[Offline]] and [[Data-views]] |
| Offline cell edits kept and sent later, page styles on public pages and HTML exports, the slash setting in account settings | Working since v0.22.0; checked in Chrome · see [[Offline]] |
| Rows added offline, with client-made ids the server accepts | Working since v0.26.0; sent after a server restart without a reload since v0.38.0, checked with the server process stopped and restarted · see [[Offline]] |
| Board, gallery, calendar, timeline, map, graph, chart, dashboard and feed views of kept, recent and opened databases offline; heatmaps as last opened | Working since v0.37.0, checked with the server process stopped; the v0.32.0 and v0.33.0 versions did not work with the server really down · see [[Offline]] |
| Offline start from the service worker, installable app | Working, **in testing**; the installed app not yet tried on a phone · see [[Offline]] |

### Agents and the terminal

| Area | State |
|---|---|
| Context packs, the knowledge bank, `form-md mcp`, Claude Code, Codex and Cursor connections | Working since v0.13.0; the client configs are checked by parsing, not yet inside each app · see [[Context-and-knowledge]] |
| Terminal, Claude Code and its chat in the app, window commands for agents, `form-md cli` | Working since v0.14.0; checked with a real Claude Code turn, not yet under browser throttling · see [[Terminal-and-Claude-Code]] |
| Terminal and Claude Code panel checked under throttling: correct terminal cells, no empty first open, restart in place | Since v0.31.0; checked in Chrome at CPU 4x and 500 kbps · see [[Terminal-and-Claude-Code]] |
| Per-credential revoke: a signed-out session, deleted token or revoked OAuth grant loses its streams, sockets and terminals at once | Working since v0.30.0; checked in Chrome and over OAuth, and against v0.29.0 · see [[API-and-agents]] |
| Form family descriptor, `family_list` and `family_route` for formlit and formvis | Since v0.28.0; checked against stubs of the two apps' endpoints, not the apps themselves · see [[Form-family]] |
| Form family note in context packs, `family-routing` sub-skill, family numbers in `policy.json` | Since v0.29.0; checked against stubs of the two apps' endpoints · see [[Form-family]] |
| AI providers | Verified against a local stand-in, not yet against live provider keys |

### Running an instance

| Area | State |
|---|---|
| At-rest encryption, `form-md encrypt` | Working since v0.11.0, independently audited · see [[Encryption]] |
| `backup`, `restore`, `doctor`, `admin reset-owner` | Working since v0.11.0 · see [[Backup-and-restore]] and [[Operations]] |
| Automatic HTTPS from Instance settings, browser backup download, update check | Working since v0.11.0 · see [[TLS-and-ACME]], [[Backup-and-restore]], [[Operations]] |
| The first password of an account that has none (the desktop owner, accounts made by single sign-on) | Working since v0.61.1; checked against the built server, the Profile tab not yet looked at in a browser · see [[Install]] |
| Built-in ACME certificates | Working, **in testing**: checked against a test CA (Pebble), not yet against Let's Encrypt production · see [[TLS-and-ACME]] |
| Cloudflare tunnel | Working, **in testing** against a stand-in, not yet against real Cloudflare · see [[Tunnel]] |
| Gmail and Microsoft 365 sending | Working, **in testing** against a stub provider, not yet against Google or Microsoft · see [[Mail]] |
| `install.sh`, systemd unit, container image, releases through formcompiler | Written and tried locally (the image built and answered `/healthz`), **not yet exercised by a formcompiler release** · see [[Install]] |
| SAML and SCIM | Tested against a local identity provider only, not yet against Okta, Entra or Google Workspace |
| Hosting on Google Cloud with `deploy/gcp`, Auth0 through OpenID Connect | The scripts are syntax-checked, **not yet run** on a new project; Auth0 **not yet tried** against a tenant · see [[Self-hosting]] and [[Auth0]] |
| Windows scripts (`*.bat`) | Written, **not yet run** on a Windows host |
| Android app (v0.68.0) | **In testing.** Built by `setup/build_android` in formcompiler's experimental job, not yet run on a device; page-made (`blob:`) downloads do not reach the save sheet · see [[Android]] |
| Own titlebar with menus on Windows and Linux (v0.68.0) | **In testing**, not yet seen on a real Windows or Linux display; macOS keeps `src-tauri/src/menu.rs` · see [[Manual-Desktop-and-Offline]] |

## Editing this wiki

The source of truth for this wiki is the `.docs/wiki/` folder in the main repository. Edit pages there on a `docs/*` branch and merge the pull request into `main`. The `wiki` workflow (`.github/workflows/wiki.yml`) publishes the folder to the GitHub wiki on every push to main that touches `.docs/wiki/`, and can be run by hand. The GitHub wiki must have one page created by hand once before the first publish; until then the workflow stops and says so.

Direct edits in the GitHub wiki interface are overwritten at the next publish, so keep every change in the repository.

Changing a subsystem's behaviour (a command, an environment variable, a route, a file in the data directory) means updating its page in the same pull request. A page that lags the code is worse than no page, because it is trusted.

Formatting rules for all pages: no emojis anywhere, no em dashes (use an interpunct `·` or restructure the sentence), versions written `v1.2.3` with dots, times in US Eastern, plain markdown, real paths and real commands rather than abstract descriptions.
