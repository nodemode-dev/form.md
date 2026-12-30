<p align="center">
  <img src="assets/app-icon/form.md-256.png" width="128" height="128" alt="form.md icon">
</p>

<h1 align="center">form.md</h1>

<p align="center">
  <b>Workspace; documents, databases and realtime editing for people and agents.</b><br>
  Pages, database views, comments, sharing and publishing,<br>
  in one Go binary with one SQLite file. Self-hosted, no account elsewhere.
</p>

<p align="center">
  <img alt="version v0.78.1" src="https://img.shields.io/badge/version-v0.78.1-eef0f4?style=flat-square">
  <img alt="Go 1.26+" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="TypeScript and Vite" src="https://img.shields.io/badge/TypeScript-Vite-3178c6?style=flat-square">
  <img alt="macOS, Windows, Linux" src="https://img.shields.io/badge/macOS%20%C2%B7%20Windows%20%C2%B7%20Linux-native-2f7bf5?style=flat-square">
  <img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-3a3a3a?style=flat-square">
  <img alt="Status: Live - v0.78.1" src="https://img.shields.io/badge/status-Live%20--%20v0.78.1-2ea043?style=flat-square">
</p>

<p align="center">
  <a href="https://formmd.formai.tools/"><b>Download form.md on formai.tools</b></a> ·
  <a href="https://github.com/nodemode-dev/formcompiler/releases?q=form.md-v&expanded=true">Latest release</a> ·
  <a href="#run-it-from-source">Run it from source</a>
</p>

<br>

<p align="center">
  <img src="docs/images/form.md-hero.png" alt="A trail report page in form.md with a cropped sunrise photo as the cover, a green callout and the Trail survey database below it" width="100%"><br>
  <sub>An original report page: a cropped photo cover, a callout and a live database view, in the editor.</sub>
</p>

<p align="center">
  <a href="#features">Features</a> · <a href="#everything-in-the-box">In the box</a> · <a href="#built-for-agents">Agents</a> · <a href="#under-the-hood">Under the hood</a> ·
  <a href="#download">Download</a> · <a href="#run-it-from-source">Run from source</a>
</p>

<br>

<table>
  <tr>
    <td width="25%" valign="top"><h3>One binary</h3>A static Go binary with the web client embedded and one SQLite file beside it. No database server.</td>
    <td width="25%" valign="top"><h3>Server-held documents</h3>Every page is a CRDT the server applies itself, so an API edit merges into what a person is typing.</td>
    <td width="25%" valign="top"><h3>Rows are pages</h3>Many database views on one query engine, with relations, rollups and formulas.</td>
    <td width="25%" valign="top"><h3>Agent-ready</h3>An MCP server with OAuth, a REST API and a command line drive the same workspace.</td>
  </tr>
</table>

<br>

## Features

<table>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/images/form.md-database-table.png" alt="The Trail survey database as a table with zone, status, length, condition, surveyed and volunteers columns" width="100%">
      <br><sub>The same rows, as a table with typed columns.</sub>
      <h3>Database views</h3>Every row is a page. Switch one query between table, board, list, gallery, calendar, timeline and form, or see it as a chart, dashboard, heatmap, graph, map or feed.
    </td>
    <td width="50%" valign="top">
      <img src="docs/images/form.md-database-board.png" alt="The Trail survey database as a board grouped by status: Open, Needs repair and Closed" width="100%">
      <br><sub>A board grouped by the Status property.</sub>
      <h3>Boards that follow the data</h3>Group by any select, drag rows between columns and add views without copying anything.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/images/form.md-templates.png" alt="The template gallery with 90 templates in categories and live previews of dashboards" width="100%">
      <br><sub>The template gallery.</sub>
      <h3>Starts with 90 templates</h3>Documents, databases, dashboards and example projects, each previewed before you add it.
    </td>
    <td width="50%" valign="top">
      <h3>Edit together, share exactly</h3>Comments, suggested edits, history and six access levels, enforced by the server on every route. Publish a page as a site when you want it public.
    </td>
  </tr>
</table>

## Everything in the box

<table>
  <tr>
    <td width="33%" valign="top"><h4>Documents</h4>Block editor · slash menu · callouts · toggles · tables · columns · code · mentions · backlinks</td>
    <td width="33%" valign="top"><h4>Databases</h4>Table · board · list · gallery · calendar · timeline · form · heatmap · graph · charts · automations</td>
    <td width="33%" valign="top"><h4>Formats</h4>Opens: Markdown · HTML · CSV · ENEX · OPML · Word · Excel · Saves: Markdown · HTML · PDF · CSV</td>
  </tr>
</table>

## Built for agents

The window's commands, the REST API and the MCP server all act on the same pages and databases.

```sh
./form-md cli list              # every command in the open window
./form-md cli describe ID       # one command with its typed parameters
./form-md mcp                   # MCP server on stdio for Claude Code, Codex, OpenCode, Grok Build, Cursor and Antigravity
```

In the app's terminal panel, Claude Code, Codex, OpenCode, Grok Build, Cursor and Antigravity each open in a tab of their own already connected to form.md, Ollama opens with a local model, and a program that is not installed is listed under Not found with an Install button that runs its maker's installer in a tab, with the command shown.

`.mcp.json` and `.cursor/mcp.json` are already wired in this repo. The server also answers MCP over HTTP at `/mcp` and publishes its REST reference at `/api/docs`. See [`AGENTS.md`](AGENTS.md).

form.md is a server you sign in to, so what an agent may do is set by its credential, not by a question in the window. A personal API token or an OAuth grant is either read and write or read only, and can be limited to chosen workspaces; a read-only credential sees the tools that change nothing and is refused anything that changes the workspace. `./form-md agents install` registers form.md with Claude Code without putting the token on a command line: the setting it writes names `${FORMMD_MCP_TOKEN}`, which Claude Code reads from its own environment when it connects, so keep that variable exported where you start `claude`. `agents/manifest.json` lists every MCP tool, which ones are read-only, the skills and the transports; `./form-md agents manifest` rewrites it and `./form-md agents manifest --check` says when it is out of date.

## Extensions

form.md loads Form extensions (Form Extension Contract, API 1): install them with FormPortal, or run a folder from form.ext. They appear under Extensions in the sidebar (and the desktop menu bar), in the Extensions panel on the right and in Find a Command; each runs in a sandboxed frame and changes the page only through form.md's own `doc.*` commands, as one undo step, after you allow it. Extensions are installed, allowed and run only by the person in the window; agents and scripts are refused the extension commands. The API for extension authors is [`docs/EXTENSIONS.md`](docs/EXTENSIONS.md); the wiki page is Extensions.

## Under the hood

- **Go server:** pure-Go SQLite, a Yjs-compatible CRDT in Go, one writer connection and a query-only reader pool.
- **Web client:** vanilla TypeScript and Vite with ProseMirror and Yjs, no UI framework, embedded into the binary.
- **Encrypted at rest:** an XTS-AES-256 SQLite VFS and AES-256-GCM uploads, with a key kept outside the data directory.
- **Tested:** Go tests beside the code they cover (`go test ./...`), plus a TypeScript check (`./form-md check`).
- **Themes:** 26 dark and light profiles with accent, density, high contrast and interface size (50 to 200 %) in Preferences, including FORM-DARK, the default for new users, and AMOLED Black, true black on every surface for OLED screens.

<!-- formbench:start -->
## FormBench

<p>
  <a href="https://formai.tools/benchmarks/formmd/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://formai.tools/benchmarks/formmd/score-dark.svg">
      <img src="https://formai.tools/benchmarks/formmd/score.svg" alt="Form.md's current FormBench scores: Parity and Beyond" width="720">
    </picture>
  </a>
</p>

How Form.md compares with what it replaces and with its open rivals, check by check: [formai.tools/benchmarks/formmd](https://formai.tools/benchmarks/formmd/). The picture always shows the newest scores.
<!-- formbench:end -->

## Download

| Platform | Download | Release |
|---|---|---|
| macOS | [Download form.md for macOS](https://formai.tools/get/formmd/macos) | [form.md releases on FormCompiler](https://github.com/nodemode-dev/formcompiler/releases?q=form.md-v&expanded=true) |
| Windows | [Download form.md for Windows](https://formai.tools/get/formmd/windows) | [form.md releases on FormCompiler](https://github.com/nodemode-dev/formcompiler/releases?q=form.md-v&expanded=true) |
| Linux | [Download form.md for Linux](https://formai.tools/get/formmd/linux) | [form.md releases on FormCompiler](https://github.com/nodemode-dev/formcompiler/releases?q=form.md-v&expanded=true) |

All form.md builds are compiled and released from [FormCompiler](https://github.com/nodemode-dev/formcompiler); this repo holds the source.

The desktop app signs you in as the owner by itself, with no password. To open the same workspace in a browser at http://127.0.0.1:8750, first set a password in the app under Settings, Profile (no current password is asked the first time), then sign in with the email shown there, `owner@localhost` until you change it.

### Android

form.md runs on Android 14 (API 34) and newer, on 64-bit Arm tablets, phones, Samsung DeX and Arm Chromebooks: `form.md-<version>-android-arm64.apk`, built by `setup/build_android` and released from FormCompiler.

- The same server and window as the desktop app. The Go server is built for `android/arm64` and runs inside the app on 127.0.0.1; your workspace lives in the app's private storage, encrypted at rest with a key that the Android Keystore wraps. If that key cannot be unwrapped, form.md does not start and says why; it never makes a new key over your data.
- A wide window with a mouse gets the desktop layout, tablets a touch-sized one, phones one column. The menu row (File, Edit, View, Extensions, Window, Help) shows on every form factor.
- Markdown, text, HTML, CSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel files open in form.md from Files, Drive, mail or Share, straight into Import. Downloads go through Android's save sheet.
- The terminal panel opens with Providers (the instance's AI provider) and Termux agents: Claude Code, Codex, OpenCode and Grok Build run inside [Termux](https://termux.dev) once form.md may run commands there and `allow-external-apps=true` is set in `~/.termux/termux.properties`; only the agents Termux has are listed. Cursor and Antigravity have no Android build. An Ollama tab takes the address of an Ollama server on your network (or in Termux), shows its models and sets the one the AI tools use.
- FormSlot, the family's codebase memory for agents, ships inside the APK as its own program (GPL-3.0, see `NOTICES.md`).
- Other Form apps signed with the same key find the running server through the family's engine provider.

### AI providers

Admin settings, AI adds providers for the writing tools, Ask and the database AI: OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, or your own OpenAI-compatible server with its address, key and model. Keys are sealed in the instance's encrypted store and go only to that provider. OpenCode's GPT models use the Responses API and its Anthropic models the Messages API, chosen per model.

### Menus and titlebar

On Linux and Windows form.md draws one titlebar with its menus, the title and the window buttons; on Linux, Preferences, Desktop app, Use the desktop's titlebar keeps the desktop's frame and puts the menus in a row under it. On macOS the menus are only in the menu bar at the top of the screen. Every menu item is a command from the same list as the shortcuts, the command palette and agents.

## Demo

Three offline browser demos, each a double click on its `index.html`, on real public-domain and freely licensed material or your own files. No server, no network.

- [`demo/`](demo/README.md), editor and databases: edit Markdown pages in the real editor core and work a database in table and board views (credits in `demo/CREDITS.md`).
- [`demos/views/`](demos/views/README.md), database views: one dataset of US crewed spaceflight as table, board, gallery, list, calendar, timeline, chart and heatmap, with relations, rollups and formulas (credits in `demos/views/CREDITS.md`).
- [`demos/publish/`](demos/publish/README.md), writing and publishing: the whole window on a long illustrated page with comments, page history, a published page view and Markdown and HTML export (credits in `demos/publish/CREDITS.md`).

## Run it from source

Prefer it in your browser, or want to contribute? Run the web UI straight from this repo.

**Requires:** Go 1.26 or newer and Node.js 22 or newer.

```sh
git clone git@github.com:nodemode-dev/form.md.git
cd form.md
./form-md_oc_install   # installs Go modules and the web client's packages
./form-md              # server at http://127.0.0.1:8750, web client at http://127.0.0.1:5750
```

`./form-md desktop dev` opens the desktop window instead, and `./build_app --server-only` compiles `bin/form-md`. On Windows use `form-md_oc_install.bat` and `form-md.bat`. The first visit shows a set-up screen that creates the owner account.

| Variable | Purpose |
|---|---|
| `FORMMD_ADDR` | Listen address, default `127.0.0.1:8750` |
| `FORMMD_DATA` | Data directory for the database and uploads, default `./data` |

> [!IMPORTANT]
> **Status:** live. form.md is built and released for macOS, Windows and Linux. Instance-wide settings such as mail and single sign-on live in the app's Instance settings, and the wiki in `.docs/wiki` covers install, TLS, backups and operations.

**Host it yourself:** [`.docs/SELF_HOSTING.md`](.docs/SELF_HOSTING.md) takes your own copy of form.md to your own domain for a small team, step by step: one VM, automatic HTTPS, encrypted data, accounts by invitation, with the scripts in `deploy/gcp`.

**Contributing:** branch from `main`, keep changes to source here, and leave packaging and releases to FormCompiler. See [`BRANCHING.md`](BRANCHING.md) and [`AGENTS.md`](AGENTS.md).

## Repository

| Path | What it is |
|---|---|
| `cmd/form-md/` | Entry point and subcommands (serve, backup, restore, doctor, encrypt, keygen, admin, mcp, cli) |
| `internal/` | The Go server: pages, documents, databases, search, auth, sharing, MCP, transfer |
| `web/` | The TypeScript and Vite client |
| `src-tauri/` | The desktop shell around the server binary |

<br>

---

## Maintainers

| Maintainer | Role |
|---|---|
| [@nodemode-ai](https://github.com/nodemode-ai) | Owner |
| [@gbarnai](https://github.com/gbarnai) | Co-owner |

Code owners are set in [`.github/CODEOWNERS`](.github/CODEOWNERS).

## License

form.md is licensed under the Apache License 2.0 ([`LICENSE`](LICENSE), SPDX `Apache-2.0`). Copyright 2026 NodeAgentc, Inc. Third-party notices: [`NOTICES.md`](NOTICES.md), which the binary also serves at `/notices`.

<sub>Screenshot content: a cropped CC0 photo from Poly Haven; the page and data are original.</sub>
