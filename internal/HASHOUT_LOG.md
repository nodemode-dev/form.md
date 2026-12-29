# HASHOUT_LOG · backend · form.md

Living log of all comment content, explainers, rationale, TODOs and removed code for the Go side of the repo (`cmd/`, `embed.go`, `internal/`, `tools/`). Source files stay comment-free per dev-rules `hashout-log`; everything they would have said lives here, indexed. Read this first, then edit code surgically. Paths are relative to the repo root.

Current build version: v0.78.1
Last updated: 2026-12-29 · v0.78.1: the published translator on Intel and AMD processors (#worker-0-78-1); 2026-12-29 · v0.78.0: the translation program and file conversion installed by form.md (#helper), the computer's sound (#sound), parts and projects (#parts-and-projects), migrations 0043 to 0045; 2026-12-29 · v0.77.0: files in and out of a translation, migration 0042 (#translation-files); 2026-12-29 · v0.76.0: meeting tools for agents, checks across segments, acceptance, approval gate, history, migration 0041 (#quality); 2026-12-29 · v0.75.0: Zoom, Google Meet and Teams transcripts, names on lines, migration 0040 (#meeting-services); 2026-12-29 · v0.74.0: speech on this computer, meetings, who saw what, migration 0039 (#meetings); 2026-12-28 · v0.73.0: repeated segments, word counts, phrase search, FormCite's PDFs, migration 0038 (#translation-reuse); 2026-12-26 · v0.72.0: the translation memory, terms and exchange files (#translation-memory), translation jobs, nine agent tools and `form-md cli translate` (#translation-jobs), citations from FormCite (#formcite), migrations 0034 to 0037; 2026-12-23 · v0.71.1: no server change (the version only; right-click and recordings are the window's and the shell's, see web/HASHOUT_LOG.md and src-tauri/HASHOUT_LOG.md #right-click-0-71-1); 2026-12-21 · v0.71.0: `run mcp` answers its first message and its lists by itself, a token in the password store, the open app's address (#mcp-run-0-71); 2026-12-18 · v0.70.0: label_key and label_arg on the group and chart labels the server makes, a schema add that restores a deleted property under its id, custom colours on published boards under a hashed style in the CSP (#editing-followups-0-70); 2026-12-17 · v0.69.0: the tag list counts database rows, rename_tag and set_tag_color, hide_none and #rrggbb option colours, FormVis credited (#tags-0-69); the bundlecheck budget at 272 KB (#pages-editing-0-69); 2026-12-15 · v0.68.0: FormPortal's folders from internal/formportal, the family's providers and OpenCode's endpoints, seven agent programs, FormSlot over MCP on stdio, DNS on Android (#android-suite-0-68); 2026-12-14 · v0.67.1: gradient covers on published gallery cards (#covers-0-67-1); 2026-12-14 · v0.67.0: cloud sync through a Google Drive, iCloud Drive or other synced folder, `form-md sync`, the /api/admin/sync routes (#cloud-sync-0-67); 2026-12-11 · v0.66.0: terminals on Windows through ConPTY, every dock kind offered there (#conpty-0-66); 2026-12-11 · v0.65.0: the shared finder 1.2.0 with Grok and short names, a Grok tab, a Windows route for every program the dock and Chat start, the Chat message on standard input, the shell tab's fallback, Install buttons, a 271 KB start budget (#suite-0-65); 2026-12-10 · v0.64.0: a page whose stored state has grown from rewrites is compacted, with its comment and suggestion anchors moved and open editors told to reopen (#doc-compact); 2026-11-30 · v0.63.0: no server change (the version only; the menu cap and hint are in web/HASHOUT_LOG.md #menu-cap-hint, the start budget in tools/bundlecheck is 269 KB); 2026-11-29 · v0.62.0: an upload is closed before it is renamed, so uploads work on Windows; the desktop server keeps its warnings and errors in form-md.log and a 500 carries its request id, with the cause in the desktop app; POST /api/files/unzip (#p34-upload-log); with the person-only window commands of #window-person-only; 2026-11-22 · v0.61.1: an account without a password sets its first one (issue #21), and deploy/gcp for any domain (#p33-first-password); 2026-11-20 · v0.61.0: the server makes the desktop window's key and accepts it once, and make build writes the committed NOTICES.md (#p32-leftovers); 2026-11-20 · v0.60.0: nothing the server starts opens a console window on Windows, `FORMMD_ENGINE_WINDOWED=0` to see it (#p31-no-console); 2026-11-20 · v0.59.0 no server change (the version only; see web/HASHOUT_LOG.md #family-names); 2026-11-20 · v0.58.0: an ended process not yet collected counts as gone where there is no /proc; `form-md where`; Antigravity in `agents install` (#p30-sprint-finish); 2026-11-19 · v0.57.0: a folder per Antigravity tab; a lock record, a server left behind replaced, a live one refused with a sentence, and the server stopping when the app that started it is gone (#p29-windows-start); 2026-11-19 · v0.56.0: one finder for the four agent programs, an Antigravity tab, tests that can find only stand-in programs (#p28-agent-finder); 2026-11-19 · v0.55.0: no engine change; a test that checks the copied terminal panel files in web/src/dock against their manifest (see web/HASHOUT_LOG.md #family-dock); 2026-11-19 · v0.54.0: the window command tools announced as able to change the workspace, `agents install` without the token on a command line, a terminal attached only from the server's own page (#p25-batch3); `agents/manifest.json` and its check (#p26-batch5); a token per agent tab, Codex and Cursor tab kinds, `GET /api/dock` and `GET /api/dock/agents` (#p27-dock-contract); 2026-11-13 · v0.53.0: `date_range` on the query and chart routes, ANDed with the view filter and validated strictly; `today`, `past_7_days` and `past_30_days` within options (#p24-date-range); 2026-11-09 · v0.52.2: the Dockerfile's web stage copies the three demo builds the interface build packs, so the container image builds again; 2026-11-09 · v0.52.1: no engine change (the version only); 2026-11-09 · v0.52.0: pagestyle's sixth key, header (left by default, center, right), cleaned, merged and written as data-style-header in the first frame (#p23-header); 2026-11-09 · v0.51.0: static serves /demo/* and /demos/* (the in-app demos embedded from web/dist) with demoCSP, a sandboxed policy with no connect-src, and X-Frame-Options SAMEORIGIN so the window can frame them; the reasoning is in web/HASHOUT_LOG.md #src-ui-demos-ts; 2026-10-30 · v0.47.7: public hardening (automatic HTTPS order, terminal only for direct requests, MCP config file, desktop Host guard and no setup, AI key dropped on a new address, downloads from dl.formai.studio); v0.46.1: the update check reads formcompiler's form.md-updates release (update.go); v0.46.0: version only (Home's Templates side panel); v0.45.3: version only (the icon's tag); v0.45.2: version only (the icon's edge); v0.45.1: version only (the new app icon); v0.45.0: the recursive template builder (sub-pages, related databases, placeholders, relative dates, relation values by title), Data & charts and Example projects, project previews, the code block view in Markdown; v0.44.0: the template library and previews, search shared-space filter and direction, the appearance preference, /desktop/enter to /home?start=1; v0.43.0: desktop mode (FORMMD_DESKTOP_KEY, /desktop/enter, stdin stop, port fallback), desktop notices; v0.42.1: the notices tool finds the Go licence outside GOROOT; v0.42.0: Claude Code launched like formlit's, chat events for every window, form-md mcp autostart, the sparkle retired; v0.41.0: import sources by file format, PDF text in search, webhook page records, the web as an answer source, published boards and galleries, the grouped-offset fix; Phase 14: terminals, Claude Code and its chat, window commands, form-md cli, 26 languages
Last updated: 2026-12-25 · v0.71.2: who can open what (sign-up by email domain, leaving a workspace, private rows, published databases, files, webhooks), linked databases without locks, search after a stop, migrations 0032 and 0033 (#access-and-kept-work-0-71-2); 2026-12-23 · v0.71.1: no server change (the version only; right-click and recordings are the window's and the shell's, see web/HASHOUT_LOG.md and src-tauri/HASHOUT_LOG.md #right-click-0-71-1); 2026-12-21 · v0.71.0: `run mcp` answers its first message and its lists by itself, a token in the password store, the open app's address (#mcp-run-0-71); 2026-12-18 · v0.70.0: label_key and label_arg on the group and chart labels the server makes, a schema add that restores a deleted property under its id, custom colours on published boards under a hashed style in the CSP (#editing-followups-0-70); 2026-12-17 · v0.69.0: the tag list counts database rows, rename_tag and set_tag_color, hide_none and #rrggbb option colours, FormVis credited (#tags-0-69); the bundlecheck budget at 272 KB (#pages-editing-0-69); 2026-12-15 · v0.68.0: FormPortal's folders from internal/formportal, the family's providers and OpenCode's endpoints, seven agent programs, FormSlot over MCP on stdio, DNS on Android (#android-suite-0-68); 2026-12-14 · v0.67.1: gradient covers on published gallery cards (#covers-0-67-1); 2026-12-14 · v0.67.0: cloud sync through a Google Drive, iCloud Drive or other synced folder, `form-md sync`, the /api/admin/sync routes (#cloud-sync-0-67); 2026-12-11 · v0.66.0: terminals on Windows through ConPTY, every dock kind offered there (#conpty-0-66); 2026-12-11 · v0.65.0: the shared finder 1.2.0 with Grok and short names, a Grok tab, a Windows route for every program the dock and Chat start, the Chat message on standard input, the shell tab's fallback, Install buttons, a 271 KB start budget (#suite-0-65); 2026-12-10 · v0.64.0: a page whose stored state has grown from rewrites is compacted, with its comment and suggestion anchors moved and open editors told to reopen (#doc-compact); 2026-11-30 · v0.63.0: no server change (the version only; the menu cap and hint are in web/HASHOUT_LOG.md #menu-cap-hint, the start budget in tools/bundlecheck is 269 KB); 2026-11-29 · v0.62.0: an upload is closed before it is renamed, so uploads work on Windows; the desktop server keeps its warnings and errors in form-md.log and a 500 carries its request id, with the cause in the desktop app; POST /api/files/unzip (#p34-upload-log); with the person-only window commands of #window-person-only; 2026-11-22 · v0.61.1: an account without a password sets its first one (issue #21), and deploy/gcp for any domain (#p33-first-password); 2026-11-20 · v0.61.0: the server makes the desktop window's key and accepts it once, and make build writes the committed NOTICES.md (#p32-leftovers); 2026-11-20 · v0.60.0: nothing the server starts opens a console window on Windows, `FORMMD_ENGINE_WINDOWED=0` to see it (#p31-no-console); 2026-11-20 · v0.59.0 no server change (the version only; see web/HASHOUT_LOG.md #family-names); 2026-11-20 · v0.58.0: an ended process not yet collected counts as gone where there is no /proc; `form-md where`; Antigravity in `agents install` (#p30-sprint-finish); 2026-11-19 · v0.57.0: a folder per Antigravity tab; a lock record, a server left behind replaced, a live one refused with a sentence, and the server stopping when the app that started it is gone (#p29-windows-start); 2026-11-19 · v0.56.0: one finder for the four agent programs, an Antigravity tab, tests that can find only stand-in programs (#p28-agent-finder); 2026-11-19 · v0.55.0: no engine change; a test that checks the copied terminal panel files in web/src/dock against their manifest (see web/HASHOUT_LOG.md #family-dock); 2026-11-19 · v0.54.0: the window command tools announced as able to change the workspace, `agents install` without the token on a command line, a terminal attached only from the server's own page (#p25-batch3); `agents/manifest.json` and its check (#p26-batch5); a token per agent tab, Codex and Cursor tab kinds, `GET /api/dock` and `GET /api/dock/agents` (#p27-dock-contract); 2026-11-13 · v0.53.0: `date_range` on the query and chart routes, ANDed with the view filter and validated strictly; `today`, `past_7_days` and `past_30_days` within options (#p24-date-range); 2026-11-09 · v0.52.2: the Dockerfile's web stage copies the three demo builds the interface build packs, so the container image builds again; 2026-11-09 · v0.52.1: no engine change (the version only); 2026-11-09 · v0.52.0: pagestyle's sixth key, header (left by default, center, right), cleaned, merged and written as data-style-header in the first frame (#p23-header); 2026-11-09 · v0.51.0: static serves /demo/* and /demos/* (the in-app demos embedded from web/dist) with demoCSP, a sandboxed policy with no connect-src, and X-Frame-Options SAMEORIGIN so the window can frame them; the reasoning is in web/HASHOUT_LOG.md #src-ui-demos-ts; 2026-10-30 · v0.47.7: public hardening (automatic HTTPS order, terminal only for direct requests, MCP config file, desktop Host guard and no setup, AI key dropped on a new address, downloads from dl.formai.studio); v0.46.1: the update check reads formcompiler's form.md-updates release (update.go); v0.46.0: version only (Home's Templates side panel); v0.45.3: version only (the icon's tag); v0.45.2: version only (the icon's edge); v0.45.1: version only (the new app icon); v0.45.0: the recursive template builder (sub-pages, related databases, placeholders, relative dates, relation values by title), Data & charts and Example projects, project previews, the code block view in Markdown; v0.44.0: the template library and previews, search shared-space filter and direction, the appearance preference, /desktop/enter to /home?start=1; v0.43.0: desktop mode (FORMMD_DESKTOP_KEY, /desktop/enter, stdin stop, port fallback), desktop notices; v0.42.1: the notices tool finds the Go licence outside GOROOT; v0.42.0: Claude Code launched like formlit's, chat events for every window, form-md mcp autostart, the sparkle retired; v0.41.0: import sources by file format, PDF text in search, webhook page records, the web as an answer source, published boards and galleries, the grouped-offset fix; Phase 14: terminals, Claude Code and its chat, window commands, form-md cli, 26 languages

---

## Org-navi-map

```
form.md/
├── embed.go                         package formmd: embeds web/dist and NOTICES.md
├── go.mod, go.sum                   module github.com/nodemode-ai/form.md, Go 1.26+
├── NOTICES.md                       generated third-party notices, embedded, served at /notices
├── Makefile                         build, web, notices, server, release, check, clean
├── form-md                          root command set: boot (default), install, build, release, serve, claude, mcp, agents, cli, check, counts, clean
├── form-md.bat                      Windows dev boot: Go server on :8750 plus Vite on :5750
├── build_app                        one script from a clean clone to bin/form-md (or every target with --all)
├── form-md_oc_install (+ .bat)      installs both sides
├── cmd/
│   └── form-md/
│       ├── main.go                  subcommands (serve, version, help), wiring, exit codes
│       ├── cli.go                   form-md cli list|describe|run: the open window's command catalogue over REST
│       ├── sync.go                  form-md sync status|now|off|keep|on: cloud sync without a browser
│       ├── token.go                 the bridge's token in the computer's password store, and the open app's address
│       └── bridge.go                form-md run mcp: stdio to Streamable HTTP bridge for command-based MCP clients
├── internal/
│   ├── HASHOUT_LOG.md               this file
│   ├── admin/
│   │   └── admin.go                 /api/admin/*: users, roles, access, ownership, emergency, stranded, settings, mail test
│   ├── app/
│   │   ├── app.go                   Deps (incl. Middleware), Module interface, Run (listen, serve, graceful shutdown)
│   │   ├── version.go               Version (set by -ldflags), Product name
│   │   ├── health.go                GET /healthz
│   │   └── notices.go               GET /notices
│   ├── agent/
│   │   ├── agent.go                 chats, messages, memory, prefs (instructions page)
│   │   ├── loop.go                  the agent turn: system prompt, tools, step loop, run finish
│   │   ├── custom.go                custom agents: CRUD, triggers, NextRun, runs list
│   │   ├── runner.go                schedule loop, event triggers, debounce, loop guards, launch
│   │   └── module.go                /api/agent*, /api/workspaces/{id}/agents, /api/agents/*
│   ├── agentrun/
│   │   └── agentrun.go              runs and their undo steps, undo in reverse, run listing
│   ├── ai/
│   │   ├── provider.go              Provider and Transcriber interfaces, messages, SSE reader
│   │   ├── anthropic.go             Messages API stream with tools
│   │   ├── openai.go                chat/completions stream with tools (OpenAI, Gemini, compatible), transcription
│   │   ├── service.go               providers, allow-list, resolve, Allowed, Exec, Run, Transcribe, usage
│   │   ├── writing.go               writing actions and their prompts
│   │   └── module.go                admin AI routes, models, workspace switch, complete, transcribe
│   ├── aifill/
│   │   └── aifill.go                AI autofill: per-type answers, fill all, refill on change
│   ├── analytics/
│   │   └── analytics.go             page views per viewer per day, page and workspace reports, view privacy
│   ├── answer/
│   │   └── answer.go                POST /api/ai/answer: sources from search, cited stream
│   ├── cite/
│   │   ├── client.go                FormCite's cite service: where it is, one request, the refusals
│   │   ├── service.go               pairing per person, search, styles, a page's citations, sources to add
│   │   ├── rich.go                  FormCite's HTML to plain text runs
│   │   └── module.go                /api/cite/*, signed-in browsers on this computer only
│   ├── audit/
│   │   ├── audit.go                 audit_log writer: actor kind, action, workspace, page, field changes
│   │   └── query.go                 filtered, cursor-paged reads, facets, retention purge
│   ├── auditapi/
│   │   └── auditapi.go              GET /api/workspaces/{id}/audit and audit.csv for admins
│   ├── auth/
│   │   ├── apptoken.go              per-account write token for Claude Code inside form.md, rotated each server start
│   │   ├── password.go              argon2id hash and verify, concurrency cap, dummy hash
│   │   ├── totp.go                  TOTP check with replay step, otpauth URL, QR as SVG, recovery codes
│   │   ├── service.go               Service, session cookies, credential middleware, handler wrappers
│   │   ├── users.go                 setup, login, logout, signup, policy, /api/me, password, email, CreateAccount
│   │   ├── account.go               TOTP enrolment, API tokens, signed-in sessions
│   │   ├── oidc.go                  Google, Microsoft and generic OIDC sign-in, SSOProviders
│   │   ├── saml.go                  SAML 2.0 service provider: metadata, start, ACS, account linking, SAML-only
│   │   ├── invites.go               invitations: create, list, cancel, look up, accept
│   │   ├── confirm.go               sign-up by email domain: the mailed link and the account it makes
│   │   └── module.go                route table for /api/auth, /api/setup, /api/me, invites
│   ├── claudecode/                  terminals (PTY, or ConPTY on Windows, over WebSocket), Claude Code launch and chat (claude -p stream-json), window command bridge
│   ├── cloudsync/                   cloud sync through a Google Drive, iCloud Drive or other synced folder: providers, folder format, digest, engine, /api/admin/sync
│   ├── formext/                     Form Extension Contract API 1 host: resolver (port of formext_host.py), /api/extensions routes
│   ├── collection/                  databases: schema, rows, query stages, formula language, views, forms, CSV, public tables
│   ├── comment/                     threads, replies, reactions, resolve, mentions, suggested edits
│   ├── contextpack/
│   │   ├── policy.go                policy.json from the contextual-compression skill: types, validation, budgets, token estimate
│   │   ├── text.go                  words, stems, similarity, digest, outline
│   │   ├── bank.go                  the knowledge bank: record with dedupe and conflicts, verdicts, decay, search, Brief for agents
│   │   ├── pack.go                  context packs: sections, ranking, focus compression, delta, links, rendering
│   │   ├── review.go                hygiene report: stale, weak, duplicate and conflicting items
│   │   └── undo.go                  agent-run undo steps for knowledge writes
│   ├── config/
│   │   └── config.go                FORMMD_* env vars (incl. FETCH_PRIVATE, KEY_FILE, ACME_*, UPDATE_URL), defaults, validation
│   ├── crypt/
│   │   ├── key.go                   operator key: parse, KeyPath (env or systemd credential), Load with key check, HKDF subkeys
│   │   └── stream.go                sealed files: chunked AES-256-GCM writer, seekable reader, Seal/Unseal, ReadFile/WriteFile
│   ├── cryptvfs/
│   │   └── vfs.go                   SQLite shim VFS: XTS-AES-256 pages for the database, WAL and journals; temp files with a random key
│   ├── doc/
│   │   ├── schema.go                root fragment name, mark order, block ids, attribute readers
│   │   ├── room.go                  a page's CRDT: load, apply, persist, compact, awareness relay
│   │   ├── conn.go                  the /sync socket: frames, open and leave, write check, queues, identity
│   │   ├── service.go               rooms and sockets, materialiser, copier, Markdown read and write, backlinks, routes
│   │   ├── markdown.go              CRDT to Markdown, plain text, snippet, thumbnail and references
│   │   ├── parse.go                 Markdown to blocks (goldmark) and blocks to CRDT operations
│   │   ├── html.go                  CRDT to the editor's HTML for the first frame
│   │   ├── math.go                  $ and $$ in Markdown, MathML allow-list
│   │   ├── embed.go                 embed providers and the generic https embed
│   │   ├── synced.go                synced roots, cross-page first-frame rendering
│   │   ├── versions.go              page history: deflated Yjs states, list, read, save, restore record, purge
│   │   ├── blocks.go                block-addressed edits with inverses, outline, agent presence
│   │   ├── meeting.go               the meeting block's head text, shared by server and editor
│   │   └── public.go                the HTML writer's public mode for published pages
│   ├── events/
│   │   └── events.go                Hub: sequenced events, replay ring, audience filter, GET /api/events (SSE)
│   ├── family/
│   │   └── family.go                form family: descriptor, loopback lookups of formlit and formvis, task routing
│   ├── files/
│   │   ├── files.go                 uploads, sniffing, access-checked serving at /files/{id}, sweep
│   │   └── fetch.go                 POST /api/files/import: a linked file brought in with its size
│   ├── icon/
│   │   └── icon.go                  the one rule for icon values: a name from the shared set or an uploaded file
│   ├── i18n/
│   │   ├── i18n.go                  T(lang, msg, args), UserLang, LoadFS (merges the client catalogs embedded by embed.go)
│   │   └── de.go                    German for server-built mail and push text
│   ├── inbox/                       notifications, web push (VAPID), email fallback, reminders
│   ├── helper/                      the translation program and file conversion: lock.json, download, start, remove
│   │   └── py/                      run.py and formmd_*.py (ours), app/ (FormTxt's file code, unchanged), formtranslate/ (unchanged)
│   ├── httpx/
│   │   ├── router.go                ServeMux wrapper, middleware chain, /api/ 404 catch-all
│   │   ├── middleware.go            request id, panic recovery, access log, security headers
│   │   ├── respond.go               JSON and error envelopes (code, message, data)
│   │   ├── request.go               APIError, Problem, Decode, client address, scheme and origin
│   │   └── ratelimit.go             per-key token buckets with a non-consuming check
│   ├── ids/
│   │   └── ids.go                   128-bit random ids, lowercase base32
│   ├── mail/
│   │   └── mail.go                  Mailer: SMTP (TLS, STARTTLS, none), OAuth sender registry
│   ├── mcp/
│   │   ├── tools_window.go          window_commands, window_command_describe, window_command_run
│   │   ├── server.go                /mcp transport: versions, headers, dispatch, errors
│   │   ├── tools.go                 tool registry, run grouping, idempotency, result framing
│   │   ├── tools_read.go            read tools
│   │   ├── tools_write.go           write tools with undo steps
│   │   ├── internal.go              Specs and Invoke for in-process agents
│   │   ├── tools_context.go         context_pack and knowledge_* tools, skill prompts and resources
│   │   └── skill.go                 GET /api/mcp/skill.zip (form-md plus contextual-compression)
│   ├── oauth/
│   │   └── oauth.go                 OAuth 2.1 for agents: metadata, DCR, CIMD, consent, codes, tokens, grants
│   ├── netguard/
│   │   └── netguard.go              the outbound HTTP client that only reaches public addresses
│   ├── order/
│   │   └── order.go                 fractional base62 sort keys: Between, After, Before, Valid
│   ├── pagestyle/                   page style validation shared by pages and the workspace default
│   ├── page/
│   │   ├── access.go                levels, the chain walk, viewer, Reach
│   │   ├── shares.go                shares, share links (resolve, grant, revoke), guest invitations, shared with me
│   │   ├── teams.go                 teamspaces and groups
│   │   ├── share_routes.go          routes for teamspaces, groups, shares and links
│   │   ├── page.go                  Meta, Service, access check, private owner, title and tag cleaning, emit
│   │   ├── tree.go                  Tree, Trash listing, Get with path, tags and tag colours
│   │   ├── write.go                 create, update, move (in and across workspaces), duplicate, trash, restore, purge
│   │   ├── extras.go                favorites with order, visits, recent pages
│   │   ├── content.go               SetContent from the materialiser, Readable, Titles
│   │   └── module.go                route table for pages, trash, tags, favorites, recent
│   ├── policy/
│   │   ├── principal.go             Principal: one shape for every credential, context helpers
│   │   └── gate.go                  Gate.Workspace access check, agent policy, emergency grants, memberships
│   ├── search/
│   │   ├── search.go                FTS5 index worker, tiered ranking, filters, GET /api/search
│   │   ├── passages.go              Markdown split into passages with heading paths
│   │   ├── sources.go               keyword OR search for AI answers, visibility-filtered
│   │   ├── context.go               Passages: any-word passages with rank, heading and page age for context packs
│   │   └── highlight.go             folding, stemming and snippet marks done in Go
│   ├── scim/                        SCIM 2.0 Users and Groups for a workspace, token management
│   ├── secrets/
│   │   └── secrets.go               AES-GCM sealing with data/secret.key, token minting and hashing
│   ├── server/
│   │   └── server.go                Build (wiring), Run, housekeeping, renderDocument, tile colours
│   ├── settings/
│   │   └── settings.go              typed instance settings table, validation, env fallback, snapshots
│   ├── site/                        published sites, custom domains, share-link pages, public files
│   ├── translation/
│   │   └── tm/                      translation memory, terms, TMX, TBX and XLIFF, checks, the sentence splitter
│   ├── tunnel/
│   │   └── tunnel.go                supervised cloudflared (quick or token), status routes, tunnel-aware middleware
│   ├── ops/
│   │   ├── backup.go                Backup (VACUUM INTO plus files, tar.gz) and Restore (staged, checked, swapped beside or in place)
│   │   ├── encrypt.go               Encrypt (plain to encrypted, or seal leftovers), ResetOwner
│   │   ├── doctor.go                Doctor checks and Print
│   │   ├── lock_unix.go, lock_other.go     the data-directory lock (flock with pid; a plain file elsewhere)
│   │   ├── flush_unix.go, flush_other.go   SIGUSR1 flush request from backup to a running server
│   │   └── owner_unix.go, owner_other.go   give files back to the data directory's owner; mount-point test
│   ├── static/
│   │   ├── static.go                embedded client: rendered document, cache headers, gzip, ETag, CSP
│   │   ├── offline.go               /offline.json: core and all built assets for the service worker
│   │   └── localize.go              index.html text and labels translated once per language
│   ├── soundin/                     what the computer plays and the microphone, 16 kHz mono (Linux, macOS)
│   ├── store/
│   │   ├── store.go                 SQLite writer connection plus reader pool, close with checkpoint
│   │   ├── tx.go                    Tx, Querier, ErrNotFound, NoRows, Bool
│   │   ├── migrate.go               numbered embedded migrations, one transaction each
│   │   ├── instance.go              instance id and last app version
│   │   └── migrations/
│   │       ├── 0001_instance.sql    instance key/value table
│   │       ├── 0002_accounts.sql    accounts, sessions, workspaces, tokens, invites, emergency, audit
│   │       ├── 0003_pages.sql       pages, favorites, page visits, tag colours, files
│   │       ├── 0004_docs.sql        document state, update log, references
│   │       ├── 0005_collections.sql databases, rows, views, form links
│   │       ├── 0006_search.sql      passages, the FTS5 table and its rank, index metadata
│   │       ├── 0007_sharing.sql     teamspaces, groups, page shares, share links, page invitations
│   │       ├── 0008_comments.sql    threads, comments, reactions
│   │       ├── 0009_suggestions.sql suggested edits
│   │       ├── 0010_inbox.sql       notifications, push subscriptions, notification preferences, reminders
│   │       ├── 0011_versions.sql    page history
│   │       ├── 0012_sites.sql       published sites, workspace publishing switch
│   │       ├── 0013_analytics.sql   page views, view privacy, workspace view history switch
│   │       ├── 0014_webhooks.sql    webhooks, deliveries, event cursors
│   │       └── 0015_scim.sql        SCIM tokens and provisioned users
│   ├── translation/                 jobs, target languages, segments, files, tasks, the worker client, routes, undo (tm/: memory, terms, checks, exchange files)
│   ├── unfurl/
│   │   └── unfurl.go                GET /api/unfurl: page title, description, site, image and icon
│   ├── webhook/                     signed webhooks and SIEM streams: audit cursor, deliveries, retries, management
│   └── workspace/
│       ├── workspace.go             workspaces, members, access, rules, proposals, emergency log
│       └── module.go                route table for /api/workspaces
└── tools/
    ├── oc_install (+ .bat)          Go side install: go mod download
    ├── boot_backend (+ .bat)        Go side dev boot: go run on 127.0.0.1:8750
    ├── notices/
    │   ├── main.go                  generates NOTICES.md from go list and web/node_modules
    │   └── go-LICENSE               the Go licence, used when the toolchain keeps none in GOROOT
    ├── wikicheck/
    │   └── main.go                  fails when the wiki names a variable, command, route or page that does not exist
    └── skillcheck/
        └── main.go                  fails when policy.json breaks its rules or a skill file's frontmatter or routing is wrong
```

---

## Table of contents

- [embed.go](#embed-go)
- [Makefile](#makefile)
- [form-md and tools scripts](#scripts)
- [cmd/form-md/main.go](#cmd-form-md-main-go)
- [internal/app/app.go](#internal-app-app-go)
- [internal/app/version.go](#internal-app-version-go)
- [internal/app/health.go](#internal-app-health-go)
- [internal/config/config.go](#internal-config-config-go)
- [internal/httpx/router.go](#internal-httpx-router-go)
- [internal/httpx/middleware.go](#internal-httpx-middleware-go)
- [internal/ids/ids.go](#internal-ids-ids-go)
- [internal/static/static.go](#internal-static-static-go)
- [internal/store/store.go](#internal-store-store-go)
- [internal/store/migrate.go](#internal-store-migrate-go)
- [internal/store/instance.go](#internal-store-instance-go)
- [tools/notices/main.go](#tools-notices-main-go)
- [internal/store/tx.go and 0002_accounts.sql](#internal-store-accounts)
- [internal/secrets/secrets.go](#internal-secrets-secrets-go)
- [internal/settings/settings.go](#internal-settings-settings-go)
- [internal/httpx/request.go and ratelimit.go](#internal-httpx-request-go)
- [internal/policy](#internal-policy)
- [internal/audit/audit.go](#internal-audit-audit-go)
- [internal/auth](#internal-auth)
- [internal/workspace](#internal-workspace)
- [internal/mail/mail.go](#internal-mail-mail-go)
- [internal/admin/admin.go](#internal-admin-admin-go)
- [internal/server/server.go](#internal-server-server-go)
- [Phase 2 formatting and comment moves](#phase-2-housekeeping)
- [v0.2.1: icons, fonts and the system font](#v021)
- [Phase 3: pages, files and live events](#p3)
- [Phase 4: documents](#p4)
- [Phase 6: search and editor completion](#p6)
- [Phase 7: collaboration, sharing and identity](#p7)
- [Phase 8: agents and AI](#p8)
- [Phase 9: automations, charts, buttons, templates, views](#p9)
- [Phase 10: import, export and API](#p10)

---

## embed.go {#embed-go}

### embed.go · dist embed
- refers-to: embed.go :: `dist`, `Dist`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

`go:embed` cannot reach a parent directory, so the embed sits at the module root and `cmd/form-md` imports it. `all:web/dist` needs at least one file to exist, so `web/dist/.gitkeep` is committed and the Vite build re-creates it after emptying the folder (see the frontend log). Without a client build the binary still compiles and serves the API with a 503 explainer on page routes. `Dist` panics only if the embed path is wrong, which is a build-time mistake, not a runtime condition.

---

## Makefile {#makefile}

### Makefile · targets
- refers-to: Makefile :: `build`, `release`, `check`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

`make build` installs client dependencies if missing, builds the client, regenerates `NOTICES.md` and links `bin/form-md` with `CGO_ENABLED=0 -trimpath` and the version stamped through `-ldflags`. `make release` cross-compiles linux and darwin on amd64 and arm64 plus windows amd64 into `release/` as `form-md_vX.Y.Z_<os>_<arch>` with a `SHA256SUMS` file. `make check` fails on unformatted Go, vet findings or client type errors. `VERSION` is one of the version sites the bump commit edits. The binary goes to `bin/` so it can never overwrite the root `form-md` boot script.

---

## form-md and tools scripts {#scripts}

### form-md · dev boot
- refers-to: form-md :: whole script; tools/boot_backend; web/boot_frontend
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Starts the Go server with `go run` on 127.0.0.1:8750 (data in `./data` unless `FORMMD_DATA` is set) and Vite on 127.0.0.1:5750, and stops both on exit. Open the Vite port while developing; it proxies the API to Go. The dev-rules script suite is adapted for a Go root module: the Go side's `oc_install` and `boot_backend` live in `tools/` because the repo root is the Go module, and the root scripts take the command name rather than the repo name because a script literally named `form.md` reads as Markdown.

### form-md · process cleanup
- refers-to: form-md :: `trap`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

When stopping a dev session from another shell, signal the exact PIDs. A pattern match on "form-md" also matches any shell whose command line mentions the repo, including the one doing the killing.

---

## cmd/form-md/main.go {#cmd-form-md-main-go}

### cmd/form-md/main.go · run and serve
- refers-to: cmd/form-md/main.go :: `run`, `serve`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Exit codes: 0 clean, 1 runtime failure (storage, bind, serve), 2 usage or configuration error. `main` calls `os.Exit` only after `run` returns, so deferred `Store.Close` (WAL checkpoint) always runs. The module list is the backend extension seam: a new domain package exposes `Module()` and gets one line here. `static.Module()` mounts `/` and so must stay the catch-all; ServeMux precedence makes registration order irrelevant.

---

## internal/app/app.go {#internal-app-app-go}

### internal/app/app.go · Run
- refers-to: internal/app/app.go :: `Run`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Listens before serving so a busy port fails immediately and the logged URL is the real bound address. No `WriteTimeout` on purpose: the sync socket and the SSE stream (Phases 3 and 4) are long-lived; per-handler deadlines go through `http.ResponseController` instead. `ReadHeaderTimeout` guards against slow-header clients. The 15 second shutdown grace fits inside a 20 second systemd stop window with time left for the WAL checkpoint in `Store.Close`.

---

## internal/app/version.go {#internal-app-version-go}

### internal/app/version.go · Version
- refers-to: internal/app/version.go :: `Version`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Release builds set it with `-ldflags "-X github.com/nodemode-ai/form.md/internal/app.Version=vX.Y.Z"` (see `Makefile`). The default in source is bumped with each release so `go run` and `go install` report a sensible version. It is one of the version sites the bump commit touches.

---

## internal/app/health.go {#internal-app-health-go}

### internal/app/health.go · GET /healthz
- refers-to: internal/app/health.go :: `health.Mount`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Answers 200 with `status`, `product`, `version`, `storage`. A storage ping failure answers 503 with `status: degraded` so load balancers and the client's status card see it. The ping goes through the reader pool, so it never waits behind a long write.

---

## internal/config/config.go {#internal-config-config-go}

### internal/config/config.go · Load
- refers-to: internal/config/config.go :: `Load`, `Vars`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

`Vars` is the single table of env variables; `form-md help` prints it, so docs and behaviour cannot drift. Setting only one of `FORMMD_TLS_CERT` and `FORMMD_TLS_KEY` is an error rather than a silent fallback to plain HTTP. The default address is loopback; installers and the container image set `0.0.0.0:8750` explicitly.

---

## internal/httpx/router.go {#internal-httpx-router-go}

### internal/httpx/router.go · /api/ catch-all
- refers-to: internal/httpx/router.go :: `NewRouter`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Unknown `/api/...` paths answer a JSON 404 instead of falling through to the SPA's `index.html`, so a typo in a client call fails loudly. Middleware order, outermost first: request id, panic recovery, access log, security headers.

---

## internal/httpx/middleware.go {#internal-httpx-middleware-go}

### internal/httpx/middleware.go · SecurityHeaders
- refers-to: internal/httpx/middleware.go :: `SecurityHeaders`, `apiCSP`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Every response starts with a deny-all CSP; the static handler replaces it with the document CSP on HTML responses only. HSTS is sent only when the request itself arrived over TLS, so a plain-HTTP dev server never pins a browser to HTTPS.

### internal/httpx/middleware.go · recorder
- refers-to: internal/httpx/middleware.go :: `recorder.Unwrap`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

`Unwrap` lets `http.ResponseController` reach the real writer for `Flush`, hijack and deadlines. The SSE stream and the sync socket depend on it; do not remove it.

### internal/httpx/middleware.go · Recover
- refers-to: internal/httpx/middleware.go :: `Recover`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

`http.ErrAbortHandler` is re-panicked because it is the standard library's own signal to abort a response silently.

---

## internal/ids/ids.go {#internal-ids-ids-go}

### internal/ids/ids.go · New
- refers-to: internal/ids/ids.go :: `New`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

16 random bytes as unpadded lowercase base32: 26 characters, URL-safe, case-insensitive. Used for every primary key the server generates.

---

## internal/static/static.go {#internal-static-static-go}

### internal/static/static.go · buildCSP
- refers-to: internal/static/static.go :: `buildCSP`, `inlineScript`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

The document CSP allows inline scripts only by SHA-256 hash, computed at startup from the built `index.html`. The pattern matches `<script>` tags with no attributes, which is how the pre-paint theme boot is written. Adding attributes to that tag, or a second inline script, needs this pattern checked or the script is blocked.

### internal/static/static.go · New
- refers-to: internal/static/static.go :: `New`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Text assets over 512 bytes are gzip-compressed once at startup and kept in memory, which replaced a build-time compression plugin (plan revision v0.1.0). Files under `assets/` carry content hashes from Vite and are cached for a year as immutable; everything else, including `index.html`, is `no-cache` with an ETag, so a new release is picked up on the next load. Dotfiles (the `.gitkeep`) are skipped.

### internal/static/static.go · ServeHTTP
- refers-to: internal/static/static.go :: `Handler.ServeHTTP`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Order: method check, exact file match, then any path with an extension that did not match answers 404 (a missing asset must never receive `index.html`), then the SPA document for everything else. Without a client build, page routes answer 503 with a hint naming `make build` and the Vite dev port.

### internal/static/static.go · removed itoa helper
- refers-to: internal/static/static.go :: `serve` (Content-Length)
- kind: removed-code
- logged: v0.1.0 · 2026-10-07

```go
func itoa(n int) string {
	return strings.TrimSpace(strings.Replace(string(rune('0'+0)), "0", "", 1)) + formatInt(n)
}
```

A hand-rolled integer formatter written and removed in the same turn before the first commit; replaced by `strconv.Itoa`.

---

## internal/store/store.go {#internal-store-store-go}

### internal/store/store.go · Open
- refers-to: internal/store/store.go :: `Open`, `dsn`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

One writer connection (`MaxOpenConns 1`, `_txlock=immediate`) and a separate `query_only` reader pool sized to the CPU count (2 to 8). Writes queue on the single writer; reads never wait behind them. This removes the single-shared-connection deadlock class found in the reference study. The DSN deliberately has no `file:` prefix: modernc then strips its own parameters and passes the bare path to SQLite, so paths with spaces need no URI escaping. WAL is set on the writer only; readers inherit it from the file.

### internal/store/store.go · transaction reads
- refers-to: internal/store/store.go :: `Store.R`, `Store.W`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

Inside a write transaction, read through the transaction, never through `R`: the reader pool cannot see uncommitted writes and a read-modify-write split across the two would race.

### internal/store/store.go · Close
- refers-to: internal/store/store.go :: `Close`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Closes readers first, then runs `wal_checkpoint(TRUNCATE)` on the writer so the data directory holds a single self-contained `.db` file after a clean stop (verified: no `-wal` or `-shm` left behind).

### internal/store/store.go · file permissions
- refers-to: internal/store/store.go :: `Open`
- kind: todo
- logged: v0.1.0 · 2026-10-07

The data directory is created 0700, but SQLite creates the database file with the process umask (0644 observed). The directory already blocks other users; tighten the file itself to 0600 during Phase 10 hardening.

---

## internal/store/migrate.go {#internal-store-migrate-go}

### internal/store/migrate.go · migrate
- refers-to: internal/store/migrate.go :: `loadMigrations`, `migrate`, `apply`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Migrations are `NNNN_name.sql` files embedded in the binary, applied in version order, each in its own transaction together with its `schema_migrations` row, so a failed migration leaves nothing half-applied. Duplicate version numbers fail startup. Tables are `STRICT`, timestamps are integer Unix milliseconds (`NowMS`). Never edit an applied migration; add the next number.

---

## internal/store/instance.go {#internal-store-instance-go}

### internal/store/instance.go · Bootstrap
- refers-to: internal/store/instance.go :: `Bootstrap`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Creates the instance id once and records the version that last started against this database, for future upgrade checks. Verified stable across restarts.

---

## tools/notices/main.go {#tools-notices-main-go}

### tools/notices/main.go · main
- refers-to: tools/notices/main.go :: `main`, `goModules`, `webPackages`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Generates `NOTICES.md` from the modules actually linked into `./cmd/form-md` (`go list -deps`), the Go standard library licence, and the runtime `dependencies` of `web/package.json` plus Vite (its runtime helpers ship in the bundle). Development-only packages are excluded because they never ship. The file is generated output, rewritten whole by design, like a lockfile; regenerate it whenever dependencies change (`make notices`). It exits non-zero when a licence file is missing so a release cannot ship an incomplete notice.

### tools/notices/main.go · the Go licence without a GOROOT copy
- refers-to: tools/notices/main.go :: `stdlib`, `goLicense`; tools/notices/go-LICENSE
- kind: explainer
- kind: warning-context
- logged: v0.42.1 · 2026-10-20

`./build_app` failed on macOS with Homebrew Go 1.27.2: `open /opt/homebrew/Cellar/go/1.27.2/libexec/LICENSE: no such file or directory`. The Go licence is not guaranteed to sit in GOROOT (a Homebrew keg can keep it at the keg root, one level above `libexec`), and `runtime.GOROOT()` is deprecated. `stdlib` now asks `go env GOROOT`, tries `GOROOT/LICENSE` then `GOROOT/../LICENSE`, accepts a file only when it names The Go Authors (so an unrelated licence one level up is never picked), and otherwise uses `go-LICENSE`, the go1.26.9 licence embedded beside the tool. That text is byte-identical to the one `NOTICES.md` already carried, so the generated file does not change. The Go licence has been the same BSD-3-Clause text for years; if Go ever changes it, refresh `go-LICENSE` from a release's `LICENSE`.

---

## internal/store/tx.go and 0002_accounts.sql {#internal-store-accounts}

### internal/store/tx.go · Tx and Querier
- refers-to: internal/store/tx.go :: `Store.Tx`, `Querier`, `NoRows`, `Bool`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`Tx` opens one write transaction on the writer connection (immediate lock, see `store.go`) and commits only when the function returns nil. `Querier` is the shared surface of `*sql.DB` and `*sql.Tx`, so helpers such as `audit.Log.Record` and `Gate` lookups run either standalone or inside a caller's transaction. `NoRows` turns `sql.ErrNoRows` into `store.ErrNotFound`, which handlers answer as 404. `Bool` converts to the 0/1 integers STRICT tables store.

### internal/store/migrations/0002_accounts.sql · schema decisions
- refers-to: internal/store/migrations/0002_accounts.sql :: `users`, `sessions`, `api_tokens`, `break_glass`, `audit_log`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Exactly one owner is enforced by the partial unique index `users_single_owner`, not by application code. `password_hash` starting with `!` marks an SSO-only account: there is no password, and `VerifyLogin` sends it down the dummy-hash path so timing does not reveal it. `totp_last_step` is the replay guard: a code whose time step is not newer than the last accepted one is refused. Sessions, API tokens and invitations store only SHA-256 hashes of their secrets; `api_tokens.prefix` keeps the first characters for display. A token with `all_workspaces = 0` reaches only the rows in `api_token_workspaces`; an empty list means nothing. `break_glass.revoked_at` is 0 while a grant may run; expiry is `expires_at`. Workspace rules proposals live on the workspace row (`rules_proposal`, `_by`, `_at`), one at a time.

---

## internal/secrets/secrets.go {#internal-secrets-secrets-go}

### internal/secrets/secrets.go · Box
- refers-to: internal/secrets/secrets.go :: `Open`, `Box.Seal`, `Box.Unseal`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

The key is 32 random bytes in `data/secret.key`, created 0600 on first start. Sealed values are `v1:` plus base64 of nonce and ciphertext; the version prefix leaves room for key rotation. Losing or replacing the key file makes every sealed setting unreadable (they read back as empty and must be entered again), so backups must include it alongside the database. Phase 10 backup and restore carry both.

### internal/secrets/secrets.go · Token, Hash, Equal
- refers-to: internal/secrets/secrets.go :: `Token`, `Hash`, `Equal`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`Token(prefix, n)` returns the prefix plus n random bytes in URL-safe base64 (API tokens use `fmd_`). `Hash` is hex SHA-256, used for every stored secret lookup; plain SHA-256 is right here because the inputs are high-entropy random tokens, not passwords. `Equal` compares in constant time.

---

## internal/settings/settings.go {#internal-settings-settings-go}

### internal/settings/settings.go · Defs and precedence
- refers-to: internal/settings/settings.go :: `Defs`, `Service.Get`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

`Defs` is the one table of instance settings, so the admin API, validation and defaults cannot drift. A value saved in the database wins, then the listed environment variable (only where the reference had one: `FORMMD_TRASH_DAYS`, `FORMMD_UPDATE_CHECK`), then the default. Secrets are sealed with `secrets.Box`. `workspaces.member_create` (default true) was added in v0.2.0 for parity with the reference's "users may create their own workspaces".

### internal/settings/settings.go · secrets in snapshots and writes
- refers-to: internal/settings/settings.go :: `SecretSet`, `Snapshot`, `Set`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

`Snapshot` never returns a secret: a stored one reads as the sentinel `SecretSet` (`"\x00set"`), an unset one as empty. `Set` skips a secret whose incoming value is the sentinel (unchanged) and stores an empty string to clear it. The admin client relies on exactly this: it sends the sentinel back for untouched secret fields and an empty value only after "Remove".

---

## internal/httpx/request.go and ratelimit.go {#internal-httpx-request-go}

### internal/httpx/request.go · APIError and Problem
- refers-to: internal/httpx/request.go :: `APIError`, `Fail`, `APIError.With`, `Problem`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Handlers return errors; `Problem` writes an `APIError` as `{"error":{"code","message","data"}}` with its status, maps `store.ErrNotFound` to 404, and logs anything else as a 500 without leaking it. Codes are stable identifiers the client translates (`web/src/ui/errors.ts`); messages are English fallbacks. `With` attaches data, for example the offending settings key.

### internal/httpx/request.go · Decode
- refers-to: internal/httpx/request.go :: `Decode`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Bodies are capped at 8 MiB and unknown fields are refused, so a misspelt field fails loudly instead of being ignored. An empty body decodes as the zero value.

### internal/httpx/ratelimit.go · Limiter
- refers-to: internal/httpx/ratelimit.go :: `Limiter.Allow`, `Exhausted`, `Spend`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Token buckets per key, in memory. `Exhausted` checks without consuming and `Spend` consumes after the fact, so the bad-token limiter is fed only by failures and a valid agent is never slowed by its own traffic. Full buckets are swept at most once a minute, which bounds memory to the keys active in the last minute or so. Sign-in uses 30 per minute with a burst of 10 per address; bad tokens 60 per minute with a burst of 20.

---

## internal/policy {#internal-policy}

### internal/policy/principal.go · Principal
- refers-to: internal/policy/principal.go :: `Principal`, `Reaches`, `CanWrite`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

The reference's best idea in this area, kept: every credential resolves to one shape carrying the person's instance role, the credential kind (session, token, oauth), scope and an optional workspace list. A credential can only narrow the person behind it: `Reaches` checks the list, `CanWrite` the scope. `AgentName` and `AgentRun` stay empty until the agent surfaces fill them in Phase 8 (from the MCP client's own description of itself); they are labels for the activity log and presence, never permissions.

### internal/policy/gate.go · Gate.Workspace
- refers-to: internal/policy/gate.go :: `Gate.Workspace`, `AgentAllowed`, `ErrHidden`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Order: the credential must reach the workspace, then a membership gives the role; without one, the owner's running emergency grant gives a read-only viewer access marked `BreakGlass`; then the workspace agent policy applies to non-session credentials (open: any; strict: OAuth only; closed: none). Every refusal is `ErrHidden`, answered as 404, so a workspace's existence is not revealed.

---

## internal/audit/audit.go {#internal-audit-audit-go}

### internal/audit/audit.go · Record
- refers-to: internal/audit/audit.go :: `Log.Record`, `Entry`, `Change`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Pass the open transaction as the querier so the entry commits or rolls back with the change it describes; nil writes through the writer connection. The actor kind defaults from the principal (human for sessions, agent for tokens and OAuth). Retention (`audit.retention_days`) is enforced by the Phase 7 activity log sweep.

---

## internal/auth {#internal-auth}

### internal/auth/password.go · argon2id
- refers-to: internal/auth/password.go :: `HashPassword`, `VerifyPassword`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

argon2id with m=64 MiB, t=1, p=4 and a semaphore of 4 concurrent hashes, so a burst of sign-ins cannot exhaust memory. An empty stored hash verifies against a fixed dummy hash, giving unknown accounts the same timing as real ones. Parameters are stored in each hash, so they can be raised later without breaking old hashes.

### internal/auth/totp.go · CheckTOTP
- refers-to: internal/auth/totp.go :: `CheckTOTP`, `totpSkew`, `NewRecoveryCodes`, `QRSVG`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Accepts the current 30-second step and one on either side, and only a step newer than the last accepted one, so a code cannot be replayed. Recovery codes are ten `xxxxx-xxxxx` codes stored hashed and deleted on use; input is normalised (case, spaces, missing dash). The QR code is rendered on the server as SVG with rsc.io/qr, so the secret never goes to a third-party service.

### internal/auth/service.go · Middleware
- refers-to: internal/auth/service.go :: `Middleware`, `originOK`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Resolves a bearer token first, then the session cookie, into a `Principal` on the request context. Unsafe methods without a bearer token need an `Origin` matching the request origin or the configured public address; a missing `Origin` is allowed because browsers always send it on cross-site writes, and the cookie is SameSite=Lax as a second line. Read-only tokens are refused on unsafe methods everywhere except `/mcp`, whose JSON-RPC calls are checked per tool in Phase 8.

### internal/auth/service.go · RevokeCredentials
- refers-to: internal/auth/service.go :: `RevokeCredentials`, `OnRevoke`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Deletes sessions (optionally keeping one) and API tokens, then calls the `OnRevoke` hooks so later phases can drop OAuth grants, calendar feeds and open sockets for the account. Used by password changes, deactivation, ownership hand-over and admin password resets.

### internal/auth/users.go · VerifyLogin
- refers-to: internal/auth/users.go :: `VerifyLogin`, `checkSecondFactor`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Wrong email and wrong password give the same `bad_credentials` error. A correct password on an account with two-factor and no code answers `totp_required` (401), which the sign-in screen turns into the code step. Deactivated accounts answer `account_disabled` only after a correct password.

### internal/auth/users.go · CreateAccount
- refers-to: internal/auth/users.go :: `CreateAccount`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Validates and creates an account inside the caller's transaction on behalf of an admin. The admin vouches for the address, so it counts as verified; that matters later for SSO email matching. (Moved here from a source comment.)

### internal/auth/oidc.go · sign-in flow
- refers-to: internal/auth/oidc.go :: `handleSSOStart`, `handleSSOCallback`, `verifyIDToken`, `ssoAccount`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Start hops to the public address first when one is set, so the state cookie lands on the host the provider will return to. State, nonce and the PKCE verifier travel in one sealed cookie scoped to `/api/auth/sso`. The ID token is verified against the issuer's published keys (RS256 or ES256), issuer (Microsoft's multi-tenant issuer is matched with the token's `tid`), audience, expiry and nonce. An existing identity link signs in; otherwise an account with the same email is linked only if both sides are verified (Microsoft uses `xms_edov`), else sign-up policy decides. Failures return to `/login?sso_error=<code>`.

### internal/auth/oidc.go · SSOProviders
- refers-to: internal/auth/oidc.go :: `SSOProviders`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Lists configured providers in display order (Google, Microsoft, other OIDC). It is the single source for the policy endpoint, the document's `data-sso` attribute and the boot block; a provider counts as configured only when it has everything sign-in needs (the generic one needs an issuer). Replaces `server.ssoNames` (see removed code below). (Moved here from a source comment.)

### internal/auth/invites.go · invitations
- refers-to: internal/auth/invites.go :: `handleCreateInvite`, `handleAcceptInvite`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Only admins of a shared workspace invite. The link is always returned (and copied by the client) whether or not mail is set up; when mail is on and an email was given, it is also sent. Acceptance paths: signed in (joins as that account, unless the invite is bound to another email), existing account (password plus second factor), or a new account. An invite bound to an email marks that account's email verified, because only its recipient could have used it. Each invite works once and expires after 14 days.

---

## internal/workspace {#internal-workspace}

### internal/workspace/workspace.go · Provision and personal spaces
- refers-to: internal/workspace/workspace.go :: `Provision`, `JoinInvite`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Every account gets a workspace named "Personal" with `personal = 1`; the owner also gets "Team". Workspaces with `auto_join` are joined as member at account creation. Personal spaces never take other members, cannot be deleted on their own (they go with the account) and are never reachable by emergency access.

### internal/workspace/workspace.go · SetCreatePolicy and MayCreate
- refers-to: internal/workspace/workspace.go :: `SetCreatePolicy`, `MayCreate`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Decides who may create shared workspaces; without a policy, everyone may. The server sets it to "admins, or anyone while `workspaces.member_create` is on", and `MayCreate` feeds `can_create_workspaces` in `/api/me` so the client hides the action. (Moved here from source comments.)

### internal/workspace/workspace.go · SetAccess
- refers-to: internal/workspace/workspace.go :: `SetAccess`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Grants, changes or, with an empty role, removes a membership on behalf of an instance admin, inside the caller's transaction. The last-admin guard still holds and personal spaces are never touched. Returns the role held before, empty when there was none, so the caller audits only real changes. (Moved here from a source comment.)

### internal/workspace/workspace.go · Emergency, EmergencyLog, EndEmergency
- refers-to: internal/workspace/workspace.go :: `Emergency`, `EmergencyLog`, `EndEmergency`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`Emergency` is one emergency read grant the instance owner took on a workspace. `EmergencyLog` lists every grant on a workspace, newest first, capped at 200, for its admins. `EndEmergency` lets a workspace admin end a running grant early and audits it. Parity with the reference's per-workspace emergency access log. (Moved here from source comments.)

---

## internal/mail/mail.go {#internal-mail-mail-go}

### internal/mail/mail.go · Mailer
- refers-to: internal/mail/mail.go :: `Mailer.Send`, `Register`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Reads settings on every send, so changes apply without a restart. `mail.mode` picks SMTP or a registered OAuth sender; `Register` is the seam for the Gmail and Microsoft Graph senders in Phase 10. Messages are plain text, quoted-printable encoded, with a generated Message-ID and Date.

---

## internal/admin/admin.go {#internal-admin-admin-go}

### internal/admin/admin.go · who may do what
- refers-to: internal/admin/admin.go :: `target`, `updateUser`, `createUser`, `setAccess`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Admins list users, create members, deactivate and reactivate members, and set anyone's access to shared workspaces except their own (an admin cannot grant themselves a way in; the owner has emergency access for that). Only the owner changes instance roles, creates admins, changes another admin, resets second factors, sets passwords, deletes accounts, hands over ownership, takes emergency access and handles stranded workspaces. `target` refuses acting on yourself and on the owner.

### internal/admin/admin.go · deletion plan
- refers-to: internal/admin/admin.go :: `deletionPlan`, `deleteUser`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

The plan is computed before anything is deleted and shown to the owner: the personal space is purged, each shared workspace where the person was the last admin gets its longest-standing member promoted (members before viewers), and a workspace left with nobody goes to the owner. Deletion re-computes the plan inside the transaction so it cannot act on a stale one. `OnUserDelete` hooks let later phases clean up their own rows.

---

## internal/server/server.go {#internal-server-server-go}

### internal/server/server.go · renderDocument contract
- refers-to: internal/server/server.go :: `renderDocument`, `authAttrs`, `currentWorkspace`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

The rendered document is a contract with the client. Attributes: `data-auth` (setup, signed-out, signup, invite, app), `data-sso` (space-separated provider ids) and `data-signup` (open or closed). Slots: instance-name, user-name, user-initials, user-color, ws-name, ws-initial, ws-color. Boot block: `setup`, `sso`, `signup`, `instance_name`, `me`, `workspace_id`. The current workspace is the `formmd_ws` cookie when it names a workspace in the list, else the first shared one, else the first; `pickWorkspace` in `web/src/engine/index.ts` must choose the same, or the first frame shows one workspace and the next another. Signed-in visits to `/login` or `/signup` redirect to `/`; any path redirects to `/` while setup is pending.

### internal/server/server.go · TileColor
- refers-to: internal/server/server.go :: `TileColor`, `Initials`, `firstInitial`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

Hash `h = h*31 + rune` over the name, modulo the ten palette colours in order. `tileColor` in `web/src/ui/avatar.ts` is the same function with unsigned 32-bit wrap; change both together or tiles change colour after the first paint. Initials and the first initial are rune-safe.

### internal/server/server.go · removed ssoNames
- refers-to: internal/server/server.go :: `authAttrs`, `renderDocument`
- kind: removed-code
- logged: v0.2.0 · 2026-10-07

```go
func (s *Server) ssoNames() []map[string]string {
	out := []map[string]string{}
	names := map[string]string{"google": "Google", "microsoft": "Microsoft", "oidc": s.Settings.Get("sso.oidc.name")}
	for _, id := range []string{"google", "microsoft", "oidc"} {
		if s.Settings.Has("sso." + id + ".client_id") {
			n := names[id]
			if n == "" {
				n = "Single sign-on"
			}
			out = append(out, map[string]string{"id": id, "name": n})
		}
	}
	return out
}
```

Removed before the first commit. It duplicated `auth.SSOProviders` with a weaker test (client id only), so a provider missing its secret or issuer showed a button that could not work. `authAttrs` built `data-sso` the same way and now uses `SSOProviders` too.

### internal/server/server.go · housekeeping
- refers-to: internal/server/server.go :: `housekeeping`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Every 30 minutes: expired sessions are swept and invitations unused 30 days past expiry are deleted. Later phases add the trash purge and the activity log retention here.

### cmd/form-md/main.go · embedded time zones
- refers-to: cmd/form-md/main.go :: import `time/tzdata`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Time zone preferences are validated with `time.LoadLocation`, which needs zoneinfo. Container images and minimal hosts often have none, so the binary embeds the database (about 450 KB) to stay self-contained.

### internal/static/static.go · Document and RenderIndex
- refers-to: internal/static/static.go :: `Document`, `RenderIndex`, `serveDocument`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`index.html` is a template with three hooks: `data-auth="pending"` on the html tag becomes the sorted `data-*` attributes, `<!--slot:key-->` comments become escaped text, and the `<script type="application/json" id="boot">null</script>` placeholder becomes the boot JSON. `json.Marshal` escapes `<`, `>` and `&` as `<`, `>` and `&` by default, so no value can close the script tag; keep `encoding/json` with HTML escaping on for this. The renderer may also return a redirect. Rendered documents are `Cache-Control: no-store` because they carry the account. The boot block has a `type` attribute, so the inline-script CSP hash pattern (attribute-less scripts only) does not see it, and it is never executed.

---

## Phase 2 formatting and comment moves {#phase-2-housekeeping}

### gofmt alignment fixes
- refers-to: internal/auth/oidc.go :: `b64`; internal/mail/mail.go :: `Mailer`; internal/workspace/workspace.go :: `Rules`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Three whitespace-only corrections found by `gofmt -l` before the first Phase 2 commit: a one-line function body split onto its own lines, and struct field alignment after a field was removed from `Rules` and from `Mailer`. No behaviour change.

### doc comments moved out of source
- refers-to: internal/auth/users.go :: `CreateAccount`; internal/auth/oidc.go :: `SSOProviders`; internal/workspace/workspace.go :: `SetCreatePolicy`, `MayCreate`, `SetAccess`, `Emergency`, `EmergencyLog`, `EndEmergency`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

These functions were briefly written with Go doc comments; the text now lives in the entries above and the source is comment-free again.

### internal/static/static.go · removed no-op boot escape
- refers-to: internal/static/static.go :: `RenderIndex`
- kind: removed-code
- logged: v0.2.0 · 2026-10-07

```go
boot = bytes.ReplaceAll(boot, []byte("<"), []byte(`<`))
```

Replaced `<` with itself, so it did nothing; the escaping it meant to do is already done by `json.Marshal` (see the Document and RenderIndex entry). Removed in the Phase 2 review, after the wiring commit.

### cmd/form-md/main.go · usage lists setting defaults
- refers-to: cmd/form-md/main.go :: `usage`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

After the start-up variables, `help` lists every instance setting that has an environment default (from `settings.Defs`), so the README table and the binary agree. These variables only supply defaults; a value saved in Instance settings wins.

---

## v0.2.1: icons, fonts and the system font {#v021}

### internal/icon/icon.go · Valid
- refers-to: internal/icon/icon.go :: `Valid`, `pattern`
- kind: rationale
- logged: v0.2.1 · 2026-10-07

Your rule from open question 7: zero emojis. An icon value is empty (the default glyph), `i:<name>` or `i:<name>:<colour>` from the form.md icon set (lowercase words joined by hyphens, colour from the ten palette names), or `f:<id>` for an uploaded image (a 26-character id from `internal/ids`). Nothing else is stored, so no emoji or other free text can become an icon through the API, an agent or an import. Workspaces use it now (`cleanIcon`); pages use it in Phase 3. The Phase 9 importers map an emoji icon from another tool to the default icon rather than storing it.

### internal/workspace/workspace.go · removed icon length check
- refers-to: internal/workspace/workspace.go :: `cleanIcon`
- kind: removed-code
- logged: v0.2.1 · 2026-10-07

```go
if utf8.RuneCountInString(raw) > 200 {
	return "", httpx.Fail(http.StatusBadRequest, "bad_icon", "icon value too long")
}
return strings.TrimSpace(raw), nil
```

Accepted any text up to 200 characters, emoji included. Replaced by `icon.Valid`.

### internal/server/server.go · data-font
- refers-to: internal/server/server.go :: `renderDocument` (signed-in branch)
- kind: explainer
- logged: v0.2.1 · 2026-10-07

When the signed-in person chose the system font, the document carries `data-font="system"`, which the tokens file turns into the system font stacks before first paint. Absent attribute means Inter and JetBrains Mono.

### internal/static/static.go · fontPreload
- refers-to: internal/static/static.go :: `fontPreload`, `RenderIndex`
- kind: warning-context
- logged: v0.2.1 · 2026-10-07

For a document rendered with `data-font="system"`, every `<link rel="preload" ... as="font" ...>` is removed, so people on the system font never download Inter. The pattern needs `rel="preload"` first and `as="font"` later in the same tag, which is how `web/index.html` writes it and how Vite keeps it after hashing the file name. Reorder those attributes and the preload stays for everyone (wasted bytes, not a visible fault).

### tools/notices/main.go · fonts and OFL
- refers-to: tools/notices/main.go :: `fontFiles`, `fonts`, `classify`
- kind: explainer
- logged: v0.2.1 · 2026-10-07

The font files are not a Go module or an npm dependency (they were copied from `@fontsource-variable/inter` and `@fontsource-variable/jetbrains-mono` 5.3.0 into `web/src/fonts/` with their licence texts), so `fontFiles` lists them by hand: update the version there when the files are refreshed. The OFL check comes first in `classify` because the OFL's permission paragraph also starts with "Permission is hereby granted, free of charge", which the MIT check matched.

---

## Phase 3: pages, files and live events {#p3}

### internal/order/order.go · key shape
- refers-to: internal/order/order.go :: `Between`, `midpoint`, `After`, `Before`, `Valid`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Sibling order is a base62 string compared bytewise. `Between(a, b)` returns a key strictly between, with `""` meaning open on that side. A key never ends in `0`, so there is always room below it, and nothing is ever renumbered: a reorder writes one row. When two neighbours are adjacent digits the result grows by one character; repeated inserts at the same spot lengthen keys slowly (about one character per 30 inserts), which is fine for sidebars. The client has a port in `web/src/engine/order.ts` for optimistic placement only; the server always computes the stored key from `before_id`/`after_id`.

### internal/store/migrations/0003_pages.sql · schema notes
- refers-to: internal/store/migrations/0003_pages.sql
- kind: rationale
- logged: v0.3.0 · 2026-10-07

`trashed_at` is 0 for live pages (not NULL) so live lookups use plain equality on the index. `trash_batch` groups a subtree trashed together; restore brings back exactly that batch, never descendants trashed earlier on their own. `parent_id` cascades, so deleting a batch root deletes its whole subtree. `files.page_id` is set null when a page goes, so an attachment survives as an orphan until the sweep. `tag_colors.tag` is NOCASE so `Plan` and `plan` share a colour. `page_visits` keeps one row per user and page, updated in place.

### internal/page/page.go · private pages
- refers-to: internal/page/page.go :: `privateOwner`, `check`; internal/page/tree.go :: `visibleIn`
- kind: rationale
- logged: v0.3.0 · 2026-10-07

A private page and everything under it is readable by its owner only. `privateOwner` walks the ancestor chain: no private ancestor gives `""`, one owner gives that owner, two different owners give `"-"`, which matches nobody. Private pages stay hidden from workspace admins and from emergency access too; that is stricter than the reference on purpose. Personal spaces are private as a whole, so setting a page there to private is refused as pointless. Every unreadable page answers 404 like a missing one.

### internal/page/write.go · Move and moveAcross
- refers-to: internal/page/write.go :: `Move`, `moveAcross`, `republish`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

A same-workspace move checks for cycles with a recursive query and republishes the subtree when its privacy owner changed: everyone but the new owner gets `page_removed`, then each page is emitted with its own owner (never the root's, which would leak a deeper private page). A move to another workspace needs write access on both sides, takes the whole subtree and its files along, and is refused with `hidden_subpages` when the subtree holds someone else's private page: moving it would hand that page to a workspace where its owner may not be. Audit records `page.move_out` in the source and `page.move_in` in the target.

### internal/page/write.go · Duplicate
- refers-to: internal/page/write.go :: `Duplicate`, `DuplicateInput`; internal/page/page.go :: `OnDuplicate`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Copies only what the caller can see, beside the original. The copy's root is titled from the request (the client sends a translated "Copy of …") or "Copy of " plus the title, cut to 500 characters. Copies are never templates; the copier owns them. Phase 4 registers a copier through `OnDuplicate` to copy document content inside the same transaction.

### internal/page/write.go · TrashPage, Restore, Purge
- refers-to: internal/page/write.go :: `TrashPage`, `Restore`, `DeleteForever`, `EmptyTrash`, `Purge`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Trashing stamps the live subtree (including pages the caller cannot see, as the reference does) with one batch id. Restore clears that batch only and moves the page to the top level when its parent is no longer live. Restoring a page from the middle of a batch is allowed. Delete forever and empty trash delete batch roots and let the cascade take the rest. `Purge` runs from housekeeping every 30 minutes, deletes batch roots older than `trash.days` (0 disables) and audits each as `system`.

### internal/page/extras.go · favorites
- refers-to: internal/page/extras.go :: `SetFavorite`, `FavoriteInput`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

`PUT /api/favorites/{id}` with no body adds at the end and is a no-op for an existing favorite; `after_id` places it after another favorite, `top` places it first. Favorites span workspaces and list only pages the caller can still read. Changes publish a `user` event so the person's other tabs follow.

### internal/files/files.go · uploads
- refers-to: internal/files/files.go :: `Upload`, `store`, `authorize`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

The multipart form must send its text fields before the file part, since the body is streamed and never buffered. The limit comes from `files.max_upload_mb` on every request. The type is sniffed from content, not trusted from the client. Covers, icons and pictures must be PNG, JPEG, GIF or WebP; SVG is accepted for icons and workspace pictures only, and every file is served with a sandboxing CSP and `nosniff`, so a script inside an SVG never runs. Avatars belong to their uploader and to no workspace.

### internal/files/files.go · serving and sweep
- refers-to: internal/files/files.go :: `Serve`, `Sweep`, `Owned`, `InWorkspace`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

`/files/{id}` checks read access to the page, else the workspace, else (avatars) any signed-in account. The id is the ETag and the content never changes, so the cache is private and immutable. The sweep deletes rows nothing points at after a day (page gone, avatar or workspace picture replaced) and then files on disk with no row after an hour; it is the only place a deleted workspace's files leave the disk.

### internal/events/events.go · delivery and replay
- refers-to: internal/events/events.go :: `Hub`, `publish`, `audience`, `subscribe`, `Handler`
- kind: rationale
- logged: v0.3.0 · 2026-10-07

Every event gets a sequence number and goes into a ring of 2048. A client resumes with `Last-Event-ID` (or `?after=`); a cursor still inside the ring is replayed, one older or newer than the server's counter (after a restart) gets `reset: true` in the hello so the client refetches. Workspace events reach members and active emergency holders whose credential reaches the workspace and passes its agent policy; private page events reach their owner only; `Except` skips one user (the new owner during a republish). A subscriber whose queue of 128 fills up is dropped and reconnects with its cursor, rather than slowing everyone. A ping every 20 seconds keeps proxies and the client watchdog satisfied. Revoking a user's credentials closes their streams; shutdown closes all of them so a graceful stop does not wait out its grace period.

### internal/server/server.go · boot document
- refers-to: internal/server/server.go :: `renderDocument`, `landing`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

The signed-in document carries the event cursor (taken before any data is read, so replay may repeat an event but never miss one), the current workspace's tree, tags and the person's favorites, and for `/p/{id}` the page with its path. A page link selects the page's own workspace. `/` redirects to the last page visited in the workspace, else its first top-level page, so the first paint is never an empty home that the client would then replace. `data-route` and the tile and avatar kinds are attributes so CSS shows the right view and hides placeholder letters before the client runs.

### internal/app/app.go · Stopper
- refers-to: internal/app/app.go :: `Stopper`, `Run`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

A module that implements `Stop()` is registered with `RegisterOnShutdown`. Only the events module does today.

### internal/workspace · notices
- refers-to: internal/workspace/workspace.go :: `Notifier`, `Changed`, `MemberIDs`; internal/workspace/module.go; internal/admin/admin.go
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Handlers call `Changed` after a successful write: settings, rules and members notify the workspace; added, removed and regraded people, members of a deleted workspace, and the owner after an emergency grant or its end get a `user` notice so their workspace list refreshes. Member ids of a workspace about to be deleted are read before the delete.

---

## Phase 4: documents {#p4}

### internal/doc · why the server owns the CRDT
- refers-to: internal/doc/room.go; internal/doc/service.go :: `Write`
- kind: rationale
- logged: v0.4.0 · 2026-10-08

Every update a browser sends is applied to the room's own ygo document before it is stored or relayed, so the server can read, render, export and edit any page without a browser open. Server-side writes (`Write`, later agents and imports) are ordinary CRDT transactions with an origin, broadcast like a person's typing: nothing is reset, nobody reloads, and concurrent typing survives. This is the decisive difference from the reference, whose server stores bytes it cannot read.

### internal/doc/room.go · persistence and compaction
- refers-to: internal/doc/room.go :: `onUpdate`, `flush`, `loadRoom`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

`onUpdate` runs inside the room lock (ygo calls it at the end of each transaction), relays the update to every other subscriber, queues it, and arms a 300 ms flush timer. `flush` takes the queue under the lock, numbers it, and when 400 updates or 1 MiB have piled up since the last snapshot it encodes the full state in the same critical section, so the snapshot covers exactly the rows it replaces; the database writes happen outside the room lock under `persistMu`. A failed flush puts its batch back in front of the queue. A foreign-key failure means the page was deleted and the batch is dropped. A room whose fragment is empty gets one paragraph from the server at load, so two editors opening a new page never each create a first paragraph. Empty V1 updates are two bytes and are ignored.

### internal/doc/conn.go · the socket protocol
- refers-to: internal/doc/conn.go :: `frame`, `handle`, `open`, `syncMessage`; web/src/engine/doc/sync.ts
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

Every frame is a varuint kind, then for kinds 0 (y-protocols sync), 1 (awareness) and 3 (query awareness) a varstring page id and the raw payload; kind 2 is a JSON control message (`open`, `close`, `ping` from the client; `opened` with generation and write flag, `denied`, `refused`, `closed`, `error`, `ping` from the server). On `open` the server sends `opened`, its step 1 and the awareness snapshot under the room lock so later broadcasts cannot overtake them. The client side in `sync.ts` and `docs.ts` must agree byte for byte. Close codes: 4001 signed out (the client does not reconnect), 4002 fell behind, 4003 server stopping.

### internal/doc/conn.go · permission checks on a long-lived socket
- refers-to: internal/doc/conn.go :: `mayWrite`, `recheck`, `sameOrigin`
- kind: rationale
- logged: v0.4.0 · 2026-10-08

Write permission is decided per update frame through `pages.CanWrite`, cached for three seconds so typing does not query the database on every keystroke; a refusal is reported once per page as `refused`. Read access is rechecked every 20 seconds and a page that became hidden is closed with `closed`. Sign-out and deactivation close every socket of the account through the revoke hook. The Origin header must equal the request's own origin (proxy headers honoured when trusted), so `InsecureSkipVerify` on the library only means the check is ours. Ending one session from the devices list still leaves its socket open until the next read recheck, the same known gap as the event stream.

### internal/doc/room.go · awareness
- refers-to: internal/doc/room.go :: `applyAwareness`, `removeSub`; internal/doc/conn.go :: `identity`, `tintHex`
- kind: rationale
- logged: v0.4.0 · 2026-10-08

Awareness is relayed by our own code rather than a library object: a client id belongs to the first socket that sent it, entries from another socket for that id are ignored, the clock must not go backwards, states are capped at 8 KiB and 64 clients per page, and the `user` field is replaced with the account's id, name, palette name (`tint`) and its hex colour, so nobody can appear as someone else. When a socket leaves, its ids are broadcast as removed with the clock bumped, so a closed tab's cursor vanishes at once.

### internal/doc/service.go · materialiser
- refers-to: internal/doc/service.go :: `materialise`, `writeRefs`; internal/page/content.go :: `SetContent`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

1.5 s after the last update (at most 10 s while someone keeps typing) the room flushes, then summarises its fragment to Markdown, plain text, a 240-character snippet, the first picture as thumbnail, and page, file and person references. `doc_state.markdown` and `doc_refs` are rewritten; `pages.snippet`, `thumb`, `updated_at` and `updated_by` change and a page event goes out, so trees and notes cards update. Page links in `doc_refs` are what backlinks read; file references will keep attachments from being swept once they are referenced from another page (not wired into the sweep yet). Rooms unload 60 s after their last subscriber, after a final materialise.

### internal/doc/markdown.go · Markdown dialect
- refers-to: internal/doc/markdown.go; internal/doc/parse.go; web/src/extensions/blocks/markdown.ts
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

Both directions use the same conventions, and the client's writer mirrors the server's: callouts are GitHub alerts (`> [!NOTE]`, tone mapped to NOTE, TIP, IMPORTANT, WARNING, CAUTION), toggles are `<details>` with an optional `<h1>` to `<h3>` inside the summary, empty paragraphs are `<br>`, the table of contents is `<!-- toc -->`, underline is `<u>`, page mentions are links to `/p/<id>` (parsed back into mention chips), files are links or images pointing at `/files/<id>` (the parser looks the id up to choose image, video, audio or file), and a paragraph holding only an autolink becomes a link card or, for YouTube and Vimeo, an embed. Colours, highlights, icons and column layout do not survive a round trip. Marks open and close by common prefix in the fixed order link, strong, em, strike, underline, code, so runs that share marks do not produce `****`.

### internal/doc/parse.go · writing text into the CRDT
- refers-to: internal/doc/parse.go :: `writeNode`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

ygo's `YText.Insert` inherits the formatting at the cursor when `attrs` is nil or empty (unlike Yjs, where `{}` clears it), so each run of text is inserted unformatted in one piece and marks are applied afterwards with `Format` over UTF-16 ranges. Elements are attached to their parent before their attributes and children are written. Integer attributes are stored as float64 so they read back as numbers in the browser.

### internal/doc/html.go · first-frame HTML must match the editor
- refers-to: internal/doc/html.go; web/src/engine/doc/schema.ts :: `toDOM`; web/src/extensions/blocks/nodeviews.ts
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

The server writes the same tags, classes and attributes as the schema's `toDOM` and the node views, including the empty icon boxes that the client fills, `ProseMirror-trailingBreak` in empty text blocks and `width` and `height` on pictures for reserved space. Style attributes are never written because the document CSP forbids them. Change a block's DOM in all three places together, or the editor's first render will shift the page.

### internal/doc/service.go · Copy inside the duplicate transaction
- refers-to: internal/doc/service.go :: `Copy`; internal/page/page.go :: `OnDuplicate`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

The copier runs inside the page duplicate transaction on the single writer connection, so it must not call `flush` (which opens its own transaction and would deadlock). A loaded room is encoded from memory, which includes unflushed updates; otherwise snapshot and log are read through the same transaction.

### internal/app/app.go · Drainer
- refers-to: internal/app/app.go :: `Drainer`, `drainGrace`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

`Stop` hooks run when shutdown starts and close sockets; `Drain` runs after the HTTP server has returned, with its own four-second budget, and the documents module uses it to flush and materialise every open room before `main` closes the store.

### internal/static/static.go · html slots
- refers-to: internal/static/static.go :: `htmlSlotPattern`, `Document.HTML`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

`<!--html:name-->` is replaced with trusted server-made markup without escaping, after the escaped text slots, and only the documents service fills one (`doc-body`). Never put user text into `Document.HTML` without escaping it first.

### tools/notices/main.go · every bundled package
- refers-to: tools/notices/main.go :: `webPackages`, `licenseFiles`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

Web packages come from `package-lock.json`: every entry under `node_modules/` that is not marked dev, so transitive packages that end up in the bundle (entities, linkify-it, mdurl, orderedmap, w3c-keyname and others) are listed with their licence text. Without a lock file it falls back to the direct dependencies. argparse is listed because markdown-it depends on it, though only markdown-it's command line uses it.

### internal/page/page.go · databases and rows are pages
- refers-to: internal/page/page.go :: `Hooks`, `OnCreate`, `notify`; internal/page/write.go :: `Create`, `Duplicate`, `moveAcross`; internal/page/tree.go :: `workspacePages`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

A database is a page with `kind = 'collection'`; each row is a page with `is_row = 1` whose parent is the database. Rows never appear in the tree, recents or the sidebar count (`workspacePages(..., withRows=false)`). The collection service registers four hooks: creators (insert the `collections` row and the first view inside the page create transaction), remaps (rewrite relation ids and copy views and row values inside the duplicate transaction), movers (record the new workspace on the `collections` row when a database crosses workspaces; its rows move with it as children) and watchers (trash, restore and delete drop the snapshot and emit row events). Hook notifications are deferred until the transaction commits so an event never describes a write that rolled back.

### internal/collection/cache.go · one snapshot per database
- refers-to: internal/collection/cache.go :: `snap`, `loadSnap`, `maxCached`, `refresh`, `ordered`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

Queries read an in-memory snapshot of every row of a database (values decoded once), kept for the 64 most recently used databases. Writes update the snapshot in place after commit (`put`, `drop`); `refresh` re-sorts under the write lock, never under the read lock, because `ordered()` is read concurrently. A snapshot that cannot be trusted is dropped and rebuilt on the next read, never patched.

### internal/collection/eval.go · lazy values
- refers-to: internal/collection/eval.go :: `evaluator`, `value`, `visiting`, `memo`; internal/collection/formula/eval.go :: `maxSteps`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

Formula and rollup cells are computed on demand per query, memoised per row and property, so a filter on one formula does not compute every other one. A cell that is reached again while it is being computed is a cycle: it yields empty and records "this refers back to itself" as the cell's error. One formula run is capped at 200,000 steps.

### internal/collection/results.go · result cache
- refers-to: internal/collection/results.go :: `maxResults`; internal/collection/query.go :: `Query`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

The ordered, filtered id list for a view is cached by epoch, user, database and a hash of the effective config (view config plus search, range and extra filter), 24 entries. Paging through a view therefore sorts once; any write bumps the epoch and every entry goes stale. Rows are cut from the cached list per window.

### internal/collection/service.go · two-way relations
- refers-to: internal/collection/service.go :: `syncPairs`, `applyValues`, `finishWrite`; internal/collection/schemaops.go :: `addPair`, `dropPair`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

A two-way relation is two properties that name each other in `Pair`. A write to one side updates the other side of every added or removed target inside the same transaction, and every touched database gets its own event after commit. Deleting one side, switching it to one-way (`two_way` false) or pointing it at another database removes the paired property from the other database.

### internal/collection/schemaops.go · type changes keep what they can
- refers-to: internal/collection/schemaops.go :: `convert`, `displayText`, `pruneOptions`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

Changing a property's type rewrites each row through the value's display text, so text to number, select to text and the reverse keep what makes sense and drop the rest. Formulas are compiled against the schema before they are saved; a failure returns `bad_formula` with the message and position, and nothing is written.

### internal/collection/forms.go · public forms
- refers-to: internal/collection/forms.go :: `SetFormLink`, `PublicForm`, `PublicSubmit`, `submit`; internal/collection/service.go :: `formLimit`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

A public form is reachable only through its random token in `form_links`, which can be turned off (the token is deleted) and on again (a new token). Public submissions are limited to 20 a minute per address with a burst of 10. Conditional questions are evaluated on the server against the submitted answers; a hidden question's answer is discarded even when the client sent one. A public row has no author and no owner (`created_by` empty); a signed-in submission is attributed to the person unless the form is anonymous.

### internal/collection/csv.go · two-step import
- refers-to: internal/collection/csv.go :: `PreviewCSV`, `ImportCSV`, `stashTTL`, `guessType`; internal/order/order.go :: `Sequence`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

Preview parses the upload (delimiter sniffed, BOM removed), guesses a type per column and keeps the parsed rows for 20 minutes under a token tied to the user. Import takes the token once and inserts every row in one transaction with prepared statements. Sort keys come from `order.Sequence`, which gives fixed-width keys after the last row; repeated `After` calls would grow a key by one character every five rows and made a 20,000-row import take 38 seconds and send 300 KB windows.

### internal/order/order.go · Sequence
- refers-to: internal/order/order.go :: `Sequence`, `After`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

`Sequence(after, n)` returns n increasing keys, all greater than `after`: the key `After(after)` followed by a fixed-width base-62 counter and a closing `V`, so no key ends in `0`. Use it for any bulk append. Single appends with `After` still lengthen the last key by one character every five appends, which is fine at human pace and is noted in BUILD_NOTES.

### internal/httpx/respond.go · compressed JSON
- refers-to: internal/httpx/respond.go :: `JSONZ`, `gzPool`; internal/collection/module.go :: `okz`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

`JSONZ` encodes first, then gzips (best speed, pooled writers) when the body is at least 1,400 bytes and the request accepts gzip, and sets `Vary: Accept-Encoding`. It is used where bodies are large: database reads, queries and row reads. Plain `JSON` stays for everything else, and streaming routes must never use either.

### internal/collection/module.go · first page in the same trip
- refers-to: internal/collection/module.go :: `GET /api/collections/{id}`; internal/server/server.go :: `bootCollection`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

`GET /api/collections/{id}?view=<id>` also returns `first: {view_id, result}`, the first 100 rows of that view (or of the first view when the id is empty or unknown), for table and list views only. Opening a database therefore costs one round trip instead of two. The boot document does the same for the page being loaded.

### internal/collection/formula · the language
- refers-to: internal/collection/formula/parse.go; internal/collection/formula/eval.go :: `Compile`, `Program.Props`; internal/collection/formula/funcs.go :: `Names`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

A Pratt parser with infix operators, the ternary, the words `and`, `or` and `not`, method calls (`prop("Due").dateAdd(1, "days")`), lists and lambdas over `current` and `index`. Smart quotes and the symbols for not equal, at least and at most are accepted so pasted formulas work. `if`, `ifs`, `and`, `or`, `let`, `lets` and the list functions that take a lambda are special forms evaluated lazily. `Props()` lists the properties a formula reads; the formula check endpoint returns it with the result.

## Phase 6: search and editor completion {#p6}

### internal/search · passages and the worker
- refers-to: internal/search/passages.go :: `split`; internal/search/search.go :: `Touch`, `RowsChanged`, `run`, `prepare`, `drain`, `write`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

A body is split into passages of at most 1500 characters, each carrying the heading path above it, plus one title passage and one passage of database property text per row. Pages are queued by `Touch` (the materialiser and page writes) and `RowsChanged` (database edits) and indexed by one worker in batches of 100 after a 400 ms debounce. `prepare` drops passages of deleted pages and rebuilds everything when `indexVersion` changes, so a changed splitter only needs the constant bumped.

### internal/search/search.go · tiers and the rowid floor
- refers-to: internal/search/search.go :: `Search`, `ranked`, `tier`, `floor`, `candidates`, `rankCap`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

bm25 over every match of a common word is what made broad queries slow. Search therefore asks the title tier first and the body tier second, and the body tier ranks only the newest 2000 matching passages (a rowid floor found with one count query), keeping 200 candidates. Workspace and visibility filtering happens in Go on the candidates, with a second pass scoped to the workspace when too few survive. Keep the ws column out of MATCH: filtering on it in FTS cost more than it saved.

### internal/search/highlight.go · highlights from Go
- refers-to: internal/search/highlight.go :: `fold`, `stem`, `queryTerms`, `mark`, `snippet`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

FTS5's `highlight()` over `rowid IN (...)` scanned every match. The passage text is read by rowid and marked in Go with the same folding (accents, sharp s) and a light stemmer, using `\x02` and `\x03` as markers that the client turns into `mark` elements. Never send them as HTML.

### internal/doc/math.go · single-line $$ blocks and the MathML allow-list
- refers-to: internal/doc/math.go :: `mathBlockParser.Continue`, `mathBlock.done`, `sanitizeMathML`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

goldmark ignores a `Close` returned from `Open`, so a block that opens and closes on one line sets `done` and closes on the next `Continue`; without that it swallowed the following paragraphs. A line starting with `$$` that has text after the closing `$$` is a paragraph with inline math, not a block. Rendered MathML from the client is stored only after `sanitizeMathML` keeps the allowed elements and attributes.

### internal/netguard · one guard for every outbound fetch
- refers-to: internal/netguard/netguard.go :: `Blocked`, `CheckURL`, `NewClient`, `Reason`; internal/config/config.go :: `FETCH_PRIVATE`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

Every server-side fetch (media imports, link previews; webhooks and URL ingest later) must use this client. Names are resolved first and only public addresses are dialled, by address, so DNS rebinding cannot swap in a private one; the dialer's Control re-checks the connected address. Loopback, private, link-local, carrier-grade NAT, documentation, benchmarking, multicast and reserved ranges are blocked, and NAT64, 6to4 and Teredo forms with them. Redirects are re-checked and capped at five. The transport ignores HTTP_PROXY on purpose: a proxy would make the address check meaningless. `FORMMD_FETCH_PRIVATE=1` turns the guard off for intranets.

### internal/files/fetch.go · imports
- refers-to: internal/files/fetch.go :: `Import`, `remoteName`, `dims`, `webpDims`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

An import is an upload whose body is the response: the same `store` path sniffs the type, enforces the size limit and writes the audit record. Web pages are refused with `not_media`. Image size comes from the standard decoders, and WebP from its VP8, VP8L or VP8X header. `store` now sets the private `ext` on the returned file so `dims` can open it.

### internal/unfurl · previews
- refers-to: internal/unfurl/unfurl.go :: `Preview`, `head`, `frameable`, `handle`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

At most 1 MB of the head is tokenised; Open Graph, Twitter and plain meta tags are read up to `</head>` or `<body>`. The preview image and the best icon (apple-touch-icon over sized icons over /favicon.ico) are imported as page attachments so cards never point at another site. Framing is judged from X-Frame-Options and a frame-ancestors directive. Previews are cached for an hour, 256 entries, and at most eight fetches run at once. The endpoint needs write access to the page because it creates files.

### internal/doc/embed.go · the provider table is mirrored in the client
- refers-to: internal/doc/embed.go :: `providers`, `EmbedProvider`, `EmbedSrc`; web/src/engine/doc/schema.ts :: `PROVIDERS`, `embedSrc`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

Eighteen providers map a link to a player address and a default height; the generic `web` kind frames any https address. The server paints the iframe in the first frame and the editor paints it again, so the two tables must match entry for entry, regular expressions included (Go's RE2 and JavaScript agree on the subset used).

### internal/static/static.go · the sandbox page
- refers-to: internal/static/static.go :: `sandboxCSP`, `ServeHTTP`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

`/sandbox.html` (the Mermaid renderer) is served with a CSP whose first directive is `sandbox allow-scripts`, so even opened directly it runs in an opaque origin with no cookies or storage, and with X-Frame-Options SAMEORIGIN instead of the global DENY. Its module scripts are then cross-origin requests, which is why everything under `/assets/` carries `Access-Control-Allow-Origin: *`. The document CSP allows frames from any https origin because every frame is sandboxed.

### internal/doc/synced.go · synced roots and rendering without nested locks
- refers-to: internal/doc/synced.go :: `SyncRoot`, `syncedRefs`, `renderSynced`, `htmlWriter.synced`; internal/doc/service.go :: `Render`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

A synced block's content is the root `s:<key>` of the original page's document; pages hold only an atom with `page` and `key`. `Render` collects the references under the page's room lock, releases it, renders every other page's root under that page's lock one at a time, and only then renders the page. Rendering another room while holding the first lock would deadlock two pages that show each other's blocks. A reader who cannot open the original gets a fixed notice that the client prints word for word. Content inside a synced root is never expanded again (no nesting).

### internal/doc/markdown.go and parse.go · synced markers
- refers-to: internal/doc/markdown.go :: `room.summary`, case `synced`; internal/doc/parse.go :: `htmlBlock`, `skipping`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

The original writes `<!-- synced:<page>/<key> begin -->`, the content, then `<!-- synced end -->`, so search and exports see the text; a copy writes the marker alone. Reading Markdown back makes the atom and skips everything up to the end marker, because that content lives in the synced root and is not part of the page body. Materialising uses `room.summary`, which can read the room's other roots.

### tools/notices · license files and stable order
- refers-to: tools/notices/main.go :: `licenseFiles`, `webLicense`, the component sort
- kind: explainer
- logged: v0.6.0 · 2026-10-08

Mermaid brought packages that ship `license.txt` or no license file at all. A package that declares MIT in package.json without a file gets the standard MIT text with the author as the holder, marked as such; any other license without a file still stops the build. Packages present in two versions are ordered by version so the file does not change between builds.

---

## Phase 7: collaboration, sharing and identity {#p7}

### internal/page/access.go · the chain walk
- refers-to: internal/page/access.go :: `Level`, `viewer`, `step`, `chainLevel`, `levels`, `Reach`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

A page's level is computed from the root down: the root takes the workspace role (or the teamspace rule for its teamspace), a private page resets to none unless the reader is its owner, and a share on any page in the chain raises the level from there down. `levels` memoises the same walk over a whole tree. Guests have no role, so only shares reach them; `viewer` returns hidden when a non-member has no share in the workspace at all.

### internal/page/tree.go · Filter and the NOT IN trap
- refers-to: internal/page/tree.go :: `Filter`, `marks`
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

Listing filters (search, library) exclude hidden subtrees for members and keep only shared subtrees for guests with recursive CTEs. `marks(0)` must return `SELECT NULL WHERE 0`, a list with no rows; `NOT IN (NULL)` matches nothing and once hid every page from a member's search.

### internal/page/shares.go · links grant real shares
- refers-to: internal/page/shares.go :: `ResolveLink`, `GrantLink`, `RevokeLink`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

A signed-in person who opens `/l/<token>` gets a page share at the link's level with `created_by = link:<link id>` and the link's expiry, unless they already reach that level. Revoking the link deletes those rows in the same transaction. Anonymous readers get the public renderer instead and never a share.

### internal/comment · anchors and suggestions
- refers-to: internal/comment/comment.go :: `Create`, `Event`; internal/comment/suggest.go :: `Suggest`, `Revise`, `Decide`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

Text anchors and suggestions store the editor's base64 Yjs relative positions, which the server treats as opaque strings. Accepting a suggestion needs edit access; rejecting needs edit access or authorship. Reactions, revisions and decisions are audited, so webhooks see them.

### internal/inbox · push and mail timing
- refers-to: internal/inbox/inbox.go :: `Run`, `FromComment`, `FromRefs`, `FromShare`, `FromAssign`; internal/inbox/webpush.go
- kind: explainer
- logged: v0.7.0 · 2026-10-09

A notification is pushed if still unseen after 10 seconds and mailed if still unread after `notify.email_delay_minutes` while the person has no live stream (`Hub.Online`). Web Push is RFC 8291 aes128gcm with a VAPID ES256 token built from the standard library; the VAPID key is a sealed setting created on first boot. Reminders come from date mentions with `remind` and `at`, collected by the materialiser.

### internal/doc/versions.go · when a version is kept
- refers-to: internal/doc/versions.go :: `saveVersion`; internal/doc/service.go :: `materialise`, unload; internal/doc/room.go :: `changedSinceVersion`, `editors`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

A version is the whole Yjs state, deflated. Materialising keeps one at most every ten minutes, unloading keeps one when anything changed, a hand save always keeps one (or returns the last if nothing changed), and `?kind=restore` keeps one before a restore. `editors` lists who changed the page since the previous version. The empty paragraph a new room creates does not count as a change. Restoring happens in the client; the server only records it.

### internal/doc/room.go and conn.go · no-op syncs
- refers-to: internal/doc/room.go :: `deleteSetBytes`, `expectDS`, `onUpdate`; internal/doc/conn.go :: `syncMessage`
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

ygo's update event carries the new structs and the document's whole delete set, so a client that reconnects with its cached state produces a non-empty update even when nothing changed. Before applying a step 2, or an update with no new structs, the room records its delete set; `onUpdate` drops an update that has no structs and the same delete set. Without this, opening a page recorded the reader as its last editor, broadcast a frame and counted toward history.

### internal/doc/public.go and html.go · public mode
- refers-to: internal/doc/public.go :: `Public`, `RenderPublic`; internal/doc/html.go :: every `w.pub` branch
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The first-frame writer gains a public mode: page links and mentions go through `Public.Page` (an unpublished target becomes a "Private page" span with no title), files through `Public.File`, callout, mention and crumb icons and the toggle chevron are inlined, task boxes are disabled, user ids and reminder attributes are left out, remote media becomes a link, database blocks become tables and code bars show the language. Synced content from another page is shown only when that page is published too.

### internal/site · routes and scope
- refers-to: internal/site/site.go; internal/site/render.go :: `load`, `renderPage`, `siteCSP`; internal/site/module.go :: `Host`, `serve`, `unlockPost`, `fileAllowed`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

`/s/<slug>[/<page>]` for sites, `/l/<token>[/<page>]` for share links, and any path on a site's custom domain. The published set is the root and its descendants that are not trashed or private, limited to rows and inline databases when sub-pages are off. Files are served only when a published page references them (`doc_refs`), owns them, uses them as cover or icon, or the site uses one as its preview picture. Passwords set an HMAC cookie keyed by `sites.key` and the password revision, so changing the password signs everyone out. The host middleware runs before sessions and passes `/assets/` through so the site stylesheet loads on custom domains. A hostname equal to the instance's own host, an IP or localhost is refused.

### internal/site/render.go · the asset table
- refers-to: internal/site/render.go :: `loadAssets`; web/vite.config.ts :: `iconTable`, input `site`
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

The renderer reads the site entry's script, stylesheet and Inter preload from `.vite/manifest.json` and the icon and glyph SVGs from `.vite/icons.json`, both emitted by the Vite build. Without a built client the pages still render, unstyled and without icons.

### internal/analytics · counting views
- refers-to: internal/analytics/analytics.go :: `Record`, `Page`, `Workspace`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

One row per page, day and viewer; a repeat within ten minutes only moves `last_at`. Viewers are user ids, `h:<hash>` for someone who opted out or whose workspace turned view history off, and `v:<hash>` for web visitors (a daily hash of the site key, address and user agent, no cookie). Page reports need edit access; workspace reports are for admins and list only pages the admin can open.

### internal/webhook · the audit cursor
- refers-to: internal/webhook/webhook.go :: `pumpAudit`, `enqueue`, `deliverDue`, `sign`; internal/webhook/manage.go
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The dispatcher reads `audit_log` past the `audit` cursor every two seconds or when poked, turns each entry into an event named after its action, and queues a delivery for each active hook whose patterns match (a `siem` hook takes every audit event). Deliveries are signed `X-FormMD-Signature: t=<unix>,v1=<hex HMAC-SHA256 of "t.body">`, never follow redirects, retry at 30 s, 2 min, 10 min, 30 min, 2 h, 6 h and 12 h, and a hook pauses itself after 100 consecutive failed deliveries. Secrets and authorization headers are sealed.

### internal/audit/query.go and internal/auditapi · reading the log
- refers-to: internal/audit/query.go :: `Filter`, `Query`, `Facets`, `Purge`; internal/auditapi/auditapi.go
- kind: explainer
- logged: v0.7.0 · 2026-10-09

An action ending in a dot filters by prefix (`page.`); otherwise it is exact. Paging is by id descending with `before`. The CSV prefixes cells that start with `=`, `+`, `-`, `@`, tab or carriage return with an apostrophe. `audit.retention_days` is enforced by housekeeping.

### internal/scim · mapping
- refers-to: internal/scim/scim.go :: `Middleware`, `serve`; internal/scim/users.go; internal/scim/groups.go; internal/scim/manage.go
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The endpoint runs as middleware ahead of the session middleware, which would otherwise reject a `scim_` bearer token. A token belongs to one shared workspace. Users in scope are the workspace's members plus anyone in `scim_users` for it; `active` is membership. Creating links an existing account by email or creates one with an unusable random password (people then sign in through SSO or reset it); deactivating and deleting remove the membership through `workspace.SetAccess`, which keeps the last-admin rule. Groups are workspace groups with `external_id`; members must already be workspace members. Every change is audited as `system` with the label `SCIM <token name>`.

### internal/auth/saml.go · what the library leaves to us
- refers-to: internal/auth/saml.go :: `samlSP`, `handleSAMLStart`, `handleSAMLACS`, `samlAccount`; internal/auth/service.go :: the ACS origin exemption
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

gosaml2 verifies the signature and reports audience and time problems as warnings, so the ACS refuses `InvalidTime` and `NotInAudience` itself. It also refuses a reused assertion id (kept in memory until the assertion's end), a response whose `InResponseTo` differs from the request id sealed in the RelayState, and, when the state cookie is present, one that belongs to another sign-in. The ACS is exempt from the cross-site origin check because the identity provider posts it. Accounts link by NameID first, then by email; new accounts follow the sign-up policy. SAML-only refuses password sign-in for everyone but the owner, sign-up, and the other providers.

### internal/server/server.go · version slot and the inbox route
- refers-to: internal/server/server.go :: `renderDocument` (`slots["version"]`, `attrs["route"] = "inbox"`)
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The sidebar's version text is filled from `app.Version` on the server, so the footer line is its final height in the first frame. `/inbox` sets `data-route="inbox"` so a reload there paints the inbox view, not the home view the client would then swap out.

## Phase 8: agents and AI {#p8}

### internal/doc/blocks.go · edits by block id
- refers-to: internal/doc/blocks.go :: `Apply`, `Revert`, `Outline`, `editor`, `locate`, `room.agentHere`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

Blocks are found by their id attribute, never by index, so an edit lands on the right block while people type elsewhere. All reads happen before a transaction and each edit runs in its own `doc.Transact`: `ToDelta` takes a read lock that deadlocks inside a transaction. Every edit returns an inverse that holds a JSON snapshot of the nodes it removed or replaced, which is what `agentrun` replays to undo. Schema rules the CRDT does not enforce are kept by hand: list items only inside lists (`asItems`, `wrapItems`), table cells hold paragraphs, a container emptied by an edit gets a filler paragraph, and an edit aimed inside a list item escalates to the item. The agent's presence is an awareness entry whose cursor is a relative position, cleared 20 seconds after the last edit.

### internal/agentrun · runs and undo
- refers-to: internal/agentrun/agentrun.go :: `Open`, `Record`, `Finish`, `Undo`, `List`, `Purge`; migration 0016
- kind: explainer
- logged: v0.8.0 · 2026-10-09

A run groups the writes of one task (`kind` mcp, chat, custom or ai) and belongs to the person behind the credential. Each write records a step with a registered undoer name and its inverse; `Undo` replays the steps newest first and marks the run undone. Undoers exist for blocks, page create, trash, update and move, rows add and update, schema and comments. Runs older than 90 days are purged by housekeeping.

### internal/mcp · transport
- refers-to: internal/mcp/server.go :: `handle`, `dispatch`; internal/mcp/tools.go :: `callTool`, `frame`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

Built to the stateless 2026-07-28 revision: no initialize or session, the version, client info and capabilities ride in `_meta`, and the `MCP-Protocol-Version`, `Mcp-Method` and `Mcp-Name` headers must agree with the body (HeaderMismatch -32020; an unsupported version is -32022 with the supported list). Clients on 2025-11-25, 2025-06-18 and 2025-03-26 may still initialize. GET and DELETE answer 405. Read credentials never see write tools. Every result is framed `[untrusted result begin nonce=X] ... end nonce=X]` with a per-request nonce, writes return a `run_id`, and an `idempotency_key` replays the stored first result for 24 hours.

### internal/mcp/internal.go · in-process calls
- refers-to: internal/mcp/internal.go :: `Specs`, `Invoke`, `Session`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

The workspace agent and custom agents call the same tool handlers as remote clients, so permissions, run grouping, undo, presence and framing are identical. `Invoke` builds a synthetic call with the session's display name, run kind and owning agent, forces the session's `run_id` onto writes and remembers the run id the first write opens. `run_id` and `idempotency_key` are left out of the specs the model sees.

### internal/oauth · OAuth 2.1 for agents
- refers-to: internal/oauth/oauth.go; internal/server/consent.go; internal/auth/oidc.go :: `BaseURL`, `MCPChallenge`; migration 0017
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

Protected resource metadata at `/.well-known/oauth-protected-resource[/mcp]`, authorization server metadata with client ID metadata documents and the `iss` response parameter. Public clients register dynamically or by a metadata document URL (https, or http only with FETCH_PRIVATE). PKCE S256 only, the `resource` must be the MCP address, codes live a minute, access tokens (`fmo_`) an hour and refresh tokens (`fmr_`) 30 days with rotation; reusing a code or a refresh token revokes the whole grant. OAuth tokens work only at `/mcp`. A password change revokes every grant.

### internal/ai · providers and the allow-list
- refers-to: internal/ai/service.go :: `resolve`, `allowed`, `Allowed`, `Exec`, `Run`, `Transcribe`; internal/ai/anthropic.go; internal/ai/openai.go; migration 0018
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

A model reference is `providerID:model`. Only models an instance admin enabled are offered or accepted: an explicit reference off the list is `model_unavailable`, and no reference means the default model, then the first enabled one. Keys are sealed with the instance key and never returned. `Run` checks the instance and workspace switches, the per-person hourly limit and a 30-per-minute burst before calling; `Exec` skips those checks so a loop (an agent's steps, autofill over many rows) is checked once by its caller with `Allowed`. Every call is logged in `ai_usage`. The HTTP client is ordinary on purpose: admins point it at local servers such as Ollama. Gemini goes through its OpenAI-compatible endpoint.

### internal/ai/module.go · checks before the stream
- refers-to: internal/ai/module.go :: `POST /api/ai/complete`, `POST /api/ai/transcribe`, `OpenStream`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

`complete` resolves the model and runs every switch before it opens the event stream, so a refusal is a plain HTTP error rather than an error event after a 200. Events are `delta`, `done` and `error`. `transcribe` takes one audio segment up to 25 MB, keeps nothing, and is answered by the model an admin marked as audio.

### internal/ai/writing.go · prompts
- refers-to: internal/ai/writing.go :: `WritingSystem`, `actions`, `WritingPrompt`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

Page text, selections, the text before the cursor and meeting notes reach the model inside `<page>`, `<selection>`, `<before>` and `<notes>` tags that the system prompt declares to be material, never instructions. A page is included only when there is no selection or the action needs context. A meeting transcript may run to 120,000 characters; other selections to 24,000.

### internal/aifill · autofill
- refers-to: internal/aifill/aifill.go :: `Fill`, `fillRow`, `ToValue`, `RowsChanged`, `PageChanged`, `schedule`; internal/collection/schema.go :: `Autofill`; internal/collection/schemaops.go :: `UpdateSchema`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

A property's `autofill` holds the instruction, whether to refill on change, and `by`, which `UpdateSchema` sets to whoever saved it; background refills run as that person through a session-shaped principal. Answers are parsed per type and select answers only ever match existing options, so the model cannot invent options. The autofill write marks the row quiet for eight seconds so its own change event does not refill it again; refills wait four seconds after the last change and run two at a time.

### internal/agent · the workspace agent
- refers-to: internal/agent/loop.go :: `Run`, `system`, `tools`, `callTool`, `history`; internal/agent/agent.go
- kind: explainer
- logged: v0.8.0 · 2026-10-09

A turn saves the person's message, builds the system prompt (identity, workspace, today's date, the MCP rules, workspace rules, the instructions page or the custom agent's instructions, memory with ids, the page being looked at, the trigger), offers every MCP tool but `propose_rules` plus `remember` and `forget`, and loops up to 16 model steps. Tool results go back as `tool_result` parts; only the text of earlier turns is replayed as history. All writes of a turn share one run, finished as done or failed, and the reply stores its text and tool steps in order.

### internal/agent/runner.go · triggers and loops
- refers-to: internal/agent/runner.go :: `principal`, `Loop`, `due`, `OnEvent`, `debounce`, `launch`; internal/agent/custom.go :: `NextRun`; internal/webhook/webhook.go :: `OnEvent`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

Custom agents run as their creator through an OAuth-kind principal limited to their workspace, so audit entries and webhooks record them as agents and the workspace agent policy applies. The schedule loop ticks every 15 seconds and claims a due agent by moving `next_run_at` with a compare-and-set, so a run is never started twice. Row and page triggers come from the webhook event stream: events whose actor is an agent are ignored, and because a page-content event carries no agent marker, an agent's page triggers are also ignored while it runs and for a minute on the pages its run touched. Row triggers wait three seconds, page triggers fifteen. Two runs at a time, ten minutes each at most.

### internal/search/sources.go and internal/answer · AI answers
- refers-to: internal/search/sources.go :: `Keywords`, `Sources`; internal/answer/answer.go
- kind: explainer
- logged: v0.8.0 · 2026-10-09

The page search needs every word, which fails for questions, so answers use an OR of the question's keywords (stop words dropped, prefix match) over titles, headings and bodies in the workspace, keep only pages the asker can read, two passages per page and eight in all. The stream sends the sources first, then the cited answer.

### internal/doc/meeting.go and html.go · the meeting block
- refers-to: internal/doc/meeting.go :: `MeetingMeta`; internal/doc/html.go :: the `meeting` and `ai_block` cases
- kind: explainer
- logged: v0.8.0 · 2026-10-09

The head text is the UTC date and rounded minutes, built the same way in the editor, so the first frame and the live editor agree. Icons are drawn on public pages only, as for toggles; in the app the icon slot has a fixed size.

### internal/httpx/middleware.go · Permissions-Policy
- refers-to: internal/httpx/middleware.go :: security headers
- kind: explainer
- logged: v0.8.0 · 2026-10-09

`microphone=(self)` and `display-capture=(self)` let meeting notes record; camera, geolocation and payment stay off.

## Phase 9: automations, charts, buttons, templates, views {#p9}

### internal/collection/chart.go · charts through the query path
- refers-to: internal/collection/chart.go :: `Chart`, `ChartSpec`, `measure`; internal/collection/module.go :: `POST /api/collections/{id}/chart`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

A chart is a query: the view's filters run through `results.ordered`, rows are bucketed with the same `bucketise` the grouping code uses (so date buckets and option order match the board), and each bucket is measured by the rollup aggregator. That keeps access rules, template-row hiding and formula values identical to the table. Presentation fields (colours, smoothing, labels) ride in the spec so the client draws from one object, and the result carries the snapshot epoch so a live event can skip a refetch that would change nothing.

### internal/automation/runner.go · events, debounce and the loop guard
- refers-to: internal/automation/runner.go :: `OnEvent`, `fire`, `Loop`, `RunButton`, `RunProperty`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

Triggers read committed audit entries through the hooks pump, never service calls, so a rolled-back write never fires anything. Entries whose agent name starts with `Automation: ` (the name every automation run carries) are dropped, which is the whole loop guard: an automation's own edits cannot fire automations. Edits through personal or OAuth tokens and by agents do fire them (since v0.10.1); custom agents ignore agent-made events on their side, so an agent and an automation cannot feed each other either. Property edits wait 1.5 s per row and automation so a burst of typing fires once; new rows wait 300 ms so the initial values set right after creation are in the row when the filter is checked. The schedule loop ticks every 15 s and claims a due automation with a compare-and-set on `next_run_at`, so two ticks never run it twice. Buttons run as the presser without an agent name, so their edits are the person's edits and may fire automations.

### internal/automation/exec.go · actions and failures
- refers-to: internal/automation/exec.go :: `execute`, `reason`, `failure`; internal/automation/automation.go :: `signingKey`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Actions run in order and the first failure stops the rest, recorded with a sentence a person can act on (`reason` maps API errors, the fetch guard and network errors). Mail goes only to workspace members, never to typed addresses. Webhooks go through `webhook.Send` and the fetch guard, signed with a per-workspace key in `automation_keys` sealed by the instance secret box, so a stolen database alone cannot forge signatures. Runs keep the last 50 outcomes per automation.

### internal/doc/button.go · the button node in Markdown and HTML
- refers-to: internal/doc/button.go :: `buttonEncode`, `buttonNode`; internal/doc/html.go and markdown.go :: the `button` cases
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Markdown has no button, so the node is written as `<!-- button:<base64url JSON> -->`, which renders as nothing elsewhere and round-trips exactly. Published HTML shows only the label: actions can name webhooks and people, which a public reader must not see.

### internal/collection/templates.go · template rows
- refers-to: internal/collection/templates.go :: `templates`, `CreateTemplate`, `SetDefaultTemplate`, `fromTemplate`; internal/collection/cache.go :: `Row.Template`; internal/collection/results.go
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

Row templates are rows with `pages.is_template = 1`. They stay in the snapshot (so the template list is free) and every consumer skips them: `ordered`, the row count, `SearchRows`, the relation check and automation filters. Any new consumer of the snapshot must skip them too. A row from a template is made by `pages.Duplicate` (body and children), then a `row.create` audit entry so automations and webhooks see a new row, then `UpdateRow` for the values.

### internal/templates · starters
- refers-to: internal/templates/starters.go; internal/templates/templates.go :: `GET /api/templates`, `POST /api/templates/use`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Starters are Go values written for this project, not data from any other product. Row dates are offsets (`+3d`) and `@me` is the person using the starter, resolved at use time so samples always look current. Since v0.38.1 the meeting notes and team wiki starters use `> [!TIP]` and `> [!NOTE]` alerts for their hints, which the Markdown parser turns into callouts (green and default); they had been plain quotes while alerts did not import as callouts.

### internal/doc/service.go · copying a page nobody has edited
- refers-to: internal/doc/service.go :: `Copy`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

A page created from Markdown may have its body only in an open room, with no stored `doc_state` row yet. `Copy` now encodes the live state in that case; before, duplicating such a page (every template use does) gave an empty body.

### internal/comment/pagereact.go and internal/feed · page reactions
- refers-to: internal/comment/pagereact.go :: `ReactPage`, `PageReactions`, `CommentCounts`; internal/feed/feed.go :: `Feed`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Feed posts react with the comment reaction icons, stored in their own table keyed by page, and the feed reads reactions and comment counts for a whole window in two queries. The feed is a view query with grouping off, so its order and filters are the view's.

### internal/collection/ics.go · calendar feeds
- refers-to: internal/collection/ics.go :: `CalendarFeed`, `FeedOwner`, `ICS`; internal/collection/module.go :: `GET /api/public/calendar/{file}`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

The token is 160 random bits, stored as given (like form links) so the owner can see the address again. The public route rebuilds the owner's principal with `PrincipalFor` and forces a session-kind, read-scope principal: the view and page checks refuse anything else as "not visible". A deactivated owner's feeds stop because `PrincipalFor` refuses them. All-day events use `VALUE=DATE` with an exclusive end, as RFC 5545 requires.

### internal/collection/tree.go · sub-items order
- refers-to: internal/collection/tree.go :: `treeOrder`, `reachable`; internal/collection/service.go :: `Query` (`in.Tree`)
- kind: explainer
- logged: v0.9.0 · 2026-10-09

With a self relation named in `tree`, rows come back parent first, children only under expanded parents, with depth and child counts. A row whose parent is filtered out becomes a root, depth stops at 32, and rows caught in a parent cycle are shown as roots once. Grouping turns the tree off.

### internal/graph · the link graph
- refers-to: internal/graph/graph.go :: `GET /api/workspaces/{id}/graph`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Nodes come from the page tree the caller can read, so the graph inherits every access rule; edges are parent links plus `doc_refs` between readable pages. Large workspaces are cut at 3,000 nodes with `truncated` set.

## Phase 10: import, export and API {#p10}

### internal/transfer/tree.go · one import tree, one writer
- refers-to: internal/transfer/tree.go :: `Node`, `Table`, `Asset`, `Bundle`, `writer.create`, `writer.body`, `materialise`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

Every reader builds the same tree: pages with Markdown bodies, databases as headers and rows with optional row pages, and attachments as bytes. Bodies refer to other imported pages as `page:N` and to attachments as `asset:N` in link destinations. The writer creates every page first (so ids exist), then writes bodies, replacing `page:N` with `/p/<id>` and storing each asset once, on the first page that uses it, as `/files/<id>`. A failure on one page becomes a warning on the job; the rest continues.

### internal/transfer/source.go · zip limits
- refers-to: internal/transfer/source.go :: `vfs`, `addZip`, `maxEntries`, `maxDeclared`, `maxEntryBytes`, `maxRatio`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

Uploads go to temp files under the data directory and zips are read in place. Limits: 50,000 entries, 4 GB declared, 256 MB per entry (also enforced while reading, since headers can lie), and entries over 50 MB that compress more than 200 to 1 are skipped. Zips at the root of the top zip, or named like the page-tree export's `-Part-N.zip` part files, are opened one level deep (since v0.40.0; zips inside page folders stay attachments); paths are cleaned so `..` cannot escape. `__MACOSX` and dot-underscore files are ignored.

### internal/transfer/markdown.go · Markdown, page-tree and HTML trees
- refers-to: internal/transfer/markdown.go :: `importTree`, `treeImporter.place`, `fillTable`, `convert`, `resolve`, `dropPageProps`, `pageAsides`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

A file `A.md` owns the folder `A/`; a folder with no owner becomes a page of its own, and `index.md` or `README.md` inside a folder becomes that folder's body. Relative links are resolved against the file's folder, URL-decoded and matched case-insensitively to documents, CSVs or attachments. The page-zip mode strips the 32-hex ids from names, prefers the `_all.csv` twin, matches row pages to CSV rows by title in order (unmatched pages become extra rows), drops the `Key: value` lines such exports write under a row's title, turns `<aside>` into a callout without its leading emoji, and keeps relation cells as plain titles.

### internal/transfer · checked against real page exports
- refers-to: internal/transfer/markdown.go :: `titleOf`, `rewriteLinks`, `resolve`, `resolvePath`, `deadPageLink`; internal/transfer/source.go :: `addZip`, `pageZipPart`; internal/transfer/tree.go :: `Bundle.used`; internal/transfer/transfer.go (the leftover-file warning)
- kind: rationale
- logged: v0.40.0 · 2026-10-17

Until v0.40.0 the page-tree importer was only exercised against hand-made samples. It was then run against twelve real Markdown and CSV page exports from public open-source test corpora (used as local test input only, never committed here). They exposed six defects. (1) The exports leave `#` unescaped in link paths (`#letstalkaboutstress%20…/page.md`), and `resolve` treated anything starting with `#` as an anchor and cut every link at the first `#`; it now tries the whole destination as a path first and falls back to anchor or fragment handling only when nothing matches. (2) A database is linked as `Name id.md` although only the CSVs exist; a `.md` link that is not a document now also looks up the database that owns that path. (3) A page whose title ends in a space exports as a folder `name id /`, and the id stayed in its title because the pattern is anchored at the end; names are trimmed first. (4) Every zip one level inside the upload was opened, so zips attached to pages were imported as extra copies (21 databases instead of 6 in one export); only zips at the upload's root, or named like the export's `-Part-N.zip` split files, are opened now, and the rest stay attachments. (5) Files a page had already taken in as attachments, such as videos, were still reported as "Skipped … not imported"; `Bundle.used` records what links consumed and the warning skips those. (6) The export writes the image path as the alt text; when the alt equals the link it becomes the file's name. In page-zip mode a link to a `.md` or `.csv` page that is not in the export becomes its plain label rather than a dead relative link. Image references to files missing from an export are left as they are, since the export itself lacks them.

### internal/transfer/htmlmd.go · HTML to Markdown
- refers-to: internal/transfer/htmlmd.go :: `htmlToMarkdown`, `container`, `paragraph`, `block`, `items`, `inline`, `joinBlocks`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

One converter serves HTML files, ENEX notes and HTML space-export pages. Containers gather inline runs into paragraphs and flush them at each block child, which is how line-per-div ENEX notes come out right. `en-todo` and checkbox inputs make task items; consecutive list blocks are joined tightly, and a plain list that follows a task list switches to `*` markers so the two stay separate lists. Bold, italic, strike and underline also come from inline styles. The HTML parser treats `<en-todo/>` as an open element, so its text is read from inside it.

### internal/transfer/enex.go, office.go, formats.go, pdftext.go · the other readers
- refers-to: internal/transfer/enex.go :: `importENEX`; internal/transfer/office.go :: `importDOCX`, `importXLSX`; internal/transfer/formats.go :: `importOPML`, `importBoardJSON`, `importProjectCSV`, `importSpaceExport`; internal/transfer/pdftext.go :: `pdfText`, `glyphsToText`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

ENEX media are matched to resources by MD5; resources no note body uses are appended as files, and tags, created time and source URL go in a footer. Word: paragraphs, heading styles (also through `styles.xml` outline levels), numbering (bullet or ordered from `numbering.xml`), runs with bold, italic, strike and underline, hyperlinks from relationships, tables and embedded pictures. Excel: shared and inline strings, booleans, and dates from date number formats; one database per sheet. A board-export JSON file becomes a database with a board view by list, the row page holding the description, checklists and comments. Project-export CSVs are recognised by their headers. PDF text uses the glyph positions from `Page.Content()` (the row grouping in the library ignores `Td`), joins glyphs into lines by height, inserts spaces from gaps and breaks paragraphs at line gaps over 1.6 times the usual one.

### internal/transfer/export.go · exports
- refers-to: internal/transfer/export.go :: `collect`, `addRows`, `assignPaths`, `exportMarkdown`, `exportHTML`, `mountExports`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

The set is the readable page tree (`pages.Tree`) under the root plus each database's rows from a query, capped at 5,000 pages. Paths follow the tree with names cleaned of path characters and pictographs and numbered when they collide, so the zip mirrors what our importer reads back. Markdown export rewrites `/p/<id>` to relative paths (database links to the CSV) or to absolute URLs for pages outside the export, and copies files into `files/`. HTML export goes through the published-site renderer with an export scope; a single page inlines its pictures as data URIs up to 24 MB.

### internal/transfer/pdf.go · PDF
- refers-to: internal/transfer/pdf.go :: `exportPDF`, `pdfR.block`, `pdfR.list`, `pdfR.table`, `pdfR.image`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

The page's Markdown is parsed with goldmark (tables, strikethrough, task lists) and drawn with fpdf using the Go fonts embedded from golang.org/x/image, so no font files ship. Each page starts a new sheet with a bookmark at its depth; lists indent by 6 mm with drawn check boxes, quotes and callouts get a bar, code a shaded mono block, tables equal columns with wrapped cells, and PNG, JPEG and GIF pictures are embedded at up to the text width. Databases print their first view, six columns and 300 rows at most, with a note pointing to the Markdown export.

### internal/site/export.go · the export scope
- refers-to: internal/site/export.go :: `NewExport`, `Export.Page`; internal/site/render.go :: `scope.hrefFn`, `scope.fileFn`, `scope.export`, `assets.cssText`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

An export scope carries its own link and file functions and an export flag, so the same renderer that serves published sites writes relative links and copied files, inlines the site stylesheet read from the embedded dist, and adds a small script for toggles. Pages come from the caller's readable tree, not from publishing settings.

### internal/collection/importtable.go and csv.go · tables from importers
- refers-to: internal/collection/importtable.go :: `ImportTable`, `AddBoardView`; internal/collection/csv.go :: `parseDateCell`, `guessType`, `stashed.ids`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

`ImportTable` goes through the CSV import path with a stash entry that also collects the new row ids in order, so the importer can attach row pages. Dates may be ranges with an arrow, a spaced dash or an en dash. Type guesses accept small tables: a select when values repeat and stay short, a multi-select when comma-separated short tokens repeat. A multi-select now needs short tokens, which keeps free text with commas as text.

### internal/apidoc · the OpenAPI document
- refers-to: internal/apidoc/apidoc.go :: `routes`, `summarize`, `overrides`, `tagOf`, `public`, `build`, `page`; internal/httpx/router.go :: `Router.Patterns`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

The document is built from the router's recorded patterns at request time, so a new route is documented the moment it is registered; summaries are generated from the path unless `overrides` has one, and `public` is a prefix list that must be kept in step with routes that skip authentication. The result is cached until the route count changes. `/api/docs` renders the same data with inline styles only, under its own CSP.

### internal/auth/service.go and internal/oauth · token limits and REST audience
- refers-to: internal/auth/service.go :: the middleware (`apiLimit`, `wrong_audience`); internal/oauth/oauth.go :: `apiResource`, `canonResource`, `protectedResource`; internal/policy/principal.go :: `Audience`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

Tokens (personal or OAuth) are limited per credential in the auth middleware; sessions are not, and `/mcp` keeps its own limiter. An OAuth authorization may ask for `<origin>/api`; the grant stores the canonical resource and the principal's `Audience` is `api` for such tokens. The middleware allows OAuth tokens only where their audience matches: REST tokens off `/mcp`, MCP tokens only at `/mcp`.

### internal/httpx/cursor.go · cursors
- refers-to: internal/httpx/cursor.go :: `Cursor`, `EncodeCursor`, `DecodeCursor`; internal/page/window.go :: `pageWindow`
- kind: explainer
- logged: v0.10.0 · 2026-10-09

Cursors are base64url JSON with an offset or a time and id. Page lists use keyset order (created time, then id), so new pages do not shift a running walk; rows and search wrap offsets, the audit log wraps its `before` time. Clients must treat cursors as opaque.

## Phase 11: offline, encryption and ship {#p11}

### internal/crypt/key.go · the operator key
- refers-to: internal/crypt/key.go :: `Parse`, `KeyPath`, `Load`, `WriteMeta`, `check`, `Sub`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

The key is 32 bytes as hex or base64 in a file outside the data directory (`FORMMD_KEY_FILE`, or a systemd credential named `form-md.key`). `encryption.json` in the data directory holds an HMAC key-check value, never the key: a missing key with the file present refuses to start, a wrong key fails the check, and a key with a plain database refuses so nobody encrypts half a directory by accident (use `form-md encrypt`). Every cipher key is an HKDF-SHA256 subkey with the label `form.md/<purpose>` (`db`, `wal`, `journal`, `files`, `check`); changing a label makes existing data unreadable.

### internal/crypt/stream.go · sealed files
- refers-to: internal/crypt/stream.go :: `Writer`, `Reader`, `file.chunk`, `Open`, `IsSealed`, `Seal`, `Unseal`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

Format: `FMDENC1\n`, a 16-byte salt, then 64 KiB plaintext chunks each sealed with AES-256-GCM under a per-file key (HMAC of the files subkey and the salt), nonce = chunk index, additional data = index plus a last-chunk flag so truncation and reordering fail. The plaintext size is derived from the file size, so `http.ServeContent` can seek and serve ranges. Every method is nil-safe: a nil key writes and reads plain bytes, and readers accept unsealed files so a directory being converted keeps working.

### internal/cryptvfs/vfs.go · the encrypting SQLite VFS
- refers-to: internal/cryptvfs/vfs.go :: `Register`, `xOpen`, `xRead`, `xWrite`, `encrypted`, `ctr`, `ptr`, `fp`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

A shim over SQLite's default VFS, registered once per process through modernc's libc bindings: our file struct is the method pointer, a handle into a Go map, then the underlying file. Only reads and writes are intercepted; locking, sync and shared memory go to the default VFS untouched. Database pages (4096 bytes, the default page size, assumed throughout) use XTS-AES-256 with the byte offset as tweak; partial reads and writes of the database are done a page at a time. WAL and journal page writes are recognised by size (exactly one page; journals only at offsets 4 mod 8, where record bodies sit), WAL full-frame reads during recovery decrypt their body. Frame headers stay plain, so WAL checksums of plaintext are visible. Temporary files use AES-CTR with a random per-open key; the store also sets temp_store to memory. The io methods report version 2 so SQLite never memory-maps, and SQLITE_FCNTL_MMAP_SIZE is answered with 0. `ptr` converts through `unsafe.Add` because `go vet` flags direct uintptr conversions; a 24-byte frame-header `copy` in `xWrite` is a loop because Go 1.26.0's compiler crashed lowering that memmove (`disjointTypes`).

### internal/store/store.go · opening through the VFS
- refers-to: internal/store/store.go :: `Register`, `Open`, `dsn`, `VFSName`, `HasData`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

`Open` takes the key; with one, both pools open with `vfs=formmd-crypt`. `VACUUM INTO` a plain path inherits the source's VFS; ops still names the VFS in a URI target to be explicit.

### internal/app/acme.go · built-in ACME
- refers-to: internal/app/acme.go :: `acmeManager`, `sealedCache`, `serveChallenges`; internal/app/app.go :: `Run`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

autocert answers TLS-ALPN on the main listener and HTTP-01 plus an HTTPS redirect on `FORMMD_HTTP_ADDR`. Host names must have a dot (autocert refuses `localhost`). The cache lives in `acme/` and is sealed when encryption is on. Verified with Pebble 2.8.0 using `SSL_CERT_FILE` for its root; there is deliberately no insecure switch.

### internal/ops · backup, restore, encrypt, doctor, reset-owner
- refers-to: internal/ops/backup.go :: `Backup`, `Restore`, `swapInPlace`, `unpack`; internal/ops/encrypt.go :: `Encrypt`, `sealAll`, `sealFile`, `ResetOwner`; internal/ops/doctor.go :: `Doctor`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

Backup is online: it asks a running server to save open documents (SIGUSR1, see flush_unix.go), then `VACUUM INTO` a snapshot next to the output and tars it with `files/`, `acme/`, `secret.key` and `encryption.json`, never the key. Restore refuses while the data-directory lock is held, unpacks into a stage, checks integrity with the archive's key check, then swaps: beside the directory normally, inside it on a mount point or when the parent is not writable. Every command that opens the database as root ends with `matchOwner`, because SQLite creates the WAL and shm files as the caller and the service user could then not open them. `Encrypt` on an encrypted directory only seals leftovers.

### internal/ops/lock_unix.go and flush_unix.go · lock and flush request
- refers-to: internal/ops/lock_unix.go :: `Lock`; internal/ops/flush_unix.go :: `OnFlushRequest`, `RequestFlush`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

The server holds an exclusive flock on `form-md.lock` and writes its pid there. `RequestFlush` reads the pid, sends SIGUSR1 and waits for `form-md.flushed` to carry a newer timestamp (20 s at most). Outside Unix the lock is an exclusive-create file that a crash leaves behind and there is no flush request.

### internal/doc/recover.go · stale stored text after an unclean stop
- refers-to: internal/doc/recover.go :: `Recover`, `FlushAll`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

Updates are flushed 300 ms after an edit but Markdown, refs and search text are materialised after 1.5 s; a stop in between left `doc_state.markdown` stale until the next edit. At start the server re-materialises every page whose `updated_at` is newer than `materialised_at`.

### internal/static/offline.go and the offline shell
- refers-to: internal/static/offline.go :: `offline`, `serveOffline`; internal/server/server.go :: `renderDocument` (`/offline-shell`); internal/static/static.go :: the `/sw.js` CSP
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

`/offline.json` lists the built assets (core = what index.html references plus the preload lists). `/offline-shell` renders the signed-in document with `data-shell="offline"` and no route or page. `/sw.js` needs its own CSP with `connect-src 'self'`; under the default `default-src 'none'` every fetch from the worker failed.

### internal/static/localize.go and internal/i18n · German on the server
- refers-to: internal/static/localize.go :: `localize`, `translate`; internal/i18n/i18n.go :: `T`, `Has`, `LoadFS`, `UserLang`; embed.go :: `Catalogs`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

The client catalogs (web/src/i18n/<lang>/*.json) are embedded and merged after the Go-only mail strings. index.html text nodes and aria-label, placeholder and title values are translated once per language when their trimmed text is a catalog key; script and style blocks are skipped so the CSP hashes stay valid. Mail and push use the recipient's language, invitations the inviter's.

### internal/app/update.go · update check
- refers-to: internal/app/update.go :: `CheckUpdates`, `LatestRelease`, `Newer`; internal/app/health.go
- kind: explainer
- logged: v0.11.0 · 2026-10-09

Five seconds after start and then daily, while `update.check` is on, the server reads the latest release tag (or `FORMMD_UPDATE_URL`); `/healthz` reports `latest` only when it is newer than the running version.

### internal/app/update.go, install.sh · the latest version from formcompiler
- refers-to: internal/app/update.go :: `releasesURL`; install.sh :: `REPO`, the latest lookup, `BASE`
- kind: decision
- logged: v0.46.1 · 2026-10-22

Releases now live on formcompiler's release page (`nodemode-ai/formcompiler`), shared by every form* app, so GitHub's "latest release" of that repository may be another app. The check and the installer therefore read `form.md-updates/latest.json`, a rolling release formcompiler keeps with the newest version, in the same shape the releases API answered (`{"tag_name":"vX.Y.Z"}`), so `fetchTag` and the installer's sed are unchanged. Downloads come from the `form.md-vX.Y.Z` release; asset names are unchanged. formcompiler must upload `latest.json` (and `install.sh`) to `form.md-updates` when it publishes.

```text
const releasesURL = "https://api.github.com/repos/nodemode-ai/form.md/releases/latest"
REPO="nodemode-ai/form.md"
  VERSION=$(fetch_text "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name": *"\(v[0-9][0-9.]*\)".*/\1/p' | head -n 1)
BASE="${FORMMD_DOWNLOAD_URL:-https://github.com/$REPO/releases/download/$VERSION}"
```

Verified: go vet ./internal/app and go build ./... clean; sh -n install.sh; the installer's sed reads v0.46.1 from `{"tag_name":"v0.46.1"}`. Not run: a check against formcompiler (no feed yet).

### internal/tunnel · the Cloudflare tunnel
- refers-to: internal/tunnel/tunnel.go :: `Service.Start`, `Stop`, `supervise`, `watch`, `Middleware`, `binary`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

A supervised `cloudflared` child (PATH or `FORMMD_CLOUDFLARED`): quick mode points it at the local listener and reads the trycloudflare.com address from its log; token mode passes the token as `TUNNEL_TOKEN` so it never shows in the process list. Exits restart with backoff up to a minute; shutdown stops it (the module is a Stopper). While it runs, a request from loopback that carries `Cf-Connecting-Ip` is treated as arriving over TLS from that address (`r.TLS` set, `RemoteAddr` replaced), so the origin check, secure cookies and rate limits see the public side. Once stopped the header is ignored.

### internal/mail/oauth.go · Gmail and Microsoft Graph sending
- refers-to: internal/mail/oauth.go :: `Providers`, `OAuth.Start`, `Finish`, `accessToken`, `send`; internal/admin/admin.go :: `mailConnect`, `mailCallback`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

`mail.mode` gmail and graph had settings but no sender. An admin saves a client ID and secret, then opens `/api/admin/mail/connect` (session only), which redirects to the provider with PKCE and a 15-minute single-use state; the callback stores the refresh token sealed and the account from the ID token. Access tokens are cached until a minute before expiry; a rotated refresh token is saved. Gmail takes the MIME message base64url in JSON, Graph takes it base64 as text/plain. Verified against a stub provider, not against Google or Microsoft.

### internal/ops/module.go, memory.go · browser backup and memory sizing
- refers-to: internal/ops/module.go :: `Module.Mount` (`GET /api/admin/backup`); internal/ops/memory.go :: `SizeMemory`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

The owner downloads the same archive `form-md backup` writes, from a browser session only (tokens are refused); open documents are flushed in-process first and the temporary folder in the data directory is removed after streaming. Without `GOMEMLIMIT`, a cgroup memory limit sets Go's soft limit to 90 percent of it.

### internal/server/server.go · automatic HTTPS from Instance settings
- refers-to: internal/server/server.go :: `Build` (`https.auto`, `https.domain`)
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

With no TLS in the environment, `https.auto` plus `https.domain` turn on ACME at the next start and move the default loopback listener to `:443`. A non-default `FORMMD_ADDR` is kept as given.

### deploy/fail2ban · the shipped filter
- refers-to: deploy/fail2ban/form-md.conf, form-md.local; internal/auth/service.go :: `authFailure`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

The filter matches the `form-md auth failure` log line (password, second factor and bad token) from the systemd journal; the address is the client address as the server sees it, so behind a proxy turn on `net.trust_proxy`.

### internal/crypt/stream.go, internal/store/store.go · strict sealed reads
- refers-to: internal/crypt/stream.go :: `ErrNotSealed`, `Key.Reader`; internal/store/store.go :: `Open` (mode 0600, `PRAGMA page_size`)
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

With a key, a reader refuses a plain file instead of passing it through, so a file that skipped encryption (copied in by hand, or left from before `encrypt`) is never served as if it were fine; `doctor` counts such files and `encrypt` seals them. `sealFile` reads with `os.Open`, not through the key, so it is unaffected. The VFS encrypts in fixed 4096-byte units, so the store checks `PRAGMA page_size` on open and refuses any other size rather than corrupt it. The database file is created 0600 and chmodded on every start, and `encrypt` chmods its `VACUUM INTO` copy before the rename, because SQLite creates files with the process umask.

### internal/ops/encrypt.go · temporary leftovers
- refers-to: internal/ops/encrypt.go :: `sealAll`, `EncryptReport.Removed`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

`sealAll` walks `tmp/` as well as `carriedDirs`. Dot-prefixed files there (`.upload-*`, `.import-*`, `.seal-*`) are temporaries of a write that never finished; with the lock held nothing will rename them into place, so they are deleted rather than left as plain copies.

### internal/collection/cache.go · stale snapshot after a schema change
- refers-to: internal/collection/cache.go :: `cache.gen`, `cache.get`, `bump`
- kind: bug-context
- logged: v0.11.0 · 2026-10-09

`get` loads a snapshot outside the lock. A schema change or row refresh landing while that load ran used to find nothing to update (`setSchema` and `refresh` only touch a cached snapshot), and the load then cached what it had read before the change, so `GET /api/collections/{id}` kept serving the old schema until the next eviction. Every invalidation now bumps `gen`; a load that sees `gen` move retries (up to three times, then returns its result uncached).

## Phase 12 · visual data views

### internal/collection/chart.go · new kinds, dots and picks
- refers-to: internal/collection/chart.go :: `chartKinds`, `singleSeries`, `ChartInput.Pick`, `chartDots`, the limit block
- kind: explainer
- logged: v0.12.0 · 2026-10-09

Area, radial, histogram, compare, heatmap and calendar reuse the bucket and lane aggregation; only the drawing differs, and `singleSeries` drops the series grouping for the kinds that have one. Gauge is a number. A dot plot skips aggregation and returns each row's value with the first x bucket it falls in (rows in several buckets, as with multi-selects, appear once). A pick runs the same bucketing and returns the ids in the bucket (and lane) named by the keys the client drew, capped at 500, so the drill-down list always matches the mark. Calendar charts lift the bucket ceiling to 1,100 so three years of days fit.

### internal/collection/query.go · weekday, hour and explicit hidden
- refers-to: internal/collection/query.go :: `groupKeys` (`weekday`, `hour`), `ViewProp.Hidden`, `IsHidden`
- kind: bug-context
- logged: v0.12.0 · 2026-10-09

`weekday` keys are `d0` to `d6` (Sunday is 0) ranked from the person's first day of the week; `hour` keys are `h00` to `h23`. `ViewProp.Hidden` was a plain bool with `omitempty`, so the client's explicit `false` (shown on a card view, where the default is hidden) never reached storage and shown properties vanished after a reload; it is a pointer now and `IsHidden` reads it.

### internal/store/migrations/0024_view_types.sql · widening a CHECK
- refers-to: internal/store/migrations/0024_view_types.sql
- kind: warning-context
- logged: v0.12.0 · 2026-10-09

SQLite cannot alter a CHECK, so the table is rebuilt inside the migration's transaction. Foreign keys are on and cannot be turned off inside a transaction, so dropping the old table cascades into `form_links` and `calendar_feeds`; both are copied to temp tables first and put back after the rename. Any later table that references `collection_views` must be added to this dance if the table is ever rebuilt again.

## Phase 13 · context for agents

### internal/contextpack/policy.go · one policy for the skill and the server
- refers-to: embed.go :: `ContextSkill`; internal/contextpack/policy.go :: `LoadPolicy`, `ParsePolicy`, `Validate`; internal/server/server.go :: `Build`
- kind: explainer
- logged: v0.13.0 · 2026-10-09

`.claude/skills/contextual-compression/policy.json` is embedded into the binary and parsed at start; a file that breaks its rules stops `Build` with the list of problems, and `tools/skillcheck` runs the same validation in `make check`. The skill's prose quotes key names, never numbers, so the agents reading the skill and the server packing context cannot drift apart. `knowledge.kinds` must equal the list in the `knowledge` CHECK of migration 0025; widening it needs a table rebuild like 0024.

### internal/contextpack/pack.go · how a pack is filled
- refers-to: internal/contextpack/pack.go :: `Service.Pack`, `packing.passages`, `Policy.compress`, `packing.since`
- kind: explainer
- logged: v0.13.0 · 2026-10-09

Sections run in policy order. Each gets its share of the character budget (tokens times `chars_per_token`) plus whatever earlier sections left unused; a required section may take everything still free, and its overspend comes off the next. Rules are never cut. Passages come from `search.Passages` (any word, not all words) and are scored by the six weighted signals normalized by the sum of the weights, so `min_score` is a fraction; full-text rank is relative to the best candidate. A focus page goes in whole when it fits, else as heading-by-heading digests, else as an outline; a page included whole is not repeated as passages. Delta mode keeps only passages and related pages changed after the cutoff, which is an earlier pack of the same person, a time, or the agent's own last pack, clamped to `delta.max_hours`. Every pack is logged in `context_packs` with its sources so a delta can start from it.

### internal/contextpack/bank.go · knowledge, access and decay
- refers-to: internal/contextpack/bank.go :: `active`, `visible`, `Record`, `verdict`, `effective`, `rank`
- kind: warning-context
- logged: v0.13.0 · 2026-10-09

An item whose source page the reader cannot open is dropped before ranking, so knowledge never leaks a private page. Recording text at or above `duplicate_similarity` to an item of the same kind confirms that item instead; between the conflict and duplicate lines with the same subject it is recorded and returned as a conflict. Effective confidence halves every `half_life_days[kind]` since the last confirmation; items under `confidence.floor` are hidden, a contradiction that reaches the floor retires the item. Similarity is Jaccard over stemmed words without stopwords; single digits count as words because "3 attempts" and "5 attempts" are different facts.

### internal/mcp/tools_context.go · brief results and undo
- refers-to: internal/mcp/tools.go :: `Tool.Brief`; internal/mcp/tools_context.go :: `knowledgeRecord`, `knowledgeConfirm`; internal/contextpack/undo.go
- kind: explainer
- logged: v0.13.0 · 2026-10-09

Brief tools return their structured result as `structuredContent` but leave it out of the text, because the text already carries the rendered pack and doubling it would spend the budget the pack exists to save. Knowledge writes are recorded as `knowledge` steps of the agent run: undo deletes a recorded item or restores the previous confidence, counts and retirement of a confirmed, contradicted, superseded or retired one.

### cmd/form-md/bridge.go · the stdio bridge
- refers-to: cmd/form-md/bridge.go :: `bridge`, `forward`
- kind: explainer
- logged: v0.13.0 · 2026-10-09

Codex and other clients that start a command speak MCP over standard input and output, one JSON message per line. The bridge forwards each line to `/mcp` with the token, up to four at a time, and writes each answer back as one line; notifications get no answer. When a message carries `_meta` with a protocol version, the bridge sets `MCP-Protocol-Version`, `Mcp-Method` and `Mcp-Name` (base64-wrapped when not plain ASCII) because the 2026-07-28 transport refuses requests without them. Transport failures come back as JSON-RPC errors for the request's id, never as broken lines.

## Phase 14 · agent harness

### internal/claudecode/terminal.go · terminals
- refers-to: internal/claudecode/terminal.go :: `Terminals`, `Session.pump`, `Session.Attach`
- kind: explainer
- logged: v0.14.0 · 2026-10-16

Each terminal is a PTY (creack/pty, MIT) running the login shell, or Claude Code, in a folder; the reader goroutine keeps the last 256 KiB as scrollback so a reattached tab (reload, second window) replays its screen. Subscribers get chunks on buffered channels and a slow one drops chunks rather than stalling the shell. `gen` invalidates the pump of a killed process so a restart never mixes output. Output goes to the browser as binary WebSocket frames because a PTY chunk can end inside a UTF-8 sequence and a text frame must be valid UTF-8; the one control message, exit, is a text frame. Windows returns an error: creack/pty has no ConPTY path at this version.

### internal/claudecode/module.go · who may open a terminal
- refers-to: internal/claudecode/module.go :: `Service.enabled`, `Service.gate`
- kind: rationale
- logged: v0.14.0 · 2026-10-16

A terminal is a shell as the server's own user, so only a signed-in session of the instance owner may open one, and only when the server listens on loopback (the desktop and local-dev case) unless `FORMMD_TERMINAL=on` says otherwise; `FORMMD_TERMINAL=off` turns it off even locally. Agent tokens cannot reach the terminal routes. The WebSocket accepts loopback and Tauri origins only; the Vite proxy rewrites the origin to the backend's.

### internal/claudecode/chat.go · the chat
- refers-to: internal/claudecode/chat.go :: `chat.run`, `chatArgv`, `transcript`, `conversations`
- kind: explainer
- logged: v0.14.0 · 2026-10-16

Ported in behaviour from formlit's `cmd_chat.py`: `claude -p` with `--output-format stream-json --verbose --include-partial-messages`, form.md's MCP config and `--allowedTools mcp__formmd`, resuming the session id from the previous turn. Sub-agent events (with `parent_tool_use_id`) are skipped; text deltas, tool uses and tool results become `delta`, `tool` and `toolDone` SSE events; usage comes from `message_start` and `message_delta`, the context window from the result's `modelUsage`. The answer streams straight back on the POST rather than through the event hub, whose 128-event queue would close a subscriber on a long reply. Conversations started in Claude Code tabs live under `~/.claude/projects/<folder with non-alphanumerics as dashes>`; `transcript` reads one back for the Chat tab, skipping side chains, meta lines and tool-result echoes.

### internal/auth/apptoken.go · the in-app token
- refers-to: internal/auth/apptoken.go :: `AppToken`
- kind: rationale
- logged: v0.14.0 · 2026-10-16

Only the hash of an API token is stored, so the plain token for Claude Code inside form.md lives in memory for the process's life. On the first use after a start the old row with the same name is deleted and a new write token for all workspaces is made, so the account's token list shows exactly one "Claude Code in form.md" and revoking it there cuts the in-app agent off until the next start.

### internal/claudecode/bridge.go · window commands
- refers-to: internal/claudecode/bridge.go :: `Bridge.Run`, `Bridge.Answer`; internal/events/events.go :: `Hub.Send`
- kind: explainer
- logged: v0.14.0 · 2026-10-16

The window owns its commands, so the server only keeps the last catalogue each account's window sent and relays calls: `Run` publishes a `command.run` event with a call id to that account's sessions, waits up to a minute, and returns what the window posts to `/api/commands/result`. A credential that cannot write may still run commands whose spec says they change nothing. With no window online the call fails at once with a message telling the agent to ask the person to open form.md.

## Phase 15 · creative wishlist

### internal/pagestyle · page styles
- refers-to: internal/pagestyle/pagestyle.go :: `Clean`; internal/page/write.go :: `Update` (style); internal/workspace/workspace.go :: `Update` (page_style); internal/server/server.go :: `renderDocument` (style attrs); migrations/0026_page_style.sql
- kind: explainer
- logged: v0.15.0 · 2026-10-16

A style is five closed choices (font, size, width, spacing, align); `Clean` refuses anything else and stores an empty string for an all-default style, so the column never holds noise. A page's own style overlays the workspace default field by field. The first response for `/p/{id}` merges both and writes `data-style-*` attributes on the html element, skipping defaults, and the client writes the same attributes when it paints the page, so the first frame already has the final font and width. Fonts are system stacks in CSS, never fetched.

### workspace fonts
- refers-to: internal/pagestyle/pagestyle.go :: `CleanFonts`, `FontsCSS`; internal/workspace/module.go (GET fonts.css); internal/files/files.go :: `fontTypes`, `FontInWorkspace`; internal/static/static.go (Styles, Fonts); migrations/0027_fonts.sql
- kind: rationale
- logged: v0.17.0 · 2026-10-16

The content security policy allows styles only from this origin, so custom faces cannot be injected as an inline style; each workspace gets a small generated stylesheet instead, with one @font-face and one `data-style-font` rule per font, and the first response links it (and preloads the font file) only when the page's style uses a custom font. Font uploads are stored under the existing `workspace` purpose because `files.purpose` carries a CHECK constraint that a migration cannot widen without rebuilding the table; the upload's bytes must sniff as font/woff2, font/woff, font/ttf or font/otf, and `FontInWorkspace` checks that MIME type when a font list is saved. Families are limited to letters, digits, spaces, dots, dashes and underscores, which keeps them safe inside the generated CSS. `font-display: block` hides text for up to three seconds instead of swapping fonts mid-read. The system-font account setting strips every font preload, this one included.

### internal/site/module.go · files on freshly published pages
- refers-to: internal/site/module.go :: `fileAllowed`; internal/doc/service.go :: `LiveFile`
- kind: rationale
- logged: v0.18.0 · 2026-10-16

A public page renders from the live document, but `doc_refs` is written only when the document is materialised after its debounce, so a picture added a moment before publishing answered 404 to visitors. `fileAllowed` checks the stored refs first and then asks `LiveFile` whether any in-scope page that is loaded in memory references the file. `LiveFile` never loads a room (a page that is not in memory has already been materialised, so its refs are current) and holds the service lock while reading, in the same lock order as `unload`, so a room cannot be destroyed under it.

### internal/doc/board.go · board block
- refers-to: internal/doc/board.go :: `parseBoard`, `boardSVG`, `boardEncode`, `boardNode`; html.go, markdown.go, parse.go (board cases)
- kind: explainer
- logged: v0.18.0 · 2026-10-16

A board keeps its cards in one JSON attribute (`items`) plus a `height`, in board units 1000 wide. `parseBoard` is the single gate: at most 200 cards, positions inside the board, image cards only with an uploaded file reference, links only http or https without credentials, notes cut at 4000 bytes; anything else is dropped. The HTML is an SVG with a viewBox and one foreignObject per card, so the board scales with the column and positions need no inline styles under the public CSP. Markdown carries the board as `<!-- board:base64url(json) -->`, like buttons, and the writer notes every picture as a page file, which is what lets public pages serve them.

### internal/doc/embed.go · creative providers
- refers-to: internal/doc/embed.go :: `providers`
- kind: explainer
- logged: v0.18.0 · 2026-10-16

Canva uses the design's `/view?embed` address, Behance `/embed/project/{id}`, Sketchfab `/models/{uid}/embed`, Pinterest the `assets.pinterest.com/ext/embed.html?id=` widget page and Apple Music the `embed.music.apple.com` host with the same path. The editor's table in `web/src/engine/doc/schema.ts` must list the same patterns.

### internal/doc/remote.go · remote pictures imported after writes
- refers-to: internal/doc/remote.go :: `importRemote`, `SetRemoteImporter`; internal/doc/service.go :: `Write`; internal/doc/blocks.go :: `Apply`; internal/server/server.go (wiring to files.Import)
- kind: rationale
- logged: v0.20.0 · 2026-10-16

The client imports remote media only while a writable editor has the page open, so pages written by agents or the API kept remote pictures, which public pages and exports render as links. After a successful write the server imports up to 20 remote image srcs in a goroutine, as the writing principal (so the usual file authorization applies), and swaps them in one transaction. The fragment must be taken before `Transact`: calling `r.fragment()` inside a transaction locks the ygo document again and deadlocks the room. The importer is a function set from server.go so `doc` does not import `files`.

### internal/doc/blocks.go · person_editing guard
- refers-to: internal/doc/blocks.go :: `room.personIn`, `personTyping`, `editor.guard`, `replace`, `delete`; internal/doc/service.go :: `Write` (replace mode)
- kind: rationale
- logged: v0.21.0 · 2026-10-16

Inserts merge with typing, but a replace deletes and recreates the block, so it can lose keystrokes. The guard applies only to non-session principals (tokens and OAuth clients, which is how agents write) so a person's own browser and the undo of an agent run are never refused. It reads the `blocks` field of every awareness entry in the room; entries leave the room when their connection closes, so a stale cursor cannot block an agent for long. An empty block id means "anyone in this page", used for a whole-body replace.

### internal/site/render.go and internal/transfer/export.go · page style on public pages and exports
- refers-to: internal/pagestyle/pagestyle.go :: `Merge`, `Style.Attrs`; internal/site/render.go :: `load` (p.style, wsStyle), page main element; internal/transfer/export.go :: `exportHTML`
- kind: explainer
- logged: v0.22.0 · 2026-10-16

The page's main element carries `data-style-*` for every non-default field of the merged style, written by the server so the first paint is styled. `Attrs` re-checks each value against the allowed sets before it reaches HTML. Since v0.23.0 uploaded fonts are served too: `scope.fontFor` resolves a page's merged font to an `f:` ref only when the workspace font list has it, `fontsCSS` writes one @font-face and one `.site-main[data-style-font]` rule per font a page in scope uses, served at `<base>/fonts.css` (the public CSP forbids inline styles), and `fileAllowed` lets exactly those font files through. The HTML export still skips uploaded fonts because its scope has no workspace font list. The export merges the workspace default itself because the export scope has no workspace id.

### internal/doc/marks.go and internal/transfer/pdf.go · marks in Markdown and PDF
- refers-to: internal/doc/marks.go :: `marksEncode`, `marksDecode`, `MarksComment`; internal/doc/markdown.go (image); internal/doc/parse.go (marks comment); internal/transfer/pdf.go :: `pdfR.marks`, `lastImg`
- kind: explainer
- logged: v0.24.0 · 2026-10-16

An annotated picture is written as its image line, a blank line and `<!-- marks:base64url(json) -->`. The parser attaches that comment to the node emitted just before it only if that node is an image, and only after `parseMarks` accepts it, so a stray comment does nothing. The PDF export renders from Markdown: each picture records where it was placed, and the marks comment that follows it is drawn in that box with fpdf lines, rectangles, ellipses, a filled arrow head and bold text, scaled from the marks' own width and height.

### internal/collection/cache.go · row updates measured
- refers-to: internal/collection/cache.go :: `snap.put`, `snap.drop`
- kind: rationale
- logged: v0.24.0 · 2026-10-16

The audit flagged the linear scan in `put` and `drop`. A binary search was tried and timed against the previous build with 5000 rows: 1000 row updates through MCP took 19.0 s against 19.2 s, so the scan is not where the time goes (about 19 ms per row update is spent elsewhere, likely in the per-row write path). The code was left as it was; the per-row write cost is the thing to profile next.

### internal/collection/templates.go · template lookup
- refers-to: internal/collection/templates.go :: `templates`; migrations pages_templates index
- kind: rationale
- logged: v0.25.0 · 2026-10-16

`Get` lists a database's row templates and runs several times per row update, so the lookup must not depend on the row count. The query starts from the workspace's template pages through the partial index `pages_templates (workspace_id, is_template) WHERE is_template = 1` and joins the few hits to `collection_rows`; `CROSS JOIN` keeps SQLite from starting at `collection_rows_collection`, which visited every row. Found with a CPU profile of a throwaway build; 3000 updates of a 5000-row database went from 53.8 s to 19.1 s.

### internal/collection/service.go · client-made row ids
- refers-to: internal/collection/service.go :: `RowInput.ID`, `clientRowID`, `CreateRow`, `createRow`
- kind: rationale
- logged: v0.26.0 · 2026-10-16

Offline clients make the row id so later edits and deletes can refer to it before the server has seen the row. The id must have the form of server ids; a repeat in the same database returns the existing row (the replay may follow a create whose answer was lost), and an id held by any other page answers 409, which also stops one database's id being reused in another. Permission checks are unchanged: the caller still needs write access to the database.

The next cost in bulk updates is permission checking (about 37 percent of a profile): every row update walks the page's ancestor chain several times. A memo of chain results within one request would cut it without caching permissions across requests.

### internal/mcp/tools_write.go · bulk row tools
- refers-to: internal/mcp/tools_write.go :: `updateRows`, `addRows`, `addsOptions`
- kind: rationale
- logged: v0.27.0 · 2026-10-17

`update_rows` reads every row it was given with one `Query` by ids before the loop, both to check that each row belongs to the database and to capture the old values for the run's undo; write access is still checked per row by `UpdateRow`. Both bulk tools re-read the database description only when a row touched an option-bearing property, because the next row's option names must resolve to options the previous row may have just added. Together with the template lookup fix, 3000 updates of a 5000-row database went from 53.8 s (v0.24.0) to 8.6 s.

### internal/pagestyle · saved styles
- refers-to: internal/pagestyle/pagestyle.go :: `Preset`, `CleanPresets`, `ParsePresets`; internal/workspace/workspace.go (StylePresets); migrations/0028_style_presets.sql
- kind: explainer
- logged: v0.25.0 · 2026-10-16

A saved style is a name and a `Style`; each one goes through `Clean`, names are unique ignoring case (the later duplicate is dropped), and a workspace keeps up to 24. Choosing one replaces the page's own style with it rather than merging, so a preset always looks the same.

### internal/claudecode/bridge.go · CommandSpec decode
- refers-to: internal/claudecode/bridge.go :: `CommandSpec.UnmarshalJSON`
- kind: rationale
- logged: v0.20.0 · 2026-10-16

A catalogue entry without `mutates` decodes as true, matching the client default, so a missing flag can never let a read-only credential run a command.

### internal/collection/module.go · rows on the collection read
- refers-to: internal/collection/module.go (GET /api/collections/{id}, `rows`)
- kind: rationale
- logged: v0.19.0 · 2026-10-16

The first page of a table or list view stays at 100 rows for the window, which loads the rest as it scrolls. `rows` (clamped to 1000, the query ceiling) exists for the offline keeper, which needs one cacheable GET per view because the service worker cannot cache the POST queries the table uses for later windows.

### internal/family/family.go · form family bridge
- refers-to: internal/family/family.go (New, probe, Route, Module), internal/mcp/tools_family.go
- kind: rationale
- logged: v0.28.0 · 2026-10-17

formlit and formvis publish no descriptor and know nothing of form.md, so form.md reads what each already serves: formlit's `/api/health` and formvis's `/version` for the version, both apps' `/api/mcp/status` for the MCP endpoint, then `tools/list` on it. The `MCP-Protocol-Version: 2025-11-25` header is required by formlit for anything but initialize; the two identity headers are the ones each sibling logs callers by. Lookups are loopback-only (configured bases and reported endpoints alike), carry no credentials, wait 2 s, follow no redirects and are cached 30 s, so an agent asking repeatedly does not hammer a sibling and the route can never become an SSRF hop. form.md does not relay sibling tool calls: each sibling asks for consent in its own window, and a relay would hide which agent is calling. Routing is a plain keyword score (product vocabulary x3, plus one per word matched in each live tool's name and description) with a stopword list so words like "the" or "add" do not match every tool description. A configured entry that is not loopback falls back to the default base rather than failing, so a typo never points lookups off the machine.

### tools/bundlecheck · the up-front budget
- refers-to: tools/bundlecheck/main.go; Makefile (`web`)
- kind: rationale
- logged: v0.35.0 · 2026-10-17

The budget was a number in the build notes (250 KB at v0.9.0) that nobody measured, and the up-front script grew to 261.7 KB by v0.33.0 unnoticed. The check sums every `/assets/*.js` that `dist/index.html` loads or modulepreloads, gzipped with Go's default level, and fails `make build` (and so CI) above 260 KB. Go's gzip comes out about 1 KB larger than the `gzip` command on the same files, so this tool's number is the reference. 260 KB was chosen at v0.35.0 with the build at 255.1 KB, after the catalogs, the library view and the picker dialogs left the entry; what remains is the editor (ProseMirror, Yjs, the block node views) that the first page needs. `build_app` does not run it: a size check is a development gate, not an install step.

### internal/contextpack/pack.go · the Form family note
- refers-to: internal/contextpack/pack.go (FamilyHint, Pack, Render), internal/family/family.go (Suggest, Tuning), policy.json `family`
- kind: rationale
- logged: v0.29.0 · 2026-10-17

The note sits outside `sections` on purpose: giving it a share would take budget from every pack, while it appears only for picture work and is a few lines long; its characters are still added to `used_tokens`. `Suggest` checks the task against the siblings' vocabularies before any network call, so ordinary document tasks never wait on a sibling, and it drops a sibling that does not beat form.md's own score, so mixed tasks ("shot list for the album") stay in form.md unless the picture side dominates. The note goes through the caller's untrusted frame because the tool names in it come from the sibling. The weights, timeout and cache moved from constants into `policy.json` so the skill and the server agree, as the rest of the pack does.

### internal/auth/service.go · per-credential revoke
- refers-to: internal/auth/service.go (OnCredentialRevoke, CredentialRevoked, EndSession), internal/auth/account.go (handleDeleteToken, handleDeleteSession), internal/oauth/oauth.go (revokeGrant, revoke), internal/events/events.go, internal/doc/service.go and internal/claudecode/module.go (CloseCredential), internal/server/server.go
- kind: rationale
- logged: v0.30.0 · 2026-10-17

Before this, only a whole-user revoke closed live connections, and terminal attachments were not closed even then: a session signed out from another device kept its event stream, its sync socket and a live shell until the browser closed them. Every principal already carries one `CredentialID` (the session id, the API token id, or the OAuth grant id), so each revoke path names the id it removed and the three connection owners close what was opened with it. Session deletes use `DELETE ... RETURNING id` so the ids closed are exactly the rows removed, including "sign out other sessions". Revoking one OAuth access token closes its grant's streams too: they are keyed by grant, and the client reconnects with a fresh token if the grant still stands. Terminals are only detached, never killed, because the shell belongs to the owner, not to the session. Cancelling the attach context closes the socket at once (coder/websocket closes on a cancelled read), so no close frame is sent; the client sees the drop and its reconnect is refused.


### internal/auth/service.go · expiry closes live connections
- refers-to: internal/auth/service.go (SweepSessions, session resolution expiry branch), internal/server/server.go (sessionSweep), internal/auth/account.go (handleDeleteSession), internal/ops/encrypt.go (ResetOwner)
- kind: rationale
- logged: v0.39.0 · 2026-10-17

The v0.30.0 revoke covered sign-out and deletes but not expiry: a session that ran past `auth.session_days` kept its event stream, sync socket and terminal attachment, because the sweep deleted rows without naming them and ran only every 30 minutes. The sweep now uses `DELETE ... RETURNING id`, runs on its own one-minute ticker, and passes the ids to `CredentialRevoked`; the lazy expiry delete on a request does the same. `handleDeleteSession` runs the hooks before returning a row error, so ids already removed are still closed. `admin reset-owner` runs in another process and cannot reach the server's hooks, so it takes the data directory lock and refuses while a server runs.

### internal/family/family.go · sibling answers are cut down
- refers-to: internal/family/family.go (sameHost, toolName, clip, probe, Route, Mount)
- kind: rationale
- logged: v0.39.0 · 2026-10-17

A sibling's answers reach agents inside `context_pack` and `family_route`, so they are treated as input from another program, not as trusted text. The reported MCP endpoint must sit on the host and port form.md looked the sibling up at, so a process on another loopback port cannot be named as the sibling's server. Tool names outside `[A-Za-z0-9_.-]{1,64}` are dropped because they are printed as identifiers an agent may call; versions are cut to 32 runes and descriptions to 200 runes so a byte cut never leaves broken UTF-8. The descriptor builds its URLs with `BaseURL`, which honours `instance.public_url`, and is sent `no-store` because it changes with the proxy and settings.

### internal/oauth/oauth.go · access-token expiry closes the grant's streams
- refers-to: internal/oauth/oauth.go (ExpireAccess, resolve, Purge), internal/server/server.go (sessionSweep)
- kind: rationale
- logged: v0.39.1 · 2026-10-17

Streams opened with an OAuth access token are keyed by grant, not by token, so closing on each token's expiry would cut a client that already refreshed and opened its streams with the new token. `ExpireAccess` runs on the one-minute sweep, deletes expired access tokens with `RETURNING grant_id`, and revokes a grant's connections only when that grant has no unexpired access token left. A stream opened with an old token therefore lives on while the client holds a fresh one for the same grant; that is the same principal with the same scope and workspaces, so nothing is reachable that the live token could not reach. Refresh tokens are left to `Purge`, since deleting them does not end a connection.

### internal/family/family.go · one lookup per sibling at a time
- refers-to: internal/family/family.go (Service.flight, probe)
- kind: rationale
- logged: v0.39.2 · 2026-10-17

Every `context_pack` with picture words and every `GET /api/family` probes both siblings when the 30-second cache is cold, and an agent fanning out calls could start one lookup per call against a sibling that answers slowly. `flight` holds a channel per sibling while a lookup runs; later callers wait on it (or on their own context) and then read the cache. golang.org/x/sync's singleflight would do the same but is not a dependency, and the loop is short. A lookup whose caller's context ended is not cached, since its "not running" would be wrong for the next 30 seconds.

### internal/auth/apptoken.go · the in-app agent token
- refers-to: internal/auth/apptoken.go (AppToken), internal/claudecode/module.go (claudeArgv, the chat route)
- kind: rationale
- logged: v0.39.2 · 2026-10-17

The token was cached in a `sync.Map` for the life of the process with no check, so revoking it in Account settings cut the in-app agent off until a restart, and two Claude tabs opened at once could each mint a token, leaving the cache holding the one the database had already deleted. A mutex now serialises minting, and a cache hit is checked against `api_tokens` by hash; a missing row mints a new token under the same name. The map holds one string per owner who used the agent, so it needs no pruning.

### internal/collection/formula/funcs.go · bounded pattern cache
- refers-to: internal/collection/formula/funcs.go (reCache, reCount, compileRe)
- kind: rationale
- logged: v0.39.2 · 2026-10-17

`test`, `match`, `replace` and `replaceall` patterns can be built from row values, so the compiled-pattern cache had no bound. It is cleared once it passes 512 entries; a clear costs at most a recompile of the patterns in use, which is cheap next to an unbounded map in a long-running server.

### internal/auth/service.go · the credential is checked again once a connection is registered
- refers-to: internal/auth/service.go (CredentialLive), internal/events/events.go (Hub.live, Handler, Mount), internal/doc/conn.go (after register), internal/claudecode/module.go (attach)
- kind: rationale
- logged: v0.39.3 · 2026-10-17

The middleware checks the credential when the request arrives, but a long-lived connection is only registered for revoke hooks a moment later, after the WebSocket handshake or the stream header. A sign-out, token delete, grant revoke or account disable landing in that gap fired its hooks before the connection was in any list, so the connection stayed open. Each of the three owners now asks `CredentialLive` after registering: the session row (unexpired), the API token row, or the grant (unrevoked, with an unexpired access token), plus the user not disabled. Any revoke after registration reaches the hooks; any before it fails this check. It costs two indexed reads per new connection. The event hub gets the check from its module's `Mount` because the hub itself has no auth service.

### internal/search/pdf.go · text of referenced PDF files
- refers-to: internal/search/pdf.go (SetPDF, pdfParts), internal/search/search.go (load, indexVersion), internal/files/files.go (PDFBytes), internal/transfer/pdftext.go (PDFText), internal/server/server.go (finder.SetPDF)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The indexer adds passages from the PDF files a page body references, found through `doc_refs` rather than `files.page_id`, so removing a PDF from the body drops its text at the next re-index and replacing it changes the body, which already re-indexes the page. The extractor is the importer's, exported as `transfer.PDFText`, so imported and uploaded PDFs read the same. Limits: 4 PDFs per page, 16 MiB read per file through a LimitReader, 200 KiB of text per page, passages split on words at `maxPassage`; the indexer is single-threaded, so one file is in memory at a time, and the extractor's own 2000-page cap still holds. Scanned PDFs have no text layer and give nothing. `indexVersion` moved to 2 so existing pages rebuild once. `PDFBytes` takes no principal because only the indexer calls it, after the page itself passed the gate.

### internal/files/files.go · the sweep reads doc_refs
- refers-to: internal/files/files.go (Sweep)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The sweep removed unattached attachment, cover and icon files once no page used them as cover or icon, so a file linked only from another page's body could go. The delete now also requires that no `doc_refs` row of kind `file` targets it. Files attached to a page are unchanged.

### internal/webhook/webhook.go · the page record in payloads
- refers-to: internal/webhook/webhook.go (Event.DataOmitted, UsePages, attach, maxRecordBytes), internal/server/server.go (hooks.UsePages)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

`page.create` and `page.update` carry `page.Meta` under `data`, the object REST returns under `page`, attached before the body is marshalled so the signature covers it. Over 64 KiB the record is dropped with `data_omitted: "size"`. Private and teamspace pages get `data_omitted: "restricted"`: a hook belongs to the workspace and its admin may not be able to read those pages. Row and comment events still carry ids only, because row values live in the collection service, not in `Meta`.

### internal/store/store.go · stale WAL files
- refers-to: internal/store/store.go (Open)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The database file was already created 0600; SQLite creates `-wal` and `-shm` with the main file's mode. A `-wal` or `-shm` left 0644 by an older version or a crash kept that mode, so `Open` sets any existing one to 0600 before opening.

### internal/order/order.go · After increments instead of halving
- refers-to: internal/order/order.go (After, bump)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

`After` took the midpoint between the key and the top of the space, which added a character every five appends. `bump` increments the last character below the top digit and truncates after it, appending a digit only when the whole key is the top digit, so growth falls to about one character per 61 appends. Keys are compared as strings, so every existing key keeps its place and no migration is needed; a key that never grows would need a fixed-width integer part and a migration. The client's optimistic `keyBetween(a, "")` still halves until the server's key arrives.

### internal/answer/web.go · the web as an answer source
- refers-to: internal/answer/web.go (webOn, search, gather, readable, scrub, systemWeb), internal/answer/answer.go (New, the answer handler, options), internal/settings/settings.go (ai.web.mode, ai.web.url, ai.web.key)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The web is opt-in twice: an admin sets a search service (off by default) and the asker ticks it per question, so no workspace sends traffic out unless both happened. Only the question is sent to the search service, squashed and capped at 300 characters, never workspace text. Result pages go through the guarded fetcher with per-page and overall caps and are reduced to readable text (script, style, nav, header, footer, aside and forms dropped); a page that fails keeps its search snippet. Web text is framed like workspace text, numbered inside `<sources>` after the workspace sources so citations share one number space, with `<sources` neutralised so a page cannot close the block, under a system prompt that says to ignore instructions in sources. The search call uses its own netguard client that allows private addresses, because a LAN SearXNG is the expected setup; it only reaches the admin's configured address and only parses JSON, while result pages keep the full guard. The key is a sealed Secret behind the existing admin settings endpoint. Connectors are not built: `internal/family` discovers sibling tools but the siblings expose no search contract (id, title, snippet, URL) and family has no `tools/call` client.

### internal/site/render.go · boards and galleries on published pages
- refers-to: internal/collection/public.go (PublicTable, PublicRow, PublicGroup, publicCover), internal/site/render.go (table, cardsHTML, cardHTML, cardBody, boardHTML, galleryHTML)
- kind: rationale
- logged: v0.41.0 · 2026-10-19

`PublicTable` carries the view type, groups and covers, and the groups come from the same `bucketise` the app uses, so a published board has the app's column order, hidden groups, hide-empty and option colours. The renderer stays server HTML with no script, which the public CSP requires. Covers follow the view's cover setting and reserve space with `aspect-ratio`. A cover taken only from a files property may be refused by the public file allow-list and show as a broken picture; not yet exercised. Calendar, timeline, list and feed views still publish as a table.

### internal/collection/service.go · grouped query offset
- refers-to: internal/collection/service.go (Query, the group branch of makeGroups)
- kind: fix
- logged: v0.41.0 · 2026-10-19

The ungrouped branch clamped a negative offset; the group branch used it as given and indexed `rows[-1]`, a panic per request behind the recover middleware. Both branches now clamp at zero.

### internal/oauth/oauth.go · a blank scope means write
- refers-to: internal/oauth/oauth.go (normScope)
- kind: decision
- logged: v0.41.0 · 2026-10-19

The v0.41.0 defect audit asked whether a client that sends no scope should get read rather than write. It is left as write: MCP clients connect without a scope and need to write, the consent screen names the scope the person grants, and the person can still choose a read-only grant. Changing it would make every scope-less agent read-only after its next sign-in; that is a product decision for the owner, not a defect fix.

### internal/claudecode · run Claude Code the way formlit does
- refers-to: internal/claudecode/claude.go (ServerName, ToolPrefix, Note, Launch, childEnv, MCPConfig), internal/claudecode/terminal.go (agentDir, halt, Restart, Scrollback, RunningClaude), internal/claudecode/chat.go (Turn, Live, subscribe, fan), internal/claudecode/module.go (openClaude, /api/claude/open, /api/claude/chat/events, terminal input, read and resize), cmd/form-md/bridge.go (autostart, launchServer), cmd/form-md/detach_unix.go, detach_other.go
- kind: rationale
- logged: v0.42.0 · 2026-10-19

`--allowedTools mcp__form-md` and the login-shell `Launch` are ported from formlit's Claude Code arguments: without the first a terminal tab asked for every tool, and the login shell lets nvm or volta installs of claude find node. The server is `form-md` everywhere because the docs, the skill and .mcp.json already used that name; a second name registered one server twice and gave the note the wrong tool names. Chat events fan out from the run goroutine, not the request, so a reload cannot orphan an answer; `Live` is replaced as a whole copy, never mutated, so snapshots stay race-free; the POST stream stays because the hub's 128-event queue drops long replies. Restart halts without closing subscribers so a second window keeps its tab, and the old pump waits on a stale generation so the killed child is reaped. A prompt typed into a running tab is `prompt + "\r"` in one write, as formlit does, behind its own endpoint so `POST /api/terminal` always creates a tab. `form-md mcp` starts a server only for loopback http with a known data directory, so a bridge launched from a random folder never creates a stray ./data; setsid lives in build-tagged files because release targets include Windows.

### internal/icon/icon.go and migration 0029 · the sparkle retired
- refers-to: internal/icon/icon.go (Normalize), internal/comment/comment.go (Reactions, canonReaction), internal/comment/pagereact.go, internal/page/write.go, internal/page/teams.go, internal/workspace/workspace.go (cleanIcon), internal/site/render.go (iconSpan), internal/doc/html.go, internal/store/migrations/0029_retire_sparkle.sql
- kind: rationale
- logged: v0.42.0 · 2026-10-19

The owner banned the three-star sparkle app-wide. Bolt replaces it for page icons and reactions because it exists in both the glyph and icon sets and is not a star; the reaction keeps its "Brilliant" label so no catalog changes. `Normalize` runs before `Valid` on every write path, so old clients and agents that send sparkle still work while `Valid` stays strict and sparkle is not an accepted name. Documents are not rewritten: the public renderer normalizes callout icons when it reads them, which leaves CRDT history alone. The migration deletes a sparkle reaction where the same person already has bolt before renaming the rest, because the primary key (target, user, icon) would otherwise refuse the rename.

## Phase 18 · desktop app {#p18}

### internal/config, internal/app, cmd/form-md · desktop mode
- refers-to: internal/config/config.go :: `DesktopKey`, `Desktop`, `Load`; internal/app/app.go :: `Run` (listener fallback, ready line); cmd/form-md/main.go :: `serve` (stdin watch)
- kind: explainer
- kind: warning-context
- logged: v0.43.0 · 2026-10-20

`FORMMD_DESKTOP_KEY` is set only by the desktop app (`src-tauri`) for the server it starts as its sidecar. With it set the server refuses any address that is not loopback or that uses TLS, and the key must be at least 32 characters. If the preferred port (8750, so agents and the stdio bridge find it at the usual address) is busy, it takes a free port instead and says so in the log. It prints `form-md desktop ready http://127.0.0.1:PORT` on standard output once it is serving; the shell waits for that exact line rather than the slog line, so an earlier log line that mentions another loopback URL can never be mistaken for it. The server reads standard input to its end and stops when the pipe closes: the shell closes it on quit, and if the app crashes the operating system closes it, so the server never outlives the app and the data lock is released cleanly. Never set the key on a server that runs on its own; its standard input under systemd is empty and it would stop at once.

### internal/auth/desktop.go · the desktop window signs in by itself
- refers-to: internal/auth/desktop.go :: `handleDesktopEnter`, `desktopOwner`, `desktopName`, `loopbackPeer`; internal/auth/users.go :: `handlePolicy`, `Me` (desktop flag)
- kind: explainer
- kind: decision
- logged: v0.43.0 · 2026-10-20

Owner's decision of 2026-10-20 (1a): the desktop app runs a private server on this computer with its owner signed in, no sign-in screen. `GET /desktop/enter?key=` answers 404 unless the key matches in constant time and the peer is a loopback address. On an empty data folder it creates the owner (name from the operating system account, email `owner@localhost`, no usable password, so nobody can sign in with a password until the owner sets one in account settings); otherwise it signs in the oldest enabled owner. A request that already carries that owner's live session gets no second session, so relaunching does not pile up sessions. It redirects to `/` with `no-referrer` and `no-store` so the key does not linger in history or a Referer. `desktop` in the policy and in `/api/me` lets the client hide Sign out, which would strand a desktop owner on a password screen.

## Phase 18 · preferences {#p18-prefs}

### internal/auth/appearance.go and users.go · the appearance preference
- refers-to: internal/auth/appearance.go :: `Appearance`, `encode`, `decodeAppearance`; internal/auth/users.go :: `Prefs.Appearance`, `userColumns`, `scanUser`, `handleUpdateMe`; internal/store/migrations/0030_appearance.sql
- kind: explainer
- logged: v0.44.0 · 2026-10-20

The client's appearance choice (light, dark or system mode, the dark and light theme profile, accent, density, contrast and the time of the change `at`) is kept per user as one JSON text column, so another device gets the same look. `PATCH /api/me` changes it only when `prefs.appearance` is present: older clients that send prefs without it leave it alone. Values are checked against small allow-lists and patterns (theme ids are lowercase letters up to 12, the accent is empty or `#rrggbb`) and refused with `bad_appearance`; the client decides which copy is newer by `at`, the server just stores it. A stored value that fails to decode reads as no preference. Still to do in `internal/server/server.go · renderDocument` (not this area's file): write `attrs["look"]` as the JSON of `u.Prefs.Appearance` when it is set, so the head script can paint a newer account look on a device whose local copy is older without a first-frame change.

## Phase 18 · finder {#p18-finder}

### internal/search/search.go · shared space filter and sort direction
- refers-to: internal/search/search.go :: `Query.Teamspace`, `Query.Dir`, `Search` (ctes, the edited and created branch), the `GET /api/search` handler
- kind: explainer
- logged: v0.44.0 · 2026-10-20

Two optional query parameters; requests without them behave as before. `teamspace=<id>` keeps pages whose top-level ancestor sits in that shared space, through a recursive `team` CTE that sits beside the `sub` CTE of `parent` in one WITH RECURSIVE clause, and widens the candidate pool like the other filters. `dir=asc` turns the edited and created sorts oldest first: the pool of matching passages is then read by ascending rowid, the mirror of the newest-first pool, and ties break on page id so pages stay in a stable order. Visibility is unchanged: every hit still goes through `pages.Filter`, the workspace check and the template exclusion, so a shared space the caller cannot see yields nothing rather than an error.

## Phase 18 · templates {#p18-templates}

### internal/templates · the template library
- refers-to: internal/templates/catalog.go :: `categoryOrder`, `categories`, `init`, `o`, `so`; internal/templates/tpl_projects.go, tpl_docs.go, tpl_meetings.go, tpl_engineering.go, tpl_product.go, tpl_marketing.go, tpl_sales.go, tpl_team.go, tpl_personal.go; internal/templates/starters.go :: `Starter.Tags`, `prop.Prefix`
- kind: explainer
- kind: decision
- logged: v0.44.0 · 2026-10-20

61 starters in nine fixed categories (Projects, Docs & wikis, Meetings, Engineering, Product & design, Marketing, Sales & customers, Team & HR, Personal & school). Each category lives in its own file as a slice; `init` appends them to the original nine in starters.go, then stable-sorts by `categoryOrder`, so ids never change and the gallery reads category by category. `Category` on a starter is the display name; the category id (projects, docs, ...) exists only in `GET /api/templates` `categories`, with counts computed once at start. Personal & school holds ten because the original reading list, places and weekly review were moved there alongside the requested personal and school jobs. Sample values follow the existing conventions: option ids for select and status, `@me` for person, `+Nd`/`-Nd` for dates relative to today, `{{date}}` in Markdown. Markdown bodies are Go raw strings; code fences are spliced in with the `fence` constant because a raw string cannot hold a backtick. Every starter was instantiated against a fresh data folder before this entry was written; a starter whose icon, option colour, view type or config the server refuses fails `POST /api/templates/use` as a whole, so re-run that check after adding one.

### internal/templates/preview.go · server-rendered previews
- refers-to: internal/templates/preview.go :: `previewFor`, `markdownHTML`, `renderPreviewBlock`, `databaseHTML`, `boardHTML`, `cellHTML`; internal/templates/templates.go :: `GET /api/templates/{id}/preview`, `UseInput.Title`
- kind: rationale
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

The document renderer in internal/doc works from a CRDT fragment and its Markdown-to-fragment writer is unexported, so previews are rendered here with goldmark (already a dependency) using its table, strikethrough and task list extensions. Raw HTML is never passed through: a high-priority HTMLBlock renderer turns only `<details>`/`<summary>` into an escaped toggle and `<!-- toc -->` into a list of the h2 headings, and drops everything else; inline raw HTML is dropped by goldmark's safe default, which also refuses dangerous link schemes. GitHub-style alerts become `.tplp-callout` with the same tone map the editor uses. Database previews show the first view only: a board grouped by its group property when the first view is a board, cards for a gallery, otherwise a table of the title plus four properties; every value is escaped. Results are cached per starter per UTC day, since `{{date}}` and relative dates change at midnight. The response also carries sections (h2 headings), views, properties and the sample row count for the gallery's detail pane. If doc ever exports a Markdown-to-HTML helper, switch `markdownHTML` to it so previews match published pages exactly. `POST /api/templates/use` now takes an optional `title` that names the new page or the copy.

## Phase 19 · template engine {#p19-engine}

### internal/templates/build.go · templates that are whole projects
- refers-to: internal/templates/build.go :: `build`, `create`, `fillDatabase`, `buildState.fill`, `dateValue`, `relationValue`, `placeholder`; internal/templates/starters.go :: `prop` (new fields), `Starter.children`, `key`, `Featured`, `Pages`, `schemaWith`, `count`; internal/templates/templates.go :: `Use`, `values`
- kind: explainer
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: example projects that arrive pre-filled. A starter can now hold `children`, created as sub-pages in list order, depth first. Anything that is referred to gets a `key`. Pages and databases are created first, with every document's Markdown held back and written at the end, so `{{db:KEY}}` (an inline view, `<!-- database:ID -->`) and `{{page:KEY}}` (a page mention, `[Title](/p/ID)`) can point at any page in the tree, including ones created later. A relation property names its target as `Collection: "@KEY"`, resolved to the created database's id; the target must be created earlier, because the schema is validated when its database is created. Relation values in rows are the titles of rows in the target, mapped to their ids as those rows are made. Dates accept the relative "+3d" form also inside `{"start","end"}` ranges, for timelines. `prop` carries display, precision, max, formula, relation and rollup fields so templates can use the full property set. Proven with a throwaway project: relation, rollup sum, formula, date ranges, inline databases and a page mention all resolved.

### internal/templates/catalog.go · checked at start-up
- refers-to: internal/templates/catalog.go :: `checkTree`, `init`, `categoryOrder` (charts, examples first)
- kind: warning-context
- logged: v0.45.0 · 2026-10-20

The server refuses to start (panics in `init`) when a template id repeats, a key repeats, a database has no view, a relation points at a key not created before it, or a placeholder names a key the template does not have. That turns a content mistake into an error at build-and-run time rather than a broken page for the person who clicks the template. Categories "Data & charts" and "Example projects" come first.

## Phase 19 · previews that draw {#p19-preview}

### internal/templates/preview_data.go · sample rows evaluated in Go
- refers-to: internal/templates/preview_data.go :: `pvTree`, `newTree`, `value`, `rollup`, `aggregate`, `match`, `keysOf`, `buckets`, `measure`, `chart`
- kind: explainer
- kind: decision
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: the chart templates are the main thing on Home, so their previews must show the charts, not a table. Previews are drawn from the starter's own sample rows without creating anything: `newTree` indexes every database in a template tree by key, `value` turns a row value into a `formula.Value` the same way internal/collection's evaluator does (relations become page values titled by the related row, rollups aggregate the related rows of the keyed sibling database, formulas compile with internal/collection/formula against the starter schema and evaluate through `pvEnv`, person values read as "You", created and edited times read as now). `chart` mirrors `Service.Chart`: the view filter and the chart filter are combined, `x` is bucketed with the same rules as `bucketise`/`groupKeys` (option order with empty options kept, status groups, checkbox, date by day, week from Monday, month, year, weekday, hour or relative, numbers by step, text by lower-cased value, "No X" last and dropped when empty), series lanes, the measure functions of `aggregateRollup`, value sorts, limit and cumulative. Filters cover empty, text, number, option, list, checkbox and simple date conditions; anything else passes. This is a copy of server logic on purpose: the real evaluator needs a store, users and a snapshot, and a preview must not touch the database. If chart bucketing changes in internal/collection, change `keysOf` and `buckets` with it.

### internal/templates/preview_svg.go and preview_views.go · miniatures
- refers-to: internal/templates/preview_svg.go :: `drawChart`, `drawBars`, `drawLines`, `drawRound`, `drawGauge`, `drawMatrix`, `drawHistogram`, `drawCompare`, `drawDots`, `calendarSVG`, `pvFmt`; internal/templates/preview_views.go :: `visualHTML`, `dashboardHTML`, `kpiSVG`, `heatHTML`, `calendarHTML`, `timelineHTML`, `mapHTML`, `graphHTML`, `galleryHTML`, `cellOf`; internal/templates/preview.go :: `databaseHTML`, `previewFor`
- kind: explainer
- kind: warning-context
- logged: v0.45.0 · 2026-10-20

A database whose first view is a chart, dashboard, heatmap, calendar, timeline, map, graph or gallery is drawn as inline SVG or plain markup at the preview page's content width (592 units). All 13 chart kinds follow web/src/extensions/database/views/chartdraw.ts and chartkinds.ts in shape and maths (nice ticks, grouped and stacked bars, monotone smoothing, donut and radial legends, gauge with target, histogram with cumulative share, compare of the last two windows, beeswarm dots, matrix and year calendars with five heat levels). Dashboards draw their first six widgets on the same four-column grid (`size` s, m, l or `wide`), KPI widgets with a sparkline and the change against the previous period. Heatmap views show this year, or the last N months for the month domain; week and day domains fall back to six months because sample dates carry no hours. Timelines show up to eleven bars on a date axis with a today line; calendars show this month; graphs lay out rows and related rows with a short deterministic force simulation; maps put pins on preview_world.go. No colour is written into the markup: marks carry `data-color` (option colours, global rules in database.css) or `data-p` (palette index), and templates.css maps them to `--accent` and `--c-*`, so previews follow the theme. Every string is escaped, nothing carries a script or event handler, and table, board and gallery previews are capped (12 rows, 4 cards a column, two rows of cards) so large sample sets stay small. Cached per starter per UTC day as before; a large project renders in a few milliseconds.

### internal/templates/preview_world.go · world outline
- refers-to: internal/templates/preview_world.go :: `worldPath`, `worldW`, `worldH`
- kind: decision
- logged: v0.45.0 · 2026-10-20

The map preview needs land without fetching the client's basemap. `worldPath` is the Natural Earth 1:110m admin-0 outline the client already ships (web/public/maps/world-110m.json, public domain), converted from its Mercator frame to equirectangular at two units per degree (latitude 84 to -60, Antarctica dropped), simplified with Douglas-Peucker at two units and small islands removed: about 7.7 KB. Pins use the same projection and the view box zooms to the pins.

### internal/templates/preview_project.go and preview_diagram.go · example projects
- refers-to: internal/templates/preview_project.go :: `PreviewNode`, `treeOf`, `docHTML`, `inlineHTML`; internal/templates/preview_diagram.go :: `diagramHTML`, `flowSVG`; internal/templates/preview.go :: `Preview.Pages`, `Preview.Databases`, `Preview.Tree`, `Preview.Featured`
- kind: explainer
- logged: v0.45.0 · 2026-10-20

A document preview resolves the template placeholders: `{{page:KEY}}` becomes a link labelled with the page's name and `{{db:KEY}}` becomes the inline database drawn with the same miniatures (the first eight; later ones show their name only). Mermaid fences become a drawn flowchart when they are `flowchart` or `graph` (nodes, labelled edges, back edges dashed, layered by longest path); other diagram kinds show their kind and the first lines of their source. The preview JSON gains `tree` (every page and database under the root with icon, depth, row count and first view), `pages`, `databases`, `rows` (sample rows in the whole tree) and `featured`; the old fields are unchanged.

## Phase 19 · example projects A {#p19-examples-a}

### internal/templates/tpl_examples_a.go · seven pre-filled projects
- refers-to: internal/templates/tpl_examples_a.go :: `exampleStartersA`, `xaLaunch`, `xaStartup`, `xaMarketing`, `xaSales`, `xaEngineering`, `xaSuccess`, `xaResearch`
- kind: explainer
- kind: decision
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: projects "already pre-filled with things so people can see what is possible". Seven of the fourteen live here: product launch HQ (Lanternfish Software), startup operating system (Fernway), marketing analytics (Tidewater Goods), sales and revenue (Ridgeline Software), engineering team (Harbor Tickets), customer success (Lighthouse Analytics) and research lab (Coastal Acoustics Lab). Each is a doc home page that tells the story, links its pages and embeds its most visual databases; the embedded database's first view is the one meant to be seen there (a dashboard, timeline, map, graph or chart), and every database also has a table. The large row sets are generated by plain Go loops at package init from small fixed tables and `xaNoise` (a deterministic integer hash, so every install gets the same numbers). Sums the documents quote (sign-ups, MRR, runway, pipeline, funnel counts, NPS, words written) are computed from those same rows and injected with `xaFill`, so the pages and the charts always agree. Monthly rows use `xaMonthAgo` (k times 30.4375 days back), which keeps one row per calendar month as long as the template is used between roughly the 4th and the 26th; near a month boundary one month can show two rows and its neighbour none. All helpers carry the `xa` prefix to stay clear of tpl_examples_b.go.

### internal/templates/tpl_examples_a.go · working around engine and client limits
- refers-to: internal/templates/tpl_examples_a.go :: `xaCards`, `xaThisMonth`; internal/templates/build.go :: `Service.create`, `relationValue`; internal/templates/catalog.go :: `checkTree`; web/src/extensions/database/props.ts :: `formatNumber`; web/src/extensions/database/views/kpi.ts :: `drawKpi`
- kind: warning-context
- logged: v0.45.0 · 2026-10-20

Relations in a template are one-way and point only at a database created earlier, so a rollup lives on the later database: milestones list their tasks, objectives list their key results, sprints list their issues. A database cannot relate to itself (`schemaWith` runs before the page exists and `checkTree` rejects the own key), so the research lab's citation network is papers citing a separate "Classic works" database and the services graph links services to shared dependencies; supporting `@self` would need build.go to create the schema with `self` and set relation values in a second pass after all rows exist. Card views show a property only when the view lists it with `"hidden": false`, which `xaCards` writes. Boards use `hide_empty` on the group so the "No X" column does not appear. Percentages are kept as fractions rounded to two places by a formula (`round(x * 100) / 100` with format percent), because a percent or currency number without a precision prints up to eight decimals and currency always prints cents; a KPI widget draws its value under the change badge, so long currency values sit in plain number widgets (no `kpi`) and sales amounts use the comma format with "(USD)" in the name. "This month" filters use on-or-after one week ago, which matches only the newest monthly row.

## Phase 19 · example projects B {#p19-examples-b}

### internal/templates/tpl_examples_b.go · seven everyday example projects
- refers-to: internal/templates/tpl_examples_b.go :: `exampleStartersB`, `xbFinance`, `xbFitness`, `xbTrip`, `xbEvent`, `xbRenovation`, `xbCourse`, `xbCafe`
- kind: explainer
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: pre-filled projects that show what form.md does for everyday life and small organisations. Seven projects, each a doc home page that tells the story, links its pages with `{{page:KEY}}` and embeds its most visual databases with `{{db:KEY}}` (the first view of each of those databases is the one meant to be seen inline: a dashboard, map, heatmap, timeline or a table with number bars). Household money (accounts, 70 transactions, a monthly budget that rolls up its transactions against each category's budget, savings goals with rings fed by a rollup of the account balance), Health and fitness (workouts heatmap, runs with a pace formula and dots of pace by distance, training weeks rolling up runs against the plan, meals, goals with gauges), Two weeks in Japan (23 real sights with coordinates on a map, itinerary calendar and graph to places, bookings timeline, planned against paid budget, packing board with a packed-share meter), Harbour Makers Week (speakers gallery, sessions timeline, calendar and heatmap, 47 attendees on a map with a registration form, sponsors pipeline, organiser tasks board with progress meters), Home renovation (contractors, quotes, tasks with a self relation drawn as timeline dependencies, purchases, rooms rolling up labour and materials against budget, a decisions log feed), Physics 10 (students with a join form, assignments, 60 grades with a percent formula, histogram, averages, a student-by-assignment heatmap, class calendar, a syllabus with equations) and Corner Cup Cafe (suppliers on a map, stock with gauges and a reorder formula, menu margins, 60 days of sales with a KPI, compare, weekday heatmap and takings calendar). Every project uses in a fraction of a second.

### internal/templates/tpl_examples_b.go · data built in Go, dates aligned to weekdays
- refers-to: internal/templates/tpl_examples_b.go :: `xbRand`, `xbWhere`, `xbWeekday`, `xbTidy`, `xbCols`, `xbShow`
- kind: decision
- kind: warning-context
- logged: v0.45.0 · 2026-10-20

Large row sets (transactions, workouts, runs, meals, attendees, grades, daily sales) are generated at package start by a small deterministic generator (`xbRand`, a fixed seed per project), so the numbers are realistic and repeatable. Because a rollup lives on the later database, the later rows list the earlier rows by title, computed with `xbWhere` from a shared field (budget categories list their transactions, training weeks their runs, rooms their jobs and purchases), so those titles are unique on purpose. Where the weekday matters (cafe takings peak on Saturday, long runs on Saturday, lessons on school days, the festival starting on a Monday) the relative offsets are aligned to the weekday of `time.Now()` when the package starts. A server that runs for days keeps the offsets of its start day, so the pattern drifts by that many days until the next restart; nothing breaks, the busy day is just mislabelled. `xbTidy` adds `hide_empty` to every `group` so boards and grouped tables show no empty "No X" group, and `xbCols` writes a view's column order, widths and hidden columns.

## Phase 19 · data and charts templates {#p19-charts}

### internal/templates/tpl_charts.go · fifteen templates that cover every visual
- refers-to: internal/templates/tpl_charts.go :: `chartStarters`, `chartSales`, `chartAnalytics`, `chartPortfolio`, `chartFinance`, `chartSurvey`, `chartInventory`, `chartCapacity`, `chartCustomers`, `chartFitness`, `chartHabits`, `chartKnowledge`, `chartFormulas`, `chartLibrary`, `chartReport`, `chartDiagrams`
- kind: explainer
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: templates for the data visualisation side of the build, featured first on Home, so people see the full range. The "Data & charts" set is fifteen templates, all `Featured`, chosen so that together they use all 13 chart kinds (bar, hbar, line, area, donut, number, radial, gauge, histogram, dots, compare, heatmap, calendar), stacked and grouped series, cumulative and smoothed lines, gauge targets, labels and legends, week, month, weekday and day grouping, filters inside a chart, KPI widgets with sparklines and every view type (table with footer calcs, grouping, number bars and rings and formulas; board with card meters, column progress and column totals; list; gallery; calendar; timeline with date ranges; form; chart; map; feed; dashboard with small, medium and wide widgets; heatmap; graph). Relations, rollups and formulas feed charts in the portfolio (risk level formulas drive the likelihood by impact heatmap), inventory (stock status formula drives a board and a stacked bar), formula playground (rollups of formula columns drive bars, a radial and a donut) and knowledge graph (notes link to topics, places and, through `@self`, to other notes). The diagram gallery holds every Mermaid kind the bundled 11.17 renders in the sandbox (flowchart, sequence, class, state, ER, journey, Gantt, timeline, mind map, pie, quadrant, XY, sankey, git graph, kanban, radar, treemap) plus math, all five callouts and toggles. The quarterly report embeds a dashboard database and computes its headline table, tip and quarterly XY chart from the same generated rows, so the prose and the charts agree.

### internal/templates/tpl_charts.go · generated rows and their limits
- refers-to: internal/templates/tpl_charts.go :: `chartRng`, `chartToday`, `chartMonth`, `chartAgo`, `chartNames`; web/src/extensions/database/views/chartdraw.ts :: `paintSwatch`; web/src/styles/charts.css :: `[data-pal]`; web/src/extensions/database/views/graph.ts :: `readTheme`; web/src/extensions/database/views/kpi.ts :: `drawKpi`
- kind: warning-context
- logged: v0.45.0 · 2026-10-20

Rows are generated at package start by `chartRng` (xorshift with a fixed seed per template), so every install gets the same story: seasonal sales with a December peak and a July dip, weekend dips and a launch spike in traffic, a holiday gap in the habits, an illness gap in training, a crunch in team hours. Calendar months come from `chartMonth` and weekdays from `chartToday`, both taken when the package starts; a server that runs across midnight keeps those offsets until restart, so a weekend dip can drift by a day. Gauges whose target is "this month" carry a target computed at start. Known client limits seen while building, left for the client owner: series without option colours use `data-pal` 0 (the accent) and 1 (violet), which look alike under the default violet accent, so formula-driven stacked series (inventory status, invoice status) are hard to tell apart; the survey keeps its promoter group as a coloured select for that reason. A graph view reached by switching tabs paints every node grey because `readTheme` resolves option colours while the view is not yet attached; opened as the first view it is coloured. A KPI widget draws a long currency value under its change badge in small or narrow cards, so currency KPIs use medium widgets. Gallery covers need uploaded image files, which a starter cannot carry, so the galleries use `cover: none`.

### internal/templates · self relations, page and database counts, diagram fences
- refers-to: internal/templates/build.go :: `fillDatabase` (second pass), `buildState.fill` (mermaid preview); internal/templates/starters.go :: `schemaWith`, `databases`, `Docs`, `Databases`; internal/templates/catalog.go :: `checkTree`, `init`; internal/doc/parse.go (FencedCodeBlock view); internal/doc/markdown.go (code_block info string)
- kind: explainer
- logged: v0.45.0 · 2026-10-20

A relation to `"@self"` or the database's own key becomes `"self"` in the schema; its row values are left out when rows are created and set in a second pass once every row of that database exists, mapped from titles. The gallery JSON carries `docs` and `databases` beside the total `pages`, so a card reads "4 pages · 5 databases" like the preview pane. A fenced code block's info string may carry a view after the language (```mermaid preview, ```mermaid code); the importer keeps it as the block's `view` and the exporter writes it back, and template content turns every Mermaid fence into the preview form so example diagrams open as drawings.

### internal/templates · independent check fixes
- refers-to: build.go :: `(*buildState).fill`; tpl_charts.go :: `chartSales`, `chartCustomers`; tpl_examples_a.go (Product launch HQ milestones, Engineering home, plans); tpl_examples_b.go (trip bookings and budget, household accounts)
- kind: fix
- logged: v0.45.0 · 2026-10-20

Tilde fences get the preview view too, so the Diagram gallery opens drawn. The Sales dashboard filters refunded orders out of every revenue chart, not only the KPI and the line, so its totals agree; a store's name no longer matches a real product. The Japan trip, flying from Heathrow, prices in pounds with whole numbers and its season note holds for any start date. Options that charted as grey (Starter, Joint, Planned) take colours; the household donut says it leaves the card out; the milestones table gives its date ranges room.

## Phase 20 · form responses stored whole {#p20-responses}

- logged: v0.47.0 · 2026-10-23

A form submission is validated exactly as before (required, per-type normalising, select options, conditional questions in `forms.go submit()`), then `createRow` stores the validated answers as one record in the new column `collection_rows.response` (`{formId, version, answers by question id, submittedAt}`, `internal/collection/response.go`) and leaves the row's `vals` empty. The row's answer columns are computed from the record: `scanRow` lays `vals` (overrides) over the record's columns, so the snapshot, and with it views, filters, sorts, formulas, exports, the API and search, sees the same values as before. The write paths that read `vals` straight from SQL (`readVals`, `eachRow`, the duplicate copy) read the effective values, and `writeVals` stores only what differs from the record (a JSON null keeps a cleared cell cleared). Rows made before v0.47.0 have an empty `response` and keep their stored values. The title answer still names the page (`pages.title`) and is also in the record.

Automations: a new trigger `response_received`, fired by `collection.Service.OnResponse` (wired in `server.go`) after the row is committed and the snapshot refreshed. The event carries the response; the trigger's filter is judged on the answers as submitted (`ResponseMatches`, a shadow row built from the record), never on stored properties. A form row no longer raises the plain row-added event for automations (`OnEvent` skips rows that have a response); a plain `row_added` automation on a database with a form still runs for a response, through `OnResponse`. Migration 0031 rebuilds `automations` for the wider trigger check (keeping `automation_runs` through a temp table, as 0024 did for `form_links`) and carries every `row_added` automation on a database that has a form view over to `response_received` with `manual: true`, so it still runs for rows added by hand. Agents (`internal/agent`) still see `row.create` for form rows.

Removed: the per-property write of form answers in `createRow` for form submissions (the `values` map from `submit()` is still built and normalised, then folded into the record).

## Phase 21 · family test suite {#p21-tests}

- refers-to: internal/server/{harness,guard,access,crdt,markdown,persist}_test.go; internal/store/migrate_test.go; internal/config/config_test.go; internal/app/version_test.go
- kind: tests
- logged: v0.47.4 · 2026-10-26

FAMILY_TEST_PLAN P1 for form.md, 30 tests run by `go test ./...` with no network and a temporary data folder each. `internal/server` builds the real server (`server.Build` plus every module mounted on an `httpx.Router`, as `app.Run` does, behind `httptest`): the desktop key (`/desktop/enter` needs the key and a loopback peer; `config.Load` refuses a key on a non-loopback address), the origin guard (unsafe methods with no bearer from another origin are refused, a bearer or no Origin passes), the `/sync` socket (another or missing Origin refused, session only), two sync clients typing into the same paragraph while an agent inserts or replaces a block through `/mcp` (they converge and the server keeps all three edits), a viewer who cannot write by REST, by token or by socket, a revoked share link or page share, a revoked token, sign-out closing the socket, markdown write and file import then export keeping headings, lists, tables and code, and edits surviving a restart. `internal/store` migrates from empty, from schema 30 with rows (migration 0031 keeps automations, runs and rows) and rolls a failed migration back. `internal/app` holds the version-site check and the macOS check that `src-tauri/Cargo.toml` never strips.

Differences from the plan wording: the plan's "desktop key only on a loopback address" is enforced in `config.Load` and, per request, by the peer address in `handleDesktopEnter`; there is no separate "Host" guard in this server, so the F1 Host table does not apply. The sync socket answers a foreign Origin with HTTP 403 before the upgrade, not a 4403 close. No new dependency: the tests use `coder/websocket` and `reearth/ygo`, already in go.mod.

## Phase 22 · public hardening {#p22-hardening}

- refers-to: internal/server/server.go :: `Build` (automatic HTTPS); internal/claudecode/claude.go :: `Direct`, `MCPConfigFile`; internal/claudecode/module.go :: `gate`, `forced`, `claudeArgv`, `/api/claude/chat`; internal/auth/service.go :: `Middleware`; internal/auth/desktop.go :: `loopbackHost`; internal/auth/users.go :: `handleSetup`; internal/ai/service.go :: `UpdateProvider`; internal/app/update.go :: `releasesURL`; install.sh
- kind: fix
- logged: v0.47.7 · 2026-10-30

Automatic HTTPS (Instance settings `https.auto` + `https.domain`) is applied right after the settings open, before any service is built, so the terminal module is given the address the server really listens on (`:443`, which `Local` reports as not local). Before, the swap ran after `claudecode.New` had captured `127.0.0.1:8750`, so a server moved to every interface still offered terminals. The desktop app (a desktop key is set) ignores automatic HTTPS and logs a warning: `config.Load` only lets a desktop key run on a loopback address without TLS, and the swap ran after that check.

The terminal and Claude Code routes keep the address test (`enabled`) and add a per-request one (`Direct`): the peer is a loopback address, the `Host` is a loopback name, the request is not TLS (the tunnel's Unix socket marks its requests TLS and sets a public peer) and carries no forwarding header (`Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `Cf-Connecting-Ip`, `True-Client-Ip`). This covers a loopback server behind a reverse proxy or the Cloudflare tunnel, where the configured address stays loopback while the server is public. `FORMMD_TERMINAL=on` skips both tests, as before for the address. Known gap: a proxy that rewrites `Host` to the loopback address and adds no forwarding header still passes; the owner decides whether the terminal should be opt-in outside the desktop app.

Claude Code is given its MCP config as a file path, not as JSON on the command line, so the owner's all-workspace app token is not visible in the process list. `MCPConfigFile` writes `<data>/agent-config/mcp-<sha256(user)[:8]>.json` with mode 0600 through a temporary file and a rename, so a rotated token replaces the old one and nothing is left half-written.

In the desktop app every request whose `Host` is not a loopback name (`127.0.0.1`, `::1`, `localhost`, `tauri.localhost`) is refused with 421 before sign-in, which closes DNS rebinding against the local server; `/api/setup` answers 404, since the desktop owner is created by `/desktop/enter` and a stranger who claimed setup first would otherwise become the owner the window signs into.

Changing an AI provider's base URL to a different address clears its sealed key unless a new key comes in the same request, so an admin cannot point the owner's key at another server and press Test. Saving the same address keeps the key.

The update check and `install.sh` read `https://dl.formai.studio/form.md/updates/latest.json` and download from `https://dl.formai.studio/form.md/<version>/`, which formcompiler's feed.yml fills on every stable release (`<app>/updates/` and `<app>/<version>/`). formcompiler's GitHub releases are private, so the old addresses answered 404 to everyone outside the account. `FORMMD_UPDATE_URL` and `FORMMD_DOWNLOAD_URL` still override them.

After review: the desktop Host guard lets through requests that arrive on the tunnel's Unix socket (`viaSocket`), since DNS rebinding can only reach the TCP listener and the tunnel is an owner's choice to share the desktop instance; the terminal still refuses those requests (`Direct` sees the TLS mark). Shells in the terminal get `FORMMD_IN_TERMINAL=1` instead of `FORMMD_TERMINAL=1`, which `forced` reads as on, so a form.md started inside a terminal no longer skips both local-only checks. `GET /api/claude` reports `enabled` with the same per-request test, so the window does not offer a terminal that every action then refuses.

Not changed: when the desktop app's preferred port 8750 is taken, `app.Run` falls back to a free port, but `claudecode` keeps `127.0.0.1:8750` from the config, so the MCP config and `FORMMD_URL` point at whatever holds 8750. Passing the listener's address back to the module is a larger change, left for the owner.

Tests: internal/server/hardening_test.go (six, each failing on v0.47.6) and internal/claudecode/claude_test.go (two); 38 in all.

## Form extensions host (API 1) {#formext-host}

- refers-to: internal/formext/formext.go :: `PortalRoot`, `Check`, `Resolve`, `Stamp`, `CSPFor`, `FileFor`, `HeadersFor`; internal/formext/module.go :: `Mount`; internal/server/server.go :: `Build` (module list); internal/mcp/tools_window.go :: `extensions_list`, `extension_command`; cmd/form-md/cli.go :: `cli` (`extensions`, `extension`), `kvParams`
- kind: feature
- logged: v0.50.0 · 2026-11-07

form.md hosts extensions made to the Form Extension Contract kit, API 1 (product id `formmd`, app name `form.md`). `internal/formext/formext.go` is a line-for-line port of the kit's `host/python/formext_host.py`: the FormPortal root (`FORMPORTAL_ROOT`, then the per-OS folder), `enabled.json` and `dev.json` under `extensions/formmd/`, the manifest checks with the Python messages word for word (Python's `repr` and `str` of the manifest values are reproduced by `repr` and `pyStr`, so a missing id reads `None`), the sort by lower-case name, the two-file `stamp` in float seconds, the CSP, and file serving that refuses anything unsafe as a relative path, any type outside the kit's list, any symlink on the way from the folder to the file, and anything that resolves outside the folder. Python's `Path.suffix` treats a dot file as having no suffix; `suffix` does the same. Ported from the kit as updated at 07:47 (lead resolution): a development extension takes its version from its manifest before any refusal, a non-object `entry` or `contributes` counts as missing, and a non-text `entry.ui` is refused with the standard message. `app.Version` without its `v` is the version `minimum_app` is compared with, so a development build reports 0.49.3 until the release bumps it.

Routes: `GET /api/extensions` (any signed-in credential; the list with `base`, the root and the stamp), `GET /api/extensions/stamp` (the stamp only, polled every 2 s by the window) and `GET /api/extensions/files/{id}/{version}/{path...}`. The file route has no sign-in: the sandboxed frame has an opaque origin and sends no cookies, and the files are the package's own. It answers 404 with no body for every refusal, replaces the API CSP that `httpx.SecurityHeaders` set with the contract CSP for HTML and turns `X-Frame-Options` from DENY to SAMEORIGIN for HTML only, so the window (same origin, `frame-src 'self'`) can frame it. The list is resolved on every file request; it is a few small JSON reads and keeps a manifest edit in a development folder live without a stamp change.

Agents: the MCP tools `extensions_list` and `extension_command` and the CLI `form-md cli extensions` / `form-md cli extension ID COMMAND key=value` run the window commands `extensions.list` and `extensions.run` through the existing window bridge (`Window.RunCommand`), so consent is enforced in the window and a call without an open window fails with the bridge's message. `kvParams` repeats the run case's key=value parsing without its number fallback (JSON already parses numbers). Known gap: `Bridge.Run` waits 60 s while a headless command may take 120 s.

No new test: the family test plan names none for this round; the verification is the browser run recorded in the sidecar (`ext-host/TEST_PLAN.md`).

Integration pass: Go's `ServeMux` answers a path with `..`, `.` or `//` with a 307 to the cleaned path, so a raw `/api/extensions/files/x/1.0.0/../../../../etc/passwd` was redirected to the app's own `/etc/passwd` route (the SPA) instead of answering 404. The module now adds a middleware that answers 404 with the contract headers for any unclean path under the files prefix, before the mux sees it. The contract headers (`nosniff`, `no-store`, CORP, `Access-Control-Allow-Origin`) are on every answer of the route, 404s included. The resolver follows the kit's wording: a manifest whose `api` is not "1", or missing, is refused with "it needs extension API {value}; this form.md offers API 1" (the kit briefly used other wording at 10:02 and went back to this line in v0.50.1 so all thirteen Form apps say the same). form.md's origin guard applies to unsafe methods only, so GET and HEAD on the files prefix already pass with `Origin: null` and no exception is needed; form.md runs as a server too, so the route is not limited to loopback. NOTICES.md's kit row is kept by hand, like the demo rows: `go run ./tools/notices` writes only the generated components and would drop all four.

## Phase 23 · header alignment {#p23-header}

### internal/pagestyle · header alignment
- refers-to: internal/pagestyle/pagestyle.go :: `Style.Header`, `allowed`, `Clean`, `Merge`, `Style.Attrs`; internal/server/server.go :: `renderDocument` (style attrs)
- kind: feature
- logged: v0.48.0 · 2026-11-03

Owner request of 2026-11-03: the page header (icon, the cover, description and comment adders, title, description, tags) sits on the left by default, with a per-page choice of left, center or right. A sixth page style key, `header`, with `left` as the default, so it follows the same path as the other five: saved per page, inherited from the workspace default, kept in saved styles, and written as `data-style-header` on the root by `renderDocument` for the first frame. `left` is skipped there and in `Attrs`, like `start` and `sans`, so a default page carries no attribute. Published sites receive `data-style-header` on `.site-main` through `Attrs`, but the site stylesheet has no rule for it yet, so published pages keep their own header layout.

## Phase 24 · date range on database views {#p24-date-range}

### internal/collection/daterange.go · a viewer's date range, ANDed with the view
- refers-to: internal/collection/daterange.go :: `DateRange`, `compile`, `isDateProp`, `strictDay`; internal/collection/query.go :: `QueryInput.DateRange`, `QueryInput.narrow`, `withinSpan`; internal/collection/results.go :: `ordered`; internal/collection/service.go :: `Query`; internal/collection/chart.go :: `ChartInput.DateRange`, `Chart`
- kind: feature
- logged: v0.53.0 · 2026-11-13

Owner request of 2026-11-13: a Today, Last 7 days, Last 30 days or custom range on any view of a database with a date property, chosen by each viewer. `POST /api/collections/{id}/query` and `/chart` take an optional `date_range`. It is compiled into one leaf filter (`within`, or `between` with `date` and `to`) and applied in `ordered` after the view's filter, as a separate test rather than by wrapping the view filter in an `and` group, because `match` stops at depth 4 and wrapping would push a deeply nested saved filter past it. So it can only narrow: the saved filter (or the request's own `filter` override, which the query route already allowed) still applies in full. `ordered` keys its cache on the compiled filter and, as for any filter, on the current minute, so a rolling range moves at midnight.

Validation is strict and runs after the read check, so a refusal says nothing about a database the caller cannot read: the property must exist and be a date, created time or edited time property of that collection; `within` must be an option `withinSpan` knows and cannot be combined with `from` or `to`; `from` and `to` must both be given as `YYYY-MM-DD` (ten characters, a real date, no time) with `from` on or before `to`. Every refusal is `400 bad_date_range`; an unknown key inside `date_range` is refused earlier by the strict decoder as `bad_json`. `between` includes both days and matches a date range that overlaps them, like the filter panel's Is between.

`within` is now `withinSpan`, a pure function of the option, the viewer's day start and the week-start preference (asked only for `this_week`), so validation and tests use the same table. Three options are added: `today` (the viewer's day), `past_7_days` and `past_30_days` (rolling whole days ending today: today and the 6 or 29 days before). They differ from the existing `past_week` and `past_month`, which start 7 days or a calendar month before today and so cover 8 days or a month and a day. Days are computed in the viewer's time zone (`users.time_zone`, else the server's), as the existing relative filters are.

Tests: `internal/collection/daterange_test.go` (the three spans in a non-UTC zone, and `compile` for date and non-date properties and every malformed shape) and `internal/server/daterange_test.go` (rows and a count chart for each option and a custom range, the range ANDed with a saved view filter on both routes, and every malformed range refused on both routes). The owner asked for tests with this change.

## Phase 25 · batch 3 security pass {#p25-batch3}

### internal/mcp · window tools announce what they can do
- refers-to: internal/mcp/tools.go :: `Tool.Acts`, `Tool.describe`; internal/mcp/tools_window.go :: `window_command_run`, `extension_command`; internal/server/mcp_window_test.go
- kind: fix
- logged: v0.54.0 · 2026-11-19

`window_command_run` and `extension_command` were announced with `readOnlyHint: true` although they run window commands that change the workspace and, for commands marked risky, cannot be undone. `extension_command` always runs `extensions.run`, which the window marks `mutates`, so it is now a write tool: a read-only credential no longer sees it in `tools/list` and is refused if it calls it by name (the server's `t.Write && !CanWrite()` checks). `window_command_run` stays listed to read-only credentials, because the window also offers commands that change nothing (opening a page, switching a view) and `Service.RunCommand` already refuses a command whose catalogue entry says `mutates` when the credential is read-only. The new `Acts` flag gives it `readOnlyHint: false` and the write annotations without the write gate. Both are `destructiveHint: true` because the window's risky commands cannot be undone.

Measured on a desktop-mode server with a read-only token and a catalogue holding one mutating and one plain command: before, 18 tools listed with both announced read-only; after, 17 listed, `window_command_run` announced `readOnlyHint: false, destructiveHint: true`, the mutating command refused, `extension_command` refused as an unknown tool. A write token still sees all 36.

The same session swept every non-GET route registered in the code (177) on a desktop-mode server. With no credential, 165 answered 401 and the remaining 12 are the sign-in, sign-up, setup, invite, public form, share unlock and OAuth endpoints, each of which needs its own secret or is closed by default (sign-up answers `signup_closed`). With a read-only token all 177 answered `403 read_only` from `Middleware`. Nothing needed changing there.

### form-md · agents install keeps the token off the command line
- refers-to: form-md :: `usage` (agents install line), `agents` case
- kind: fix
- logged: v0.54.0 · 2026-11-19

The repo has no HASHOUT_LOG at the root, so the boot script's entry is here. `./form-md agents install` passed the expanded token to `claude mcp add --header`, where it was part of that process's arguments. It now passes the literal text `Authorization: Bearer ${FORMMD_MCP_TOKEN}` in single quotes. Claude Code's MCP documentation (code.claude.com/docs/en/mcp, read 2026-11-19) says `${VAR}` in `headers` is expanded for user-scope entries in `~/.claude.json` as well as `.mcp.json`, and that only a fixed set of credential names (ANTHROPIC_API_KEY and similar) is read as empty; `FORMMD_MCP_TOKEN` is not one of them. So Claude Code needs `FORMMD_MCP_TOKEN` in its own environment when it starts, and the script says so. The check that the variable is set stays, so a user is not left with an entry that cannot connect. Codex and Cursor were never written by the script, only pointed at `examples/agents/`, whose configs already name the variable instead of the value, so they are unchanged; the help line now says that instead of claiming all three are registered.

Run with a stand-in `claude` on PATH that recorded its arguments and the process list: the arguments hold `${FORMMD_MCP_TOKEN}` and no token; before the change they held the token. A real Claude Code was not run here, so the expansion at connect time rests on the documentation.

### internal/claudecode · a terminal attaches only from the page the server served
- refers-to: internal/claudecode/module.go :: `GET /api/terminal/{id}/attach` (`websocket.AcceptOptions.OriginPatterns`)
- kind: fix
- logged: v0.54.0 · 2026-11-19

The attach socket accepted any page whose origin was a loopback name on any port (`127.0.0.1:*`, `localhost:*`, `[::1]:*`). It now accepts the page whose origin is the request's own host, which `coder/websocket` v1.8.15 always allows before it looks at the patterns (`authenticateOrigin` compares `Origin` with `r.Host`), plus `tauri.localhost`. `gate` already requires a direct loopback request, the session and the owner, so this narrows only which page may open the socket. The Vite dev server is unaffected: its `/api/terminal` proxy sets `changeOrigin` and rewrites `Origin` to the backend address, so Host and Origin match there too.

Run with headless Chrome, a desktop-mode server from source and a real shell terminal (create, attach, `echo` a marker, read it back), and a page served by a second loopback port trying the same attach with the same session: before, the Go-origin page attached and so did the other port's page; after, the Go-origin page and a page from the Vite dev server (same proxy settings as `vite.config.ts`, ports moved for the run) attach and echo, and the other port's page is refused (close 1006, no open). The Go-origin run used a page the server serves with its CSP bypassed in the browser, because the interface was not built into `web/dist` in that session; the origin the server saw was its own.

## Phase 26 · batch 5: the agent manifest and the dev proxy {#p26-batch5}

### agents/manifest.json · what form.md offers agents, from the server's own list
- refers-to: internal/server/agents_manifest_test.go :: `TestAgentManifest`, `dock`; form-md :: `agents manifest [--check]`; agents/manifest.json
- kind: feat
- logged: v0.54.0 · 2026-11-18

formadaptor reads `agents/manifest.json` at each released tag (its docs/SPEC.md, "The agent manifest", and spec/agent-manifest.schema.json). form.md had no agents sync, so the generator is a Go test beside the other server tests: `TestAgentManifest` builds the real server with `server.Build` through the test harness, signs in an owner, makes a write token and calls `tools/list` on `/mcp`, so the tool names and their order are exactly what the server lists and nothing is typed twice. With `FORMMD_AGENTS_MANIFEST=write` it writes the file; without it, it fails naming `agents/manifest.json` when the committed file differs. `./form-md agents manifest` and `./form-md agents manifest --check` run it, and CI's test job runs it with `go test ./...`. A test was chosen over a command in `tools/` because the harness already builds the whole server with a store; a command would have had to repeat that wiring.

Fields: `app` is `form.md`, the name of formcompiler's apps/form.md.json. `mcp.tools` is the write credential's list (every tool; a read-only credential sees the subset without the write tools). `mcp.read_only` is the tools announced `readOnlyHint: true`; `window_command_run` is not one of them since batch 3 (`Acts`), so the list is one shorter than what a read-only credential sees. `mcp.approval_gated` is empty: form.md gates by credential (a read-only token cannot list or call write tools, and `Service.RunCommand` refuses window commands marked `mutates`), and no tool waits for a person's Allow in the window. `propose_rules` is not gated either: it records a proposal at once, and only the rules change later when an admin accepts it. `mcp.transports` is `http` (`/mcp`) and `stdio` (`form-md mcp`, cmd/form-md/bridge.go). `skills` reads `.claude/skills/` and each skill's `sub-skills/` folders. `extensions` is `internal/formext.API`, the form.ext host API the server checks packages against (the window reports the same `api: '1'` in web/src/extensions/formext/host-bridge.ts).

`dock` is the one declared value, in the test: present, `bottom` only (web/src/styles/dock.css, `.dock` fixed to the bottom edge with a height grip, web/src/ui/agent-dock.ts), tabs `chat` (the fixed Chat tab) then the terminal tabs, `terminal` and `claude` (`info.kind`). Change it there when the dock changes.

Run: write mode, then formadaptor's `scripts/manifest.py check agents/manifest.json --app form.md` (accepted), then `--check` exit 0; in a copy of the repo outside the tree, `list_runs` renamed in internal/mcp/tools_read.go made `--check` exit 1 and name the file.

### internal/server · tests for the attach origin and the AMOLED profile name
- refers-to: internal/server/terminal_origin_test.go :: `TestTerminalAttachesOnlyFromTheServersOwnPage`; internal/server/appearance_test.go :: `TestAmoledThemeIsStoredAsTheDarkProfile`
- kind: test
- logged: v0.54.0 · 2026-11-18

Both behaviours were run first on an engine from source. Attach: a WebSocket upgrade to `/api/terminal/{id}/attach` with the owner's session answered 101 for the server's own origin and 403 for `http://127.0.0.1:1`, `http://localhost:<same port>`, `http://[::1]:<same port>` and `https://md.example.test`; the test makes the same five dials against the harness server. With the batch 3 patterns put back in a copy of the repo, the test fails on the other port and on `localhost`. `tauri.localhost` is not in the test: no desktop window could be run here. Appearance: `PATCH /api/me` with `dark: "amoled"` answered 200 and `GET /api/me` returned it; `amoled-black` answered 400 `bad_appearance` (the `lookName` rule in internal/auth/appearance.go). The test does the same.

## Phase 27 · the engine side of the shared dock contract {#p27-dock-contract}

### internal/claudecode, internal/auth · tab tokens, Codex and Cursor tabs, agent status, availability
- refers-to: internal/auth/tabtoken.go (TabTokenPrefix, TabToken, RevokeTabToken, SweepTabTokens); internal/claudecode/agents.go (DockContract, TabServer, TabTokenVar, Programs, AgentStatus, findProgram, claudeSignedIn, codexArgs, CursorConfig, TabConfigFile, SweepTabConfigs); internal/claudecode/module.go (New, tabToken, openClaude, openAgent, Available, kinds, `GET /api/dock`, `GET /api/dock/agents`, `POST /api/terminal`, `POST /api/claude/open`, `GET /api/claude`); internal/claudecode/terminal.go (Session.OnClose, stop, List, RunningClaude); internal/server/server.go (Server.Harness, boot `dock`); internal/claudecode/agents_test.go; internal/server/dock_contract_test.go
- kind: feat
- logged: v0.54.0 · 2026-11-19

The family's dock module talks to each engine through sixteen clauses (formvis `frontend/src/dock/CONTRACT.md`, module 2.0.1). This entry is what form.md's engine gained so that the later frontend port is a frontend job. Everything is added beside what the present window uses: no route, field or event the present page reads was renamed or removed.

Tab tokens (clause 11). A Claude Code, Codex or Cursor tab now gets a token of its own, a row in `api_tokens` like every other token so that attribution, last use, `CredentialLive` and the account's token list work unchanged. The plain text starts `fmd_tab_` and the stored `prefix` column is exactly `fmd_tab_` (eight characters; a personal token's stored prefix is always ten), which is how `RevokeTabToken` and `SweepTabTokens` find these rows without a schema change and without ever matching a token a person made. The row is deleted when the tab closes (`Session.OnClose`, run from `stop`, so not on Restart: a restarted tab keeps its token) and `New` deletes any left by an engine that was stopped hard, with their config files. The name is "<program> tab in form.md", which is what `whoami` and the run history show. Chat is not a tab and keeps the per-user token "Claude Code in form.md" and its `mcp-<hash>.json`.

Why Claude Code tabs keep the server name `form-md`: the entry "internal/claudecode · run Claude Code the way formlit does" records that a second name registered one server twice and gave the note the wrong tool names, and Chat to Claude Code handoff resumes a conversation whose tool calls are named `mcp__form-md__...`. So a Claude Code tab's change is only the token and the file (`agent-config/tab-<token id>.json`, mode 0600, removed with the tab). The entry the engine writes for the two new programs is `formmd_tab`, a name that cannot collide with the `form-md` entry a person may have installed for the same program with `agents install` or by hand.

Codex and Cursor (clause 4, 11). `POST /api/terminal` accepts `kind: "codex"` and `"cursor"`. The token is in the child's environment as `FORMMD_TAB_TOKEN`, with `FORMMD_MCP_URL` beside it as before; `childEnv` already drops every `FORMMD_*` of the engine's own, so a plain shell tab never has one. Codex is started with two `-c` overrides that name the URL and `bearer_token_env_var="FORMMD_TAB_TOKEN"`, so its command line holds a variable's name and nothing is written into the person's `~/.codex`. Cursor reads `.cursor/mcp.json` in its start folder: `CursorConfig` adds the `formmd_tab` entry there with `${env:...}` placeholders, keeps every other key in the file, and writes it 0600 through a temporary file. The file holds no secret, so all Cursor tabs share it; a file that is not JSON is left alone and the tab still opens. A program that is not found answers 400 `agent_missing` with `data.install`. An unknown kind still opens a shell, as before. Neither real program could be run here: what each does with the entry is by its documentation, not by observation.

Status (clause 10). `GET /api/dock/agents` answers `claude`, `codex`, `cursor`, each `{title, installed, version, install, signedIn}`, cached one minute, `?fresh=1` to look again. `install` is a command line (`Install` in claude.go is a sentence and stays for the `claude_missing` message). `signedIn` for Claude Code is true when `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` is set in the engine's environment, else what `claude auth status` reports as `loggedIn`, else null; for Codex and Cursor it is always null, because nothing cheap says. This is the only place `auth status` is run, and nothing calls the route on start or on page load. `GET /api/claude` is unchanged apart from a new `contract` field, so the present window makes no extra program call.

Availability and version (clauses 13, 14, 16). `GET /api/dock` answers `{contract, kinds, code, reason, consent}` without looking for any program: `kinds` is empty with the gate's own code (`terminal_off`, `owner_only`) and sentence when this caller may not use the dock here, `chat` alone on Windows, otherwise the five. `consent` is `credential`: form.md asks on its sign-in page and has no question in the window and no stored Ask, Allowed or Blocked, so clause 15's request fields, "once" and withdrawal have nothing to attach to. The page's boot block gains `dock` (true or false for this request, by the same gate) so a pre-paint script can know before the first request. The nearest thing to Blocked is a workspace's `agent_access: closed`, and `policy.AgentAllowed` already refuses every credential that is not a browser session there, a tab token included; that was run, not changed.

Order. `Terminals.List` iterated a map; it now returns oldest first (clause 3). `RunningClaude` returned whichever live Claude Code tab the map gave first; it now returns the newest, and `POST /api/claude/open` takes an optional `tab` id to name the one to type into.

Not changed, and why: the attach stream still ends when the process exits (clause 5 lets the module open a new channel); no `hello` frame was added, because the WebSocket's own open tells an adapter the engine answered; the exit notice is already a typed text frame, `{"type":"exit"}`, beside binary output.

Run before the tests were written: an engine from source on its own port and data folder, with stand-in `claude`, `codex` and `cursor-agent` first on its PATH. Each of the four kinds opened; the tokens were in the 0600 file or the child's environment and in no process's arguments; each answered `tools/list` on `/mcp` while its tab was open, still after Restart, and 401 after the tab closed or after the engine was stopped hard and started again; with every workspace closed to agents the tab tokens and a personal token reached no workspace while a plain shell opened; without the stand-ins the status said missing with the install lines and the two kinds answered `agent_missing`. The requests the present page makes (agent-dock.ts) were replayed and answered as before. The write-route sweep (177 routes) gave the same answer per route before and after: 166 refused with no credential and the 11 public ones, and nothing answered a read-only token.

---

## Phase 28 · one finder for four agent programs {#p28-agent-finder}

### internal/agentlookup · the family's finder, in Go
- refers-to: internal/agentlookup/agentlookup.go (Version, Programs, Order, Find, Check, ChildEnv, StartArgv, Run, ShellPath, Sentence, Answer, Forget, SystemFolders, Folders, Candidates); internal/agentlookup/session_unix.go, session_windows.go (ownSession, registryPath); internal/claudecode/claude.go (Overrides, Otherwise, Launch, childEnv, located, said, Detect); internal/claudecode/agents.go (Tabs, programOf, AgentInfo, findProgram, claudeSignedIn, AgentStatus); internal/claudecode/module.go (envFor, openClaude, openAgent, kinds, the chat route)
- kind: feat
- logged: v0.56.0 · 2026-11-19

The specification is the Python file the family's other engines copy, FormVis `backend/app/services/agent_lookup.py` at version 1.0.1. form.md is one Go program, so nothing is copied and no hash is recorded: `internal/agentlookup` is that file's behaviour written in Go, with the same version string. The program table is the same four entries (`claude`; `codex`; `cursor` as `cursor-agent` or an `agent` whose real path contains "cursor"; `antigravity` as `agy`), with the same install lines, home folders, Windows folders, macOS bundle files and the `%LOCALAPPDATA%` search for `agy`.

Order of places, as in the specification: the person's setting (form.md has none, so `Query.Setting` is nil and the record leaves it out), the override variable (`FORMMD_CLAUDE_BIN` as before, and now `FORMMD_CODEX_BIN`, `FORMMD_CURSOR_BIN`, `FORMMD_ANTIGRAVITY_BIN`), the PATH the engine was started with, the known install folders, then the person's shell PATH, asked once (`$SHELL -l -i -c`, then `-l -c`, its own session, stopped at ten seconds) and kept. Before this, Claude Code was looked for in five home folders and three system paths and the other programs only on PATH and through `command -v` in a login shell, and a program that was found but could not start was reported as not installed.

Three answers. `Check` runs `--version` the way a tab is started (through the login shell, in the child environment) and the state is `runs`, `broken` (with the last line the program wrote; a line holding "use -[v]S to pass options" is `env`'s hint and is never that line) or `missing` (with the places looked, one string each). The status fields per program are `installed` (true only for `runs`), `path`, `version`, `finding`, `how`, `looked`, `error`, `said`, beside form.md's `title`, `install` and `signedIn`. `GET /api/dock/agents` now reports four programs; `GET /api/claude` adds `finding` and `said`. The refusals `claude_missing` and `agent_missing` carry the finder's sentence; the `Install` sentence in claude.go is gone.

The child environment. `childEnv(engineURL, path)` still drops `TERM`, `COLORTERM` and the engine's own `FORMMD_*` and adds the five it added before; the rest is `agentlookup.ChildEnv`: PATH is the program's own folder, form-md's own folder, the shell PATH, the known folders that exist, then the engine's PATH, so a `#!/usr/bin/env node` script finds the node beside it. `Detect` and `AgentStatus` take the engine URL where they took a ready environment, because the environment now depends on where the program is.

Antigravity tab. `POST /api/terminal` accepts `kind: "antigravity"` and `GET /api/dock` lists it. form.md's tabs share one working folder, so the entry is written where the specification says a tab's folder file is, `<folder>/.agents/mcp_config.json`, as `formmd_tab` with `serverUrl` and the tab's own token in `headers` (Antigravity's file has no documented way to name an environment variable, which is how the Cursor entry avoids holding a token). The file is mode 0600, other entries and keys are kept, and the entry is taken out when the tab closes, only if it still holds that tab's token.

Tests never start a real program. `internal/agentlookup/testguard` gives a test binary a made-up home, a stand-in shell, a PATH of stand-ins that record each start, no system folders and none of the package manager variables; `TestMain` in `internal/agentlookup`, `internal/claudecode` and `internal/server` runs under it and prints how many times a stand-in was started.

The variable table. `config.Vars` in internal/config/config.go lists `CODEX_BIN`, `CURSOR_BIN` and `ANTIGRAVITY_BIN` beside `CLAUDE_BIN`, so `form-md help` and the wiki check (tools/wikicheck takes the known variables from that table) know the three new override variables.

Changed tests, and why: `TestAgentStatusNamesEachProgramWithItsVersionAndInstallLine` no longer sets a shell that always fails, because every start now goes through the shell; `dockStandIns` no longer sets `SHELL=/bin/sh`, whose login start reads this machine's own profile; the dock contract test expects six kinds and opens an Antigravity tab.

Seen through the engine's own handlers in the test harness with stand-ins only: four programs in the status, an Antigravity tab showing the stand-in's banner, its entry in the folder file while open and gone after close with another entry and another key kept. Not run: Windows (the registry read and `cmd.exe /c` only compile, `GOOS=windows go vet`), macOS, a fish shell, any real agent program.

---

## Phase 29 · starting and stopping cleanly {#p29-windows-start}

### internal/claudecode · each Antigravity tab has a folder of its own
- refers-to: internal/claudecode/antigravity.go (AntigravityFolder, antigravityServers, unreadable, AntigravityForget); internal/claudecode/module.go (openAgent); internal/server/antigravity_tabs_test.go; internal/claudecode/antigravity_test.go; internal/server/dock_contract_test.go
- kind: fix
- logged: v0.57.0 · 2026-11-19

Until now every Antigravity tab wrote its entry `formmd_tab` into the one shared folder (`<data>/agent/.agents/mcp_config.json`), so a second tab replaced the first tab's token there and the first tab's program lost its access, and the file in the person's own agent folder held a token. Now each Antigravity tab gets `<data>/agent-tabs/antigravity/<tab token id>/`, made mode 0700; the entry is written there, `agy` is started there (a folder sent by the page is not used for this kind, as in FormVis), and at close the entry is taken out only if it still holds that tab's token. When nothing else is left in the file, the file, its `.agents` folder and the tab's folder are removed; `os.Remove` refuses a folder that holds anything else, so whatever the program wrote there is kept. The shared agent folder's own `.agents/mcp_config.json` is never read or written by a tab any more.

A file that is not a JSON object, or whose `mcpServers` is not an object, is left as it is and the refusal is a sentence that names the file (`... is not an MCP servers file form.md can read, so it was left alone and the Antigravity tab was not opened`), answered as 400 `terminal_failed`. Before, the JSON decoder's own words were the message. A tab folder that cannot be made is refused the same way, with the system's reason, and the tab's token is revoked.

Seen through the engine's handlers in the test harness, stand-in `agy` only: two tabs open at once have two folders, two entries and two tokens that both answer `tools/list`; closing the first removes its folder, its token answers 401, the other's file is byte for byte what it was and its token still answers; after the second closes no folder is left; a file placed in the shared agent folder is unchanged throughout. Changed test, and why: the dock contract test looked for the entry in the shared folder's file and now looks in the tab's own folder and checks the shared file is untouched.

### internal/startup · a server left behind is replaced, a live one is refused with a sentence, and the server leaves with the app that started it
- refers-to: internal/startup/startup.go (ShellEnv, LockName, Record, Busy, ShellPID, holder, Claim, Watch); internal/startup/proc_unix.go, proc_windows.go, proc_other.go (Alive, Created, end); internal/startup/startup_test.go; cmd/form-md/main.go (serve); internal/ops/lock_windows.go, lock_other.go (Lock)
- kind: fix
- logged: v0.57.0 · 2026-11-19

The family's Windows start pattern (FormTools `backend/app/core/startup.py`), fitted to one Go program. What form.md had: the desktop server stops when its standard input closes (kept, unchanged); `form-md.lock` in the data folder is a kernel lock on macOS and Linux, so a dead server's lock is free at once, and a file that exists on Windows, removed at a clean stop. What was missing: a server that was killed on Windows left `form-md.lock` behind and every later start said the data folder was in use; a server still running after its app was gone was refused, never replaced; and nothing watched the app's process itself.

`engine.lock` in the data folder, beside `form-md.lock`, holds `{"pid", "started", "born", "shell", "shellBorn"}`: the server's process id and creation time, and those of the app that started it (`FORMMD_SHELL_PID`; 0 for a server started by hand, in a container or by `form-md mcp`). `Claim` runs before `ops.Lock`. No file, a damaged file, its own id or an id nobody has: taken. A live process whose creation time is not the recorded one (three seconds of slack) or cannot be read: taken, and that process is left alone, because the id was reused. The server, and its app is alive or it has none: refused with "form.md is already running on [folder] (engine process N)." and exit code 2 (the old refusal was exit code 1). The server, and its recorded app is gone: ended (SIGTERM, five seconds, SIGKILL; `taskkill /PID N /T /F` on Windows) and replaced, with one log line. A record with a process id and no creation time whose process is alive: refused, never ended. The record is written to a file beside it and renamed over it, and given up at a clean stop only if it still names this process.

A server of 0.56.0 or older writes no `engine.lock`. On macOS and Linux its kernel lock still refuses the new server (exit code 1, the old sentence) and it is never ended: nothing identifies it beyond a process id. On Windows its `form-md.lock` holds nothing at all; `Lock` there now tries to remove a lock file that exists and takes the lock when the removal works. Go opens files on Windows without delete sharing (`syscall.Open`: `FILE_SHARE_READ | FILE_SHARE_WRITE`), so the removal fails while any process holds the file and works only when its holder is gone.

`Watch` asks every two seconds whether the app's process is still there (and still the same process, by creation time) and cancels the server's context when it is not, so the server stops the way it does for SIGTERM: the store is closed and both locks are given up. `Alive` on Windows opens the process with SYNCHRONIZE and asks `WaitForSingleObject(handle, 0)`, access denied counting as alive; on POSIX it is signal 0 and, where `/proc` exists, not a zombie. `Created` is `GetProcessTimes` on Windows, `/proc/[pid]/stat` field 22 with `btime` on Linux (100 ticks a second is assumed; Go cannot ask without cgo), and `ps -o etime=` elsewhere.

What did not apply, and why. The stream guard and `keep_errors`: a Go program has standard streams that fail quietly when absent, and the server writes its log to standard error only; there is no log file to start before the lock. The started-alone branch (a double click on the engine opens the app): `form-md` is a server that is run on its own by design (`form-md serve`, the container image, `form-md mcp`), so a server with no app is not a mistake to redirect.

Seen on Linux with the built server and `sleep 300` as the stand-in app: a first server with one stand-in wrote the record and served; a second with another stand-in exited 2 with the sentence while the first kept serving; when the first one's stand-in ended, the server logged "stopped cleanly", exited 0 after 1.7 seconds and the record was gone; a server whose stand-in had just ended was ended by a new server 0.3 seconds later, which logged the replaced process id and served. Seen in the package's tests with `sleep` as the held process: a stopped process whose app is gone is killed only after the five seconds; an empty file, `not json at all`, `[1, 2]`, `{"pid": "x"}` and a process id nobody has are replaced; an unrelated live process named by a record is left running; a record with no creation time, and a server with no app, are refused. Not seen: a 0.56.0 server holding the folder against the new one, the damaged files against the built server, the whole test suite after this change (the shared build lane was held for the last twenty minutes of the session), and anything on Windows or macOS: `proc_windows.go` and `lock_windows.go` only compile (`GOOS=windows go vet`), and the `ps` reading ran nowhere.

## Phase 30 · the rest of the sprint {#p30-sprint-finish}

### internal/startup · a process that has ended but was not yet collected counts as gone where there is no /proc
- refers-to: internal/startup/proc_unix.go (procDir, stat, ended, Alive, bootTime); internal/startup/startup_test.go (TestWhereThereIsNoProcFolderAnEndedProcessNotYetCollectedCountsAsGone)
- kind: fix
- logged: v0.58.0 · 2026-11-20

The gap FormCut's macOS check found (FormCut c2c2e221), and form.md had it. `Alive` on POSIX was signal 0 and then, only where `/proc/[pid]/stat` could be read, "not state Z". A process that has ended and that its parent has not collected still answers signal 0. On Linux the second question caught it; on macOS there is no `/proc`, so such a process counted as alive. Three places asked: `gone`, which waits for a server that was just told to end (the wait ran out and the start was refused with "form.md could not stop an engine that was left running"), `holder`, which then called a server that had ended a running one, and `Watch`, which would have kept the server up beside an app that had ended.

Now, where the folder `procDir` (`/proc`) does not exist, `Alive` asks `ps -o stat= -p [pid]` and takes a state that starts with `Z` as gone (`ended`). Where `/proc` exists nothing is asked of `ps` and the answer is the one it was, except that a readable stat line now decides alone. `ps` that cannot be started, fails or runs longer than five seconds counts as "not ended", so the old answer stands. The fix sits in `Alive` and not only in the wait, as FormCut has it, because the three callers must agree; the price is one `ps` per question on macOS, where `Created` already asks `ps` for the creation time.

`procDir` is a package variable so that the test can point it at a folder that does not exist; `bootTime` reads `stat` under it too, so in the test the creation time also comes from `ps`, as on macOS. Seen on Linux in that test: a running `sleep` and the test's own process count as alive and the creation time is within ten seconds of now; after the `sleep` is killed and not collected it still answers signal 0 (the test stops if it does not, because then it would prove nothing), `Alive` says no and `gone` returns at once. `go vet` with `GOOS=darwin` and `GOOS=windows` is clean. Not seen: anything on macOS itself.

### cmd/form-md where, the root script, Antigravity in agents install and Connected apps, the panel module 2.2.1
- refers-to: cmd/form-md/where.go (where, whereTo); cmd/form-md/where_test.go; cmd/form-md/main.go (run, usage); form-md (agent_path, claude, agents install); examples/agents/antigravity.mcp_config.json; web/src/ui/account-agents.ts (snippets); web/src/dock/* (copied from FormVis 23b01889); internal/server/dock_files_test.go (dockModule)
- kind: fix
- logged: v0.58.0 · 2026-11-20

The root `form-md` script found Claude Code with `command -v claude`, so `./form-md claude` and `./form-md agents install` saw only the shell's PATH, while the server and the terminal panel use the family's finder (setting, `FORMMD_CLAUDE_BIN`, PATH, the known install folders, the login shell's PATH). `form-md where PROGRAM` is that finder run once with the same overrides the server passes (`claudecode.Overrides`) and without starting the program; it prints the path, or the finder's sentence on standard error with exit 1, and exit 2 with the four names for anything else. The script asks it through `agent_path` (the built binary, else `go run`), and runs the path it got, for Claude Code and for the Codex check. The root script has no HASHOUT of its own, so its entry is here.

Antigravity had no line in `agents install`: it now prints where its entry goes (`~/.gemini/config/mcp_config.json`, the file FormSurface's installer writes), from the new `examples/agents/antigravity.mcp_config.json`, which runs `form-md mcp` with the URL and token in its environment the way the Codex example does, since nothing says Antigravity expands variables in a remote server's headers. Account settings, Connected apps shows the same entry beside the other three.

`web/src/dock/` is FormVis's folder at 23b01889, every file copied unchanged (module 2.2.1: the guide's two sentences for a computer with Claude Code now say Codex, Cursor and Antigravity each get a button when they are installed). form.md carries no translations of the panel's sentences, so no table changed; `TestDockFolder` expects 2.2.1.

Ran: `go test ./cmd/form-md -run Where` (2 passed), and `./form-md agents install` with a stand-in `claude` named in `FORMMD_CLAUDE_BIN` and a scratch HOME: the stand-in got the two removes and the add, and the four lines were printed. No real agent program was run.

### internal/startup · the stopped stand-in is seen stopped before the claim
- refers-to: internal/startup/startup_test.go (stopped, TestAStoppedEngineWhoseShellIsGoneIsKilledAfterTheWait)
- kind: fix
- logged: v0.58.0 · 2026-11-20

On a loaded build machine `TestAStoppedEngineWhoseShellIsGoneIsKilledAfterTheWait` failed once: the stand-in ended by SIGTERM after 54 ms. The test sent SIGSTOP and called `Claim` at once; a stop signal takes effect only when the process next runs, so a SIGTERM that arrives first ends it, and the test then measured a process that was never stopped. The test now waits (up to five seconds) until the stand-in's state is `T`, read from `/proc` or from `ps` where there is none, before it calls `Claim`. What it checks is unchanged: the claim waits `endWait` and the process ends by SIGKILL.

## Phase 31 · no console window on Windows {#p31-no-console}

### internal/nowindow · every program the server starts opens no console window on Windows
- refers-to: internal/nowindow/nowindow.go (Env, Shown, Command, CommandContext), internal/nowindow/nowindow_windows.go (hide, OpenConsole, both), internal/nowindow/nowindow_other.go (the twin), internal/nowindow/walk_test.go; the callers: cmd/form-md/bridge.go, cmd/form-md/main.go (serve), internal/agentlookup/agentlookup.go, internal/claudecode/chat.go, internal/claudecode/terminal.go, internal/startup/proc_unix.go, internal/startup/proc_windows.go, internal/tunnel/tunnel.go
- kind: feat
- logged: v0.60.0 · 2026-11-20

The owner's decision D3: when the desktop app starts the server on Windows no console window opens, and nothing the server starts opens one. The desktop app starts the server through tauri-plugin-shell, which gives every sidecar `CREATE_NO_WINDOW` (2.4.1, `process/mod.rs` line 173), so the server itself already has no window; that is kept, and no file under `src-tauri` changed. The server stays a console program (no `-H=windowsgui` in the Makefile, `build_app`, `build_app.bat` or ci.yml): the same `form-md.exe` is the command-line tool, and a windowed link would silence `serve`, `backup`, `doctor` and `version` in a Windows terminal.

What was missing is what the server starts: Claude Code and the other agents (chat, terminal, the finder's checks), `cloudflared`, `taskkill`, and `form-md serve` from the MCP bridge. Every one of them now goes through `nowindow.Command` or `nowindow.CommandContext`, which on Windows set `HideWindow` and add `CREATE_NO_WINDOW` to the creation flags (kept with any flags already set). On macOS and Linux the twin does nothing, so nothing changes there. `walk_test.go` parses every non-test Go file under `cmd` and `internal` and fails on any `exec.Command`, `exec.CommandContext` or `os.StartProcess` outside this package.

`FORMMD_ENGINE_WINDOWED` is the family's switch (FormVis and FormTools name theirs the same way): unset or anything but `0`, no console. `FORMMD_ENGINE_WINDOWED=0` turns it off for one start: what the server starts is not hidden, and `serve` calls `OpenConsole` first, which, when the server has no console window (the desktop app started it), opens one and copies standard output and standard error there as well as into the pipes the desktop app reads, so the address and the failure dialog's lines still reach the app. Started from a terminal the server has a window already and `OpenConsole` changes nothing. The variable reaches the server because the plugin's command keeps the app's environment.

Ran (Linux): `go build ./cmd/form-md` for windows/amd64, darwin/arm64 and linux/amd64, 3 of 3; `GOOS=windows go vet ./cmd/... ./internal/...` and `GOOS=darwin go vet` of the touched packages clean; `walk_test.go` passed, then failed with one call in tunnel.go put back to `exec.CommandContext` (it named that file and line), then passed again. Nothing ran on Windows: no console window, its absence, or `OpenConsole` has been seen there.

`tools/wikicheck` adds `nowindow.Env` to the variables it knows, since it lives in this package and not in `config.Vars` or `cmd/form-md`; without it the wiki's Home page, which names the variable, was reported as naming one nothing reads.

## Phase 32 · the last leftovers {#p32-leftovers}

### tools/notices · the demo media and the extension kit rows come from the tool
- refers-to: tools/notices/main.go :: `listed`, the table loop in `main`; NOTICES.md
- kind: fix
- logged: v0.60.1 · 2026-11-20

`NOTICES.md` says it is generated and not edited by hand, yet four rows were added to it by hand in v0.49.3 and v0.50.0: the media of the three in-app demos (each credited in its own `CREDITS.md`) and the Form Extension Contract kit. `make build` dropped them every time it ran, and the committed file in turn kept three web packages at versions the lock file no longer installs (argparse 3.0.2, dompurify 3.4.16, markdown-it 15.0.2; the lock has 3.0.4, 3.4.17 and 15.0.3). Both sides were partly right. The rows are true (vite.config.ts copies `demo`, `demos/views` and `demos/publish` into `web/dist`, which the binary embeds, and the kit's code is in the client and the server), so they are now the tool's input: `listed` holds them as they were written, and they are printed after the Go standard library row, where they stood, as table rows only, because their terms are in the demos' `CREDITS.md` and in `LICENSE`. The versions are the generator's. `make build` now writes the committed file byte for byte.

### internal/config, internal/auth, internal/app · the server makes the window's key and gives it once
- refers-to: internal/config/config.go :: `Vars` (DESKTOP), `Load`, `WindowKeyLine`, `windowKey`; internal/auth/desktop.go :: `handleDesktopEnter`; internal/auth/service.go :: `claimMu`, `desktopClaimed`; internal/app/app.go :: `Run`; internal/config/config_test.go; internal/server/access_test.go :: `TestDesktopEntrySignsTheOwnerIn`; internal/server/guard_test.go :: `TestDesktopEnterOnlyFromLoopback`; web/tests/window/test_window.py; src-tauri/src/main.rs (see src-tauri/HASHOUT_LOG.md, window-key)
- kind: fix
- logged: v0.61.0 · 2026-11-20

The session model stays as it was: every private or changing route needs a principal (a session cookie, an API token or an OAuth token), unsafe methods without a bearer must come from the server's own origin, the desktop app answers only on a loopback host, and it has no first-run setup. What changed is how the desktop window gets its owner session: the key is now held only by the server and the desktop app's own pipe, and it is taken once. Before, the desktop app made it and handed it to the server in `FORMMD_DESKTOP_KEY`, and `/desktop/enter` took it any number of times.

Now `FORMMD_DESKTOP=1` (no secret) puts the server in desktop mode, `Load` makes a 32-byte key (base64url, 43 characters) for this start only, and `Run` prints `form-md-window-key: <key>` on standard output just before the ready line. That output is the desktop app's pipe. The key is in no environment, command line, file or log. `FORMMD_DESKTOP_KEY` is not read any more. `/desktop/enter` keeps its checks (loopback peer, constant-time compare, 404 otherwise) and now takes the key once: the first claim starts the owner's session; afterwards a request that already holds the owner's session is sent on to Home as before (the window's own reload or the next start with the kept cookie), and any other claim gets 409 `already_claimed` and is logged as `desktop_second_claim`. Sign-in for a server started from a terminal or reached from other machines (setup, password, SSO, invites, tokens) is unchanged.

The window check reads the key from the server's output as the desktop app does, claims it once, gives the session to each test's browser context, and asserts that a second claim from a cookie-less client gets 409.

Ran: `TestDesktopEntrySignsTheOwnerIn` failed on the old handler (the second claim answered 303) and passes now; the config tests pass. Requests against the built server: with `FORMMD_DESKTOP=1` the key is 43 characters on standard output before the ready line and not in `/proc/<pid>/environ` or the command line; the window enters (303), reads `/api/me` (200) and makes a page (201); a second client with the same key and no cookie gets 409 and then 401 on `/api/me` and on minting a token; a wrong key 404. From a terminal (no `FORMMD_DESKTOP`) and on `0.0.0.0`: no key line, `/desktop/enter` 404, setup 200, a second setup 409, sign-in 200, a page 201, no session 401.

## Phase 33 · the first password, and hosting it yourself {#p33-first-password}

### internal/auth, internal/server · an account without a password sets its first one from its session
- refers-to: internal/auth/users.go :: `hasPassword`, `handlePassword`, `Me`; internal/server/server.go :: `authAttrs`; web/index.html (`auth__alt--desktop`); see web/HASHOUT_LOG.md #first-password
- kind: fix
- logged: v0.61.1 · 2026-11-22
- issue: nodemode-dev/form.md #21, "What is initial password?"

The report: the Windows desktop app (v0.57.0) opens signed in as `owner@localhost`, a browser at `http://127.0.0.1:8750` asks for an email and password, and Settings, Profile asks for a current password that does not exist. The entry of 2026-10-20 (decision 1a) says the desktop owner has no usable password "until the owner sets one in account settings", but `handlePassword` always called `checkCurrentPassword`, which verifies against the dummy hash when the stored hash starts with `!` and so always answers `bad_password`. The owner could never set the first password, and so could never sign in from a browser. The same held for an account made by single sign-on.

Now `handlePassword` asks `hasPassword` first and checks the current password only when one exists. The route was already session-only (`RequireSession`), so an API token or OAuth grant still cannot reach it; an account with no password has no other secret to ask for. Once a password exists the current one is required again. `handleEmail` is unchanged: changing the address still needs the password, so the order is password first, then email. Under `auth.saml_only` a password set this way does not open password sign-in for anyone but the owner, as `VerifyLogin` already refuses it.

`Me` carries `has_password` so the client can say so instead of asking for something that is not there. `authAttrs` adds `desktop-server="true"` when the server runs for the desktop app (`data-desktop-server` on the root; the name `data-desktop` is taken by the signed-in shell), and the signed-out sign-in page shows one sentence saying where the password is set. The sentence is in the markup and shown by the attribute, so it is in the first frame.

Not done on purpose: no default or printed password for the desktop owner (a known default on a local port is worse than none), and no password-free email change.

Ran against the built server with `FORMMD_DESKTOP=1` on an empty data folder: the window enters (303), `/api/me` reads `owner@localhost`, `has_password` false; an email change with no password 403; a first password of 5 characters 400 `weak_password`; a first password with an empty current 204, then `has_password` true; a second change with an empty or a wrong current 403; the signed-out `/login` carries `data-desktop-server="true"` and the sentence; sign-in with `owner@localhost` and the new password 200; an email change with the password 200; a change with the right current 204. `go build ./...`, `gofmt -l`, `go vet` on both packages clean. `go test ./internal/server/... ./internal/config/...` pass (`internal/auth` has no test files). No test was added: the cases above are written up for TEST_PLAN.md in the planning sidecar.

### deploy/gcp · one VM on Google Cloud, for any domain
- refers-to: deploy/gcp/provision, deploy/gcp/ship, deploy/gcp/install, deploy/gcp/instance.env; .docs/SELF_HOSTING.md; .docs/wiki/Self-hosting.md; .docs/wiki/Auth0.md
- kind: deploy, docs
- logged: v0.61.1 · 2026-11-22

Owner request of 2026-11-22: a guide for taking one's own copy of form.md to one's own domain, to be shared on formai.studio, plus wiki pages. The three scripts:

- `provision`: `DOMAIN` is required; the VM name defaults to `form-md` and the network tag to `form-md-web` (`VM_TAG`); the printed DNS records name the given host, mark www and CAA as optional, and say there is no AAAA record.
- `ship`: the staging folder is `form-md-deploy`, and the env file is `instance.env`.
- `install`: stops before touching the system when no `/etc/form-md/env` exists yet and `instance.env` still names `example.com`; reads the host name for its last line from `FORMMD_ACME_DOMAINS` in the installed env file; that last line says the set-up screen answers whoever opens it first, so the guide says to create the owner at once.
- `instance.env`: `FORMMD_ADDR`, `FORMMD_HTTP_ADDR`, `FORMMD_ACME_DOMAINS`, `FORMMD_TERMINAL=off`, `FORMMD_FAMILY=off`. The instance name and public address are set in Instance settings.

The Auth0 page is derived from `internal/auth/oidc.go` and Auth0's documentation, with no Auth0 tenant involved. What the code settles: the issuer check uses the discovery document's own `issuer`, so Auth0's trailing slash is fine; only RS256 and ES256 verify; the client secret goes in the token request body; an existing account links only when both sides hold the email verified; a new account needs `SignupAllowed`; a provider sign-in starts a session without the form.md two-factor step. What it does not settle: `prompt=select_account` is sent to every provider, and Auth0 documents only `none` and `login` for it.

Ran: `bash -n` on the three scripts; the `example.com` guard and the host-name line of `install` on a copy of the env file; `go run ./tools/wikicheck` (22 pages agree). Not run: `provision`, `ship` and `install` against Google Cloud or any host.

## Window commands kept for the person {#window-person-only}

### internal/claudecode · extensions, transfer and deleting from the trash stay with the signed-in person
- refers-to: internal/claudecode/module.go :: `sessionOnlyPrefixes`, `agentTrashCommands`, `sessionOnly`, `RunCommand`; internal/claudecode/bridge_test.go :: `TestExtensionTransferAndEmptyTrashCommandsStayWithTheSignedInPerson`; internal/page/module.go :: `personRoute`; internal/server/trash_person_test.go :: `TestDeletingFromTheTrashForGoodStaysWithTheSignedInPerson`; internal/mcp/tools_window.go :: `extensions_list`, `extension_command`; cmd/form-md/cli.go :: `extensions`, `extension`
- kind: fix
- logged: v0.61.1 · 2026-11-29

Owner decision: three more families join `account.`, `admin.`, `prefs.`, `dock.`, `agent.` and `workspace.new` as window commands only the signed-in person runs. `extensions.` installs, allows, reloads or runs extension code; `transfer.` moves workspaces in or out (today `transfer.import`); `trash.` covers deleting pages for good. A token, an OAuth grant or a `form-md cli` script is refused with "ID works only for the person signed in to the window; an agent or script cannot run it", is not shown the command in `CatalogueFor` and gets no description from `DescribeFor`.

The trash rule is closed by default: every `trash.` id is person-only except those in `agentTrashCommands` (`trash.open` and `trash.restore`), so a future command that empties the trash or deletes a page for good is covered without being named, and a new harmless trash command needs adding there to reach agents. `page.trash` moves a page to the trash, where it can be restored, and stays open. The window has no command that empties the trash today; the Empty trash and Delete forever buttons in the trash view call `DELETE /api/workspaces/{id}/trash` and `DELETE /api/pages/{id}/forever` directly, so those two routes are mounted with `RequireSession`: a token or an OAuth grant gets `session_only`. `POST /api/pages/{id}/restore` and `DELETE /api/pages/{id}` (move to the trash) keep `Require`.

Consequence: MCP never runs as a session, so `extensions_list` and `extension_command`, and `form-md cli extensions` / `form-md cli extension`, now always end in that refusal. They are left in place, with the docs saying so, until the owner decides whether to remove them. Extension-contributed commands are registered as `ext.<extension id>.<command id>` and run the same code as `extensions.run`, so `ext.` is person-only too; otherwise `window_command_run` with an `ext.` id would do what `extension_command` is refused.

Ran: the new test failed on the code before the change (`extensions.list` ran for a token credential) and passes after it; `go test ./internal/claudecode` passes. The `ext.` case (`ext.sample.render` ran for a token credential) and the trash routes (a token deleted a page for good, 204) each failed before their change and pass after it.

Open: an extension in the window can still run window commands that are not `extensions.`, `ext.` or marked risky, which includes the other person-only families; the window does not check the person-only list. Import and export over REST and MCP are unchanged; the decision covered the window's `transfer.` commands.

## Phase 34 · uploads on Windows, and a log the desktop app keeps {#p34-upload-log}

### internal/files/files.go · the upload is closed before it is renamed
- refers-to: internal/files/files.go :: `store`
- kind: fix
- logged: v0.62.0 · 2026-11-29
- report: a person on Reddit, a "Files and media" property shown on a Gallery view: uploading a .png answered "Internal error." and there was no log to read

`store` wrote the upload to `.upload-*` with `os.CreateTemp`, synced it and renamed it to its id while the file was still open; it was closed only by the deferred clean-up. On Linux and macOS a file can be renamed while it is open, so every check here passed. On Windows Go opens files without `FILE_SHARE_DELETE`, so `MoveFileEx` fails with a sharing violation; that raw `*os.LinkError` reached `httpx.Problem`, which answers 500 `internal`. It was not about PNG, the gallery or the files property: every upload through `store` (attachments, covers, icons, avatars, workspace pictures, fonts, `StoreBytes`) failed the same way in the Windows desktop app. The gallery's files property is simply where a person uploads most. `store` now closes the file after `Sync` and before the rename, as `ops.Backup`, `ops.encrypt`, `transfer` and `claudecode` already did. The deferred `tmp.Close()` stays for the early returns; a second `Close` returns an error that is ignored.

Ran on Linux: an upload through a gallery row's files property answers 201 before and after; `GOOS=windows go build ./cmd/form-md` builds. Not run: an upload on Windows itself; the cause is read from the code and from how Go opens files there.

### cmd/form-md/desktoplog.go · warnings and errors kept in the data folder
- refers-to: cmd/form-md/desktoplog.go :: `desktopLog`; cmd/form-md/main.go :: `serve`
- kind: feature
- logged: v0.62.0 · 2026-11-29

The server logs to its standard error only. The desktop app reads that stream, keeps lines only until its window opens (src-tauri/src/main.rs, the `Tail`), and writes `form-md-server.log` only when a start fails, so a 500 after the window opened, with its `request failed` line and request id, was lost. In desktop mode `serve` now also writes warnings and errors to `form-md.log` in the data folder (`~/form.md` for the app), through `slog.NewMultiHandler` beside the standard-error handler, which keeps INFO. It is opened after `ops.Lock`, so a second start on the same folder, which is refused, never truncates the log of the one that runs. Each start moves the earlier run's log to `form-md.log.1`, so one run back is kept and the file never grows past one run. The file is 0600 in a 0700 folder. Its path is logged once at INFO at the start. `log` is replaced in `serve` after the stdin and shell watchers start; they read it only when they stop the server.

Ran: in desktop mode with `files` made a plain file, an upload answered 500 and `form-md.log` held `level=ERROR msg="request failed" rid=... path=/api/files err="open .../files/.upload-...: not a directory"`.

### internal/httpx/respond.go · a 500 carries its request id, and in the desktop app its cause
- refers-to: internal/httpx/respond.go :: `Internal`, `ShowCauses`; internal/httpx/request.go :: `Problem`; internal/httpx/middleware.go :: `Recover`; cmd/form-md/main.go :: `serve`
- kind: feature
- logged: v0.62.0 · 2026-11-29

`Problem` and `Recover` answer a 500 through `Internal`, which puts `request_id` in the error's `data` on every server, so the window's error details can name the line to look for in the log. `ShowCauses(true)` is set only in desktop mode, where the server listens on loopback and serves its owner alone; then `data.detail` also carries the error text (or `panic: ...`). A server for other people never sends the cause, since it can name paths and internals. The message and code stay `internal error` / `internal`, so existing clients read the same thing.

Ran: in desktop mode an upload forced to fail answered 500 with `data.request_id` and `data.detail`; in server mode the same answered with `data.request_id` only.

### internal/files/unzip.go · images from a zip
- refers-to: internal/files/unzip.go :: `Unzip`, `unzip`, `unzipEntry`; internal/files/files.go :: `Mount`; internal/apidoc/apidoc.go :: `overrides`
- kind: feature
- logged: v0.62.0 · 2026-11-29

`POST /api/files/unzip` takes the same multipart form as `POST /api/files` (purpose, workspace_id, page_id, then the file part) with a zip as the file, and stores every PNG, JPEG, GIF or WebP inside as its own attachment through `store`, so authorization, at-rest encryption, the files row and the `file.upload` audit entry are the ones an upload gets. It answers 201 `{"files": [...], "skipped": [{"name", "reason"}]}` in the zip's entry order. Only purpose attachment is allowed (absent means attachment); anything else is 400 `bad_purpose`. `authorize` runs before the zip is read, so a forbidden request fails at once with its own error. A file that is not a zip is 400 `not_a_zip`; a zip that yields no image is 400 `no_images` with the skipped list under `data.skipped`; a zip over `files.max_upload_mb` is 413 `too_large`, as an upload is.

The zip needs random access, so the part is first written to `.unzip-*` in the files folder through `Key.Writer` and read back through `Key.Open`, as `transfer` does for an uploaded zip; on an encrypted instance the archive never sits on disk in plain text. The temp file is closed before it is opened again and the handle is closed before the temp is removed (Windows refuses to delete an open file); the temp is always removed, and `Sweep` would take a leftover after an hour. An entry is an image by its content: `sniff` with no extension, so a text file named .png is skipped and a binary file is not taken for an image by its name. Directories are passed over without a mention; `__MACOSX/` entries, names starting with a dot, nested .zip files, anything not an image, and entries over the limit are listed as skipped with a plain sentence. The stored name is the entry's base name through `cleanName`, never its folder path.

Limits, all against a zip bomb: an entry is read at most `files.max_upload_mb` plus one byte whatever its header says (an entry that lies about its size is skipped, not trusted), the images stored from one zip add up to at most 4 times that limit, and at most 500 images are stored; past either cap the rest are skipped with a reason. The skipped list shows at most 200 entries and then one line counting the others. An entry that cannot be read from a damaged zip is skipped; a failure of the database or the disk still fails the request, and images stored before it stay attached to the page.

`POST /api/files/unzip` has a summary in `internal/apidoc/apidoc.go`; the generated name for `unzip` would have read badly. `go run ./tools/wikicheck` does not list routes and passes either way.

Ran: `gofmt -l internal cmd` (nothing), `go vet ./internal/files/ ./internal/apidoc/`, `GOOS=windows go build -o /dev/null ./cmd/form-md`, `CGO_ENABLED=0 go build` of `cmd/form-md`, `go run ./tools/wikicheck` (23 pages agree). Against a server on a throwaway data folder: a zip of two PNGs (one in a folder, one named .PNG), a GIF, a .txt, a text file named .png, a `__MACOSX/` entry, a dot file, a nested .zip and a folder answered 201 with 3 files and 5 skipped; a plain text file answered 400 `not_a_zip`; a zip of two text files answered 400 `no_images` with both in `data.skipped`; purpose cover answered 400 `bad_purpose`; no session answered 401; the files folder held no `.unzip-*` afterwards. Not run: an encrypted instance, a zip over a cap, a zip over the upload limit, Windows itself.

---

## Shared finder 1.1.0 and complete notices {#finder-1-1-notices}

### internal/agentlookup · the Windows starter of the shared finder 1.1.0
- refers-to: internal/agentlookup/agentlookup.go :: `Version`, `SpecSHA256`, `CommandLineRefused`, `ErrUnsafeArg`, `PlainName`, `BatchFile`, `ShimTarget`, `shimRunner`, `CmdSafe`, `StartArgv`; internal/agentlookup/windows_shims_test.go; internal/agentlookup/windows_start_test.go :: `TestTheRefusalPointsAtStandardInputOrAFile`
- kind: fix

The specification moved to FormVis `backend/app/services/agent_lookup.py` 1.1.0 (SHA-256 `313fcd40541199c920314516026a0b225aeb4915e9a5dc26bf51d1ba05f1da8e`, recorded as `SpecSHA256` beside `Version`). Only its Windows start changed from 1.0.1, so only that part changed here; macOS, Linux and every other function are as before. form.md is Go, so the file is not copied: its behaviour is written in Go, as for 1.0.1.

- The program name is read the way Windows opens it (`PlainName`, `BatchFile`): any letter case, trailing dots or spaces, a `::$DATA` stream name. `foo.cmd.` or `foo.CMD` no longer skips the shim reading and the cmd.exe check.
- `ShimTarget` follows npm, pnpm and bun shims: one script or one `.exe` before `%*`, one runner (node or bun, from the script lines and the values of `_prog`) across the lines, and no variable set other than `dp0`, `_prog`, `PATHEXT` and pnpm's `NODE_PATH`, which is not carried over. A launcher that sets anything else (Antigravity's `ELECTRON_RUN_AS_NODE`) is not followed. The runner is the `node.exe` or `bun.exe` beside the shim, else the one on PATH. Before this, the last `"%~dp0..." %*` match was taken whatever else the file did, and bun shims were not followed.
- Through cmd.exe, `CmdSafe` refuses a word or program path holding `& | < > ^ ( ) ! % "` or a control character, as before, and also a program path with a space that holds `@` or is followed by a word with a space or an empty word, since cmd /c would remove its quotes. The refusal is `*CommandLineRefused`; `errors.Is(err, ErrUnsafeArg)` still matches it, and its message suggests standard input or a file. `Check` reports it as broken, as before.

Ran: `go test ./internal/agentlookup ./internal/claudecode` with the FormVis 1.1.0 cases ported (shim names in any case, pnpm, bun beside and on PATH, mixed runners, missing target or runner, a launcher with its own variables, the program path rule, the quoted-path rule, plain words, non-batch programs, the name reading, a refusal in `Check`); `GOOS=windows go vet ./internal/agentlookup`. Not run: Windows itself.

### tools/notices · every licence file, and a check in CI
- refers-to: tools/notices/texts.go :: `noticeFiles`, `joinFiles`, `extras`, `hasBody`, `unix`; tools/notices/desktop.go :: `shippedCrates`, `crateLicense`, `standardText`; tools/notices/main.go :: `goModuleList`, `webLock`, `readLicense`, `webLicense`; tools/notices/check.go :: `checkAll`, `compare`; tools/notices/check_test.go; .github/workflows/ci.yml (test job)
- kind: fix

NOTICES.md (embedded in the binary, served at `/notices`, linked from Settings as Open-source licences, and bundled in the desktop app as `NOTICES-server.md`) and src-tauri/NOTICES.md (bundled as `NOTICES.md`) already listed every Go module, npm production package and shipped crate with a licence text. Three gaps in the texts are fixed:

- Only the first licence file of a package was taken. Now every licence-like file at its top is (licence, COPYING, COPYRIGHT, NOTICE, PATENTS, AUTHORS, third-party licences), so Go's PATENTS, modernc's LICENSE-3RD-PARTY and SQLite files, es-toolkit's NOTICE and the like are in. A crate under an OR choice keeps one licence (MIT first, as before) with its copyright, NOTICE and third-party files; under AND every licence file is kept (brotli, dpi, encoding_rs's WHATWG text, unicode-ident's Unicode licence were missing).
- A crate that ships no licence text gets the standard text of each licence its Cargo.toml declares (each part of an AND), with a line naming that SPDX expression and its repository.
- Texts with Windows line ends are written with Unix ones, so a regenerated file matches what git stores.

`go run ./tools/notices --check` fails when either file does not list a component that ships, lists one that no longer does, has a row without a licence text, or has Windows line ends. It reads `go list`, `web/package-lock.json` and `cargo metadata`, so it needs no `node_modules`; `--server` checks NOTICES.md alone. CI runs it in the test job. No binary is downloaded by the app, and no Python ships, so neither has a section.

Ran: the generator for both files, then `--check` (passes; it also passes on the files before this change, whose gaps were in the texts, not the lists), `go test ./tools/notices`.

## v0.64.0 · a page rewritten every hour keeps loading {#doc-compact}

### internal/doc/compact.go, internal/doc/room.go, internal/doc/conn.go, internal/doc/service.go · compaction
- refers-to: internal/doc/compact.go :: `rebuild`, `sameContent`, `syncedKeys`, `index`, `moveAnchor`, `pageAnchors`, `maybeCompact`; internal/doc/room.go :: `sub.stale`, `room.compactChecked`, `onUpdate`, `flush`; internal/doc/conn.go :: `syncMessage`, `open`; internal/doc/service.go :: `unload`
- kind: fix
- logged: v0.64.0 · 2026-12-10
- report: an analytics page that a job rewrote whole every hour stopped opening; the job then made new empty pages beside it

Cause: every whole-body rewrite deletes the old items and leaves their tombstones in the Yjs state. Each load of a room has a new client id, so the tombstones of different loads never merge. After three weeks the page's state held 1,055,003 structs, 1,053,509 of them deleted, and reearth/ygo refuses an update of more than `maxV2Items` (1<<20) structs, so the stored state could no longer be read and the page answered as missing.

Fix: when a snapshot is written that is at least `compactMinBytes` (256 KB) and half again larger than the last size checked, and when a room unloads, `maybeCompact` rebuilds the document from its content alone: the body fragment, every synced fragment the page holds (`s:<key>`, found from the `synced` map and the synced nodes that point at this page, followed recursively) and the `synced` map. `sameContent` compares the rebuilt and the original trees and map as JSON; anything that does not match, or a panic in the rebuild, leaves the page untouched. The new state is kept only when the old one is at least `compactRatio` (3) times larger.

Comment and suggestion anchors are relative positions into the old items. `index` records, for every position in both documents, the relative position at that index; `moveAnchor` rewrites an anchor of kind item (tag 0) or type item (tag 2) to the item at the same place in the new document, and keeps a type-name anchor (tag 1) as it is. The new snapshot, the empty update log, a new generation and the moved anchors are written in one transaction.

Open editors: every subscriber is marked `stale`, relays to it stop, and it is sent `{"t":"reset","id","gen"}`. A stale subscriber's sync messages are dropped (checked before and again inside the room lock) until it opens the page again, which `open` answers from the new document. The client side is in web/HASHOUT_LOG.md #doc-reset. `GetXmlFragment` must be called before `Transact`: calling it inside takes the document lock again and hangs.

Ran: rebuilt the two stored pages that had stopped opening with ygo's cap raised in a scratch copy only; 289 KB to 42 KB and 3.0 MB to 134 KB, the Markdown equal before and after and after a reload, and 348 of 348 and 2,238 of 2,238 anchors on the same text. A local server with an editor open while the page was replaced 40 times: compacted from 8,457,741 to 134,203 bytes at generation 2, the editor showed the content once, an edit typed after the reset reached the server once, and the Markdown was the same after a restart. Not run: a Go test (none is named in the test plan).

## v0.65.0 · the FormAI suite: Grok, Install buttons, Windows starts {#suite-0-65}

### internal/agentlookup · the shared finder 1.2.0
- refers-to: internal/agentlookup/agentlookup.go :: `Version`, `SpecSHA256`, `Order`, `Programs`, `InstallArgv`, `StartArgv`; internal/agentlookup/session_windows.go :: `ShortName`; internal/agentlookup/session_unix.go :: `ShortName`; internal/agentlookup/windows_shims_test.go :: `TestAQuotedProgramPathMayNotBeFollowedByAQuotedWordOrHoldAnAtSign`
- kind: feature
- logged: v0.65.0 · 2026-12-11

The specification is the family's `agent_lookup.py` 1.2.0 (SHA-256 `83cce4f6826747d70ade7f0340e69602187ca27b8e386e0f913ac06b5bfd911b`). form.md is Go, so its behaviour is written here, as for 1.0.1 and 1.1.0:

- Grok (xAI's `grok` program, Grok Build) is the fifth program in `Order`: found on PATH, in `~/.grok/bin` and, on Windows, in `%USERPROFILE%\.grok\bin` and `%LOCALAPPDATA%\Programs\grok`; installed with `curl -fsSL https://x.ai/cli/install.sh | bash`, or `irm https://x.ai/cli/install.ps1 | iex` on Windows.
- Cursor has its Windows line, `irm 'https://cursor.com/install?win32=true' | iex`.
- `InstallArgv(program, env, platform)` is the argv that runs a program's install line in a terminal: PowerShell (`-NoLogo -NoProfile -ExecutionPolicy Bypass -Command <line>`) on Windows, which is an .exe, so no cmd.exe reads the line; the login shell with `-l -c` elsewhere; nil when there is no line.
- `StartArgv` through cmd.exe: when `CmdSafe` refuses, every word with a space or tab is given by its short (8.3) name (`ShortName`, `GetShortPathNameW`; the path unchanged when it does not exist, the volume keeps no short names or the short name still has a space) and the words are checked again. A program at `C:\Users\Jane Doe\...` followed by a spaced file path now starts; operators and control characters stay refused. `ShortName` is the path itself outside Windows.
- The quoted-path test now expects the started words with the short name when Windows gives one, and the refusal only when the name cannot be shortened; a tab in a word stays refused.

Ran: `go test ./internal/agentlookup`, `go vet` for Linux and `GOOS=windows`. Not run: Windows itself.

### internal/claudecode · Grok is the fifth agent program
- refers-to: internal/claudecode/grok.go :: `GrokFolder`, `GrokConfig`, `GrokForget`, `grokEntry`; internal/claudecode/antigravity.go :: `serversIn`, `unreadable`; internal/claudecode/agents.go :: `Tabs`, `DockContract`; internal/claudecode/claude.go :: `Overrides`; internal/claudecode/module.go :: `openAgent`, `kinds`; internal/config/config.go :: `GROK_BIN`; cmd/form-md/where.go; internal/agentlookup/testguard/testguard.go :: `Names`, `cleared`; internal/server/dock_contract_test.go
- kind: feature
- logged: v0.65.0 · 2026-12-11

`grok` opens like the other agent tabs (`POST /api/terminal` with kind `grok`), is reported by `GET /api/dock/agents` (it is in the finder's `Order`) and listed by `GET /api/dock` beside the others; `FORMMD_GROK_BIN` overrides where it is found and `form-md where grok` prints it. Grok Build reads a project's `.mcp.json` in Claude Code's format, so a Grok tab runs in a folder of its own, `<data>/agent-tabs/grok/<tab token id>/`, whose `.mcp.json` gets the `formmd_tab` entry (`type` http, the `/mcp` address and `Authorization: Bearer <tab token>`) written at mode 0600, with any other entry kept. When the tab closes the token is revoked and the entry is taken out only if it still holds that tab's token; an emptied file and folder are removed. A file that is not an MCP servers file is left alone and the tab is not opened (`serversIn` is Antigravity's reader, now naming the program). `DockContract` is 2.3.0, the module version the engine follows (clause 16). The test guard's stand-ins and cleared variables include `grok` and `FORMMD_GROK_BIN`, so no test can find a real Grok. `./form-md agents install` says how to point Grok Build at form.md outside the app (a project's `.mcp.json`).

### internal/claudecode/winwords.go · a Windows route for every program the dock and Chat start
- refers-to: internal/claudecode/winwords.go :: `claudeWords`, `startClaude`, `privateFile`, `forgetFiles`, `Session.typeWhenReady`; internal/claudecode/terminal.go :: `Session.total`; internal/claudecode/module.go :: `openClaude`, `openAgent`, the chat route; internal/claudecode/chat.go :: `chatArgv`; internal/claudecode/agents.go :: `codexBare`, `SweepTabConfigs`
- kind: fix
- logged: v0.65.0 · 2026-12-11

Reference: formpdf `backend/app/services/claude_code.py` (`note_file`, `beside`, `windows_words`, `launch`, `type_when_ready`). When the finder refuses the words for a program started through a .cmd or .bat, the start takes the next route instead of showing the refusal:

- Claude Code (tab and Chat): the MCP settings were already a private file (`TabConfigFile`, `MCPConfigFile`). The system note goes into `<data>/agent-config/note-<id>.txt` (0600) and is passed with `--append-system-prompt-file`; the program, settings and note paths take their short names, and when a path still has a space the settings and note are copied into `.formmd-tab/` in the tab's folder and passed relatively. A first prompt that still cannot pass is left off and typed into the tab as one bracketed paste once the tab has printed something and then been quiet for 1.5 seconds (at most 30 seconds). Readiness counts every byte the tab printed (`Session.total`), not the scrollback, which stops growing at its 256 KiB cap. The files are removed when the tab closes or the Chat turn ends, and notes left by a crash are swept at start.
- Codex: the two `-c` settings carry double quotes; when refused they go bare (`mcp_servers.formmd_tab.url=<url>/mcp`, `...bearer_token_env_var=FORMMD_TAB_TOKEN`), which Codex reads as plain strings.
- Cursor, Antigravity and Grok start with their path alone and read their settings from files; the finder's short-name retry covers a spaced path.
- On macOS and Linux nothing changes: the first route is the one taken.

The embedded terminal is still macOS and Linux only (creack/pty has no Windows console), so on Windows today this reaches Chat; the tab routes are ready for when terminals come to Windows. Ran: `go test ./internal/claudecode`, `go vet` for Linux and `GOOS=windows`. Not run: Windows itself.

### internal/claudecode/terminal.go · the shell tab on Windows
- refers-to: internal/claudecode/terminal.go :: `loginShell`, `Terminals.Open`, `Session.spawn`
- kind: fix
- logged: v0.65.0 · 2026-12-11

Read through for the suite: a shell tab is the person's shell started alone, as an argv list, with its folder given as the process's working folder (`cmd.Dir`), so a folder with spaces is never a word cmd.exe reads and no app-made word reaches cmd.exe. Fixed: a `COMSPEC` that is quoted, empty or names no file used to be started as it was; now it falls back to `cmd.exe` on PATH, then PowerShell. The embedded terminal itself still refuses to open on Windows (creack/pty has no ConPTY there); that is in the sprint's bug log.

### internal/claudecode/chat.go · the Chat message goes on standard input
- refers-to: internal/claudecode/chat.go :: `chatArgv`, `chat.run`; internal/claudecode/module.go :: `POST /api/claude/chat`
- kind: fix
- logged: v0.65.0 · 2026-12-11
- report: on Windows, a Chat message with a quote, !, %, & or parentheses was refused

`claude -p` took the message as the word after `-p`, and through a .cmd launcher cmd.exe refuses such words (`CmdSafe`), so ordinary sentences could not be sent. `-p` now has no word after it and the message (with the page context the window adds) is written to the program's standard input, which `claude -p` reads as the prompt; the words left are fixed ones, paths and the note, which have their own Windows route (#suite-0-65 winwords). The same on every system, so macOS and Linux send it the same way.

Ran: `go test ./internal/claudecode`; with a stand-in `claude` behind a test server, a message holding quotes, `&`, `%`, `!` and parentheses reached the program's standard input whole and none of it was on the command line.

### internal/claudecode · Install buttons: one click runs the maker's installer in a tab
- refers-to: internal/claudecode/module.go :: `installTab`, `POST /api/agents/install`; internal/claudecode/agents.go :: `ForgetPrograms`, `installable`; internal/claudecode/terminal.go :: `Terminals.Open` (`shown`), `Terminals.Running`, `Session.OnExit`
- kind: feature
- logged: v0.65.0 · 2026-12-11

`POST /api/agents/install {kind, cols, rows}` (session, owner and local only, like every terminal route) opens a terminal tab titled "Install <Program>" of kind `install` in the home folder, running `agentlookup.InstallArgv(kind)`: PowerShell on Windows, the login shell elsewhere. The tab starts with the command it runs written at its top (`$ <line>`), so the person sees what runs. An unknown kind answers 404 `unknown_program`, a kind with no line for this system 400 `no_install`; while an install tab is running, a second press returns that tab, so only one install runs at a time. When the install ends, `ForgetPrograms` clears the finder's shell PATH and checks and the status caches, so the dock's next `agentStatus()` sees the new program and opens it. The adapter's `install()` calls the route; the window's command list has Install Claude Code, Codex, Cursor, Antigravity and Grok (`dock.install.<kind>`, session only like every `dock.` command).

### internal/claudecode/module.go · a prompt sent to a running Claude Code tab arrives as one paste
- refers-to: internal/claudecode/module.go :: `POST /api/claude/open`
- kind: fix
- logged: v0.65.0 · 2026-12-11

When the dock's ask line sent a prompt to a Claude Code tab already running, the text was written to the terminal followed by Enter, so a prompt with a line break (the page context the window adds can hold one, and so can a pasted request) was sent at its first line and the rest arrived as further prompts. It is now written as one bracketed paste followed by Enter, the way the Windows route types a first prompt.

### tools/bundlecheck · budget 269 to 271 KB
- refers-to: tools/bundlecheck/main.go :: `budget`
- kind: decision
- logged: v0.65.0 · 2026-12-11

The start bundle went from 268.7 to 270.2 KB gzip: the interface size module (its own 0.6 KB chunk, shared by the entry and the lazy Preferences, so the size is applied before anything else runs), the zoom and Install commands, the accent ink and the first-visit theme rule. Each has to run at start; the desktop-entry notice and the Settings controls stay in lazy chunks. The budget is 271 KB, leaving 0.8 KB.

## v0.66.0 · terminals on Windows through ConPTY {#conpty-0-66}

### internal/claudecode/console_windows.go · the Windows pseudo console
- refers-to: internal/claudecode/console.go :: `console`; internal/claudecode/console_unix.go :: `ptyConsole`, `startConsole`; internal/claudecode/console_windows.go :: `conPTY`, `startConsole`, `spawnAttached`, `envBlock`, `watch`, `release`; internal/claudecode/terminal.go :: `Session.con`, `spawn`, `pump`, `Write`, `Resize`, `halt`, `Terminals.Open`; internal/claudecode/module.go :: `kinds`; go.mod :: `golang.org/x/sys`
- kind: feature
- logged: v0.66.0 · 2026-12-11

- report: the embedded terminal refused to open on Windows (creack/pty has no Windows console), and `kinds` offered only Chat there, so the shell, Claude Code, Codex, Cursor, Antigravity and Grok tabs and the Install buttons could not be used in the Windows app

A tab's program now runs behind the small `console` interface (read, write, resize, wait, kill, close). `console_unix.go` (`!windows`) is the start the session made before: `nowindow.Command`, `pty.StartWithSize`, `pty.Setsize`, `Process.Kill`, closing the PTY file. `console_windows.go` opens two pipes and a pseudo console (`CreatePseudoConsole` through golang.org/x/sys/windows, BSD-3-Clause, already in go.sum and NOTICES.md, now a direct requirement), starts the program attached to it with `CreateProcess` and an extended startup info holding `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`, and composes the command line with `windows.ComposeCommandLine`, the quoting os/exec uses, so the finder's `CmdSafe` checks for words given to cmd.exe still describe what cmd.exe reads. The environment goes as a Unicode block with `SYSTEMROOT` added when missing, as os/exec does. A watcher waits for the program, keeps its exit code and closes the pseudo console, so the output pipe ends and `pump` sees the end as it does with a PTY. `Close` closes the pipes before the pseudo console, so `ClosePseudoConsole` never waits on output nobody reads. A Windows without ConPTY (before Windows 10 1809) gets "the embedded terminal needs Windows 10 version 1809 or newer (ConPTY)" instead of a missing-procedure panic. No `CREATE_NO_WINDOW`: a program attached to a pseudo console opens no window of its own.

`Terminals.Open` no longer refuses Windows and `kinds` lists every kind on every system, so the routes written in v0.65.0 (#suite-0-65: the note file, short names, the typed first prompt, Codex in bare form, the shell's COMSPEC fallback, PowerShell for Install) are now what a Windows tab runs. `Session.total` already counts past the 256 KiB cap, so `typeWhenReady` does not have the full-scrollback problem the sibling FormSocial had.

The server tests that open tabs (internal/server/dock_contract_test.go, antigravity_tabs_test.go) still skip on Windows: their stand-in programs are `#!/bin/sh` scripts. Ran: `go vet ./...`, `GOOS=windows GOARCH=amd64` and `arm64` `go build ./...` and `go vet ./internal/claudecode ./internal/server`, `go test ./internal/claudecode ./internal/agentlookup ./internal/server`, `go mod tidy -diff`, `go run ./tools/notices --check`. Not run: a tab on Windows itself.

## v0.67.0 · cloud sync through Google Drive and iCloud Drive {#cloud-sync-0-67}

### internal/cloudsync · why a folder of sealed snapshots, not the database in the cloud
- refers-to: internal/cloudsync/providers.go :: `Providers`, `InCloudFolder`, `ready`; internal/cloudsync/remote.go :: `meta`, `Head`, `createMeta`, `openMeta`, `keyMatches`, `writeSnapshot`, `openSnapshot`, `writeHead`, `readHeads`, `latest`, `prune`; internal/cloudsync/digest.go :: `digest`, `skipTables`, `skipColumns`, `filesDigest`; internal/cloudsync/engine.go :: `Engine`, `State`, `Enable`, `Disable`, `Now`, `Resolve`, `Run`, `Final`, `tick`, `push`, `PullAtStart`, `carryBack`, `older`; internal/cloudsync/module.go :: `Module`
- kind: feature
- logged: v0.67.0 · 2026-12-14

- report: issue #38, sync the local SQLite workspace across devices through Google Drive and iCloud without a self-hosted server, keeping local-first and no account

Option 1 of the issue (point the data directory at the synced folder) is refused on purpose: the drive uploads `form-md.db`, `-wal` and `-shm` at different moments, so another computer can open a database whose WAL does not match it, and iCloud evicts files it thinks are idle. There is no lock a drive app honours. Talking to the Drive or iCloud APIs directly needs OAuth client ids registered with Google and Apple and a sign-in, which breaks "no account". So form.md does option 2 through the drive's own desktop client: it writes immutable files into a folder and lets the client move them. `InCloudFolder` names the known synced roots (iCloud, CloudStorage, Google Drive, Dropbox, OneDrive, Insync, pCloud, Box, MEGA, a Windows Google Drive letter) so `Run` can warn when someone did put the data directory inside one.

The folder: `form-md-sync.json` carries a random salt and an HMAC of a fixed string under the key scrypt (N 2^15, r 8, p 1) derives from the passphrase, so a wrong passphrase is refused before anything is read, and a folder set up again with another passphrase is noticed (`keyMatches`) instead of producing unreadable snapshots. Each device writes only `heads/<device>.json`; there is no shared file two computers could both rewrite, so the drive never has to merge or makes "conflicted copy" files of form.md's own state. A snapshot is the `ops.Backup` archive (the same VACUUM INTO copy, `secret.key`, `encryption.json`, `files/`, `acme/`, manifest) sealed with `crypt.Key.Writer` under the derived key, written as `.part-<random>`, fsynced and renamed, and named `<gen>-<device8>-<random>.fmsync` so names never collide. The head records size and the SHA-256 of the ciphertext: `arrived` treats a snapshot as present only when its size matches, and `openSnapshot` re-hashes before decrypting, so a half-downloaded file reads as "waiting", not as corruption. `prune` deletes only this device's own snapshots that no head names, keeping the newest three, and stale `.part-` files of its own after a day.

The digest: comparing the database file would call every start a change (Bootstrap rewrites `instance`, sessions and page views move, WAL layout differs). `digest` hashes each row of every table except bookkeeping (sessions, page views and visits, the audit log, AI usage, MCP idempotency, event cursors, automation schedule, instance, OAuth codes and requests, webhook deliveries, schema_migrations, `search_*` and SQLite's own) with the volatile columns dropped (last_seen_at, last_used_*, used_at, last_run_at, last_status, last_error, last_at, last_id), typed and length-prefixed, sorts row hashes so row order does not matter, and adds `files/` names and sizes. `localDigest` keeps one read connection and skips the work when `PRAGMA data_version` and the files list are unchanged.

The decision in `tick`, after flushing open documents: no head yet, push generation 1; the newest head is ours or the one we last matched, push only if our digest moved; the newest head descends from what we last matched (it names it as parent or in its 64-entry lineage) and we did not change, mark "newer" and leave it for the next start; anything else is a conflict. Nothing is merged: Yjs state and database rows are merged only inside one server, and merging two SQLite files is not something a sync folder can do safely. `Resolve("this")` pushes generation latest+1 with the other head as parent and marks it `Replaced`, so the other computer keeps its previous data directory when it switches (`keep` in `PullAtStart`). `Resolve("cloud")` and joining with `choice: cloud` set `PullOnStart`, which forces the switch at the next start and keeps the old directory too.

`PullAtStart` runs in `serve` after `startup.Claim` and before `ops.Lock` and `store.Open`, so no database handle is open: an applied snapshot never replaces a database under a running server. Without a forced pull it only switches when the local digest still equals the one recorded at the last match, so work done while sync was not looking is never thrown away. It writes the decrypted archive to the system temp directory and calls `ops.Restore`, which takes the lock, checks integrity and swaps the directory (sibling rename on Unix, in place on Windows and mounts); `carryBack` then moves back every top-level entry the backup does not carry (`cloud-sync.json`, the desktop log, the engine claim, `tmp/`). The previous directory is removed unless the pull was forced or replaced this computer's copy, in which case its path is kept in `Kept` and shown. The at-rest key is reloaded in `serve` after a pull because `encryption.json` came from the snapshot; every computer needs the same `FORMMD_KEY_FILE`, as `ops.Restore` already requires. A snapshot written by a newer form.md is not applied by an older one (`older`): migrations only go forward, and an older binary would open a newer schema without complaint.

`Final` runs after `srv.Run` returns and before the store closes: one more tick with a 90 second budget on a context detached from the cancelled one, so quitting the desktop app sends the last edits. It does nothing during a conflict or with a pull pending. The desktop shell kills its server after `STOP_WAIT` (115 s since v0.71.2, 8 s before, src-tauri/src/main.rs); a push cut short leaves only a `.part-` file in the folder, which `prune` clears, and a `.cloud-sync-*` working folder in the data directory, which `Run` removes at the next start, and the change is still dirty, so the next tick sends it.

`cloud-sync.json` holds the derived key (hex), never the passphrase; it is sealed with the at-rest key when encryption is on and is not part of any backup or snapshot, so each computer keeps its own device id. The routes are owner-only and session-only like `GET /api/admin/backup`, and turning sync on, off and settling a conflict are audited as `instance.cloud_sync_on`, `instance.cloud_sync_off` and `instance.cloud_sync_resolve`. `ready` asks `brctl download` (through `nowindow.CommandContext`, 10 s) for an iCloud placeholder (`.<name>.icloud`) and reports not ready, so the next tick reads the real file.

### cmd/form-md/main.go, cmd/form-md/sync.go, cmd/form-md/tool.go · wiring and `form-md sync`
- refers-to: cmd/form-md/main.go :: `serve` (`cloudsync.PullAtStart`, `syncer`, `srv.Modules`, `syncer.Final`), `run`, `usage`; cmd/form-md/sync.go :: `syncTool`, `printSync`; cmd/form-md/tool.go :: `tool`
- kind: feature
- logged: v0.67.0 · 2026-12-14

The module is appended to `srv.Modules` after `server.Build`, because the engine needs `srv.Docs.FlushAll`, `srv.Auth` and `srv.Audit`; `app.Run` mounts modules inside `srv.Run`, so the routes exist from the first request, and ServeMux specificity keeps them ahead of the static module. `form-md sync status` reads only; `now`, `off`, `keep` and `on` take `ops.Lock` and say so when a server holds the directory. The passphrase comes from `FORMMD_SYNC_PASSPHRASE` or one line of standard input (no terminal package in go.mod, so it echoes; the environment variable is the quiet way). `golang.org/x/crypto` was already a direct requirement; scrypt adds no module.

Ran: `gofmt -l`, `go vet ./...`, `go test ./...`, `go run ./tools/wikicheck`, `go run ./tools/skillcheck`, two and four data directories sharing one folder: first push, join refused with a wrong passphrase and without a choice, join with `--keep cloud` and the switch at the next start with the previous copy kept, no snapshot sent by idle servers over 26 seconds or by their shutdown, a fast-forward switch at start with the old directory removed, a conflict settled both ways, the other computer keeping its copy after `keep this`, uploaded files carried, and an encrypted pair with `FORMMD_KEY_FILE` (state file and snapshots both sealed). Not run: real Google Drive or iCloud Drive clients, Windows or macOS.

## v0.67.1 · gradient covers on published gallery cards {#covers-0-67-1}

### internal/collection/public.go, internal/site/render.go · publicCover and cardHTML
- refers-to: internal/collection/public.go :: `publicCover`; internal/site/render.go :: `cardHTML`; web/src/site/site.css :: `.site-card__cover`
- kind: fix
- logged: v0.67.1 · 2026-12-14

Issue #40 was the app's cover band (web/HASHOUT_LOG.md #covers-0-67-1); the sweep found the same gap here. A published gallery card showed a page's cover only when it was a picture: `publicCover` returned `f:` references alone and `cardHTML` drew only an img. `publicCover` now also returns a `g:` cover for the Page cover and Page content sources (a content thumbnail still wins for Page content), and `cardHTML` writes `<span class="site-card__cover" data-cover="name">`, painted by covers.css in the site build. `.site-card__cover` sets `background-color` only, so the gradient is not reset. The page's own cover was already right (`.site-cover`). Checked by publishing a gallery whose first row has `g:aurora`: the card's computed background is the gradient.

## v0.68.0 · Android, the family's providers, seven agent programs, FormSlot {#android-suite-0-68}

### internal/formportal/paths.go · PortalRoot, AppsFolder, InstallPath
- refers-to: internal/formportal/paths.go; internal/formext/formext.go :: `PortalRoot`; internal/family/family.go :: `probe`, `Member.Installed`
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C1: one function shape in every Form app, ported from formportal's `core/src/formportal_paths.rs`. The folder for a product is `app_folders[product]`, else `apps_folder`, else `<root>/apps`; blank strings count as unset. An install's real path is what `installed.json` records, so a check never compares against `<root>/apps` alone. form.md reads FormPortal's extension records (root only) and now reports each sibling's recorded stable install in `family_list`; it starts no other Form app.

### internal/ai/providers.go, internal/ai/responses.go · presets, zen, Doc and Sync
- refers-to: internal/ai/providers.go :: `Presets`, `Doc`, `Sync`, `zen`; internal/ai/responses.go :: `responses`; internal/ai/service.go :: `Kinds`, `build`; internal/ai/anthropic.go :: `bearer`; internal/settings/settings.go :: `providers`
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C2. form.md already had a provider path (rows in `ai_providers`, keys sealed by the secrets box, models in `ai_models`, a default model reference), so it keeps it and gains the presets as kinds. The settings key `providers` holds the family's shape and is derived, not a second source of truth: `Sync` rebuilds it from the rows at start (the first-run migration) and after every provider, model or default-model change, and writes only when it changed. The first row of each preset kind becomes that preset's entry; every other row is a custom entry named `custom-<row id>` so its id never shifts. `key_ref` names the entry; the key itself never leaves the sealed column. Contract C5's later rule (no memory-only key store) is met: the keys were always in the encrypted store. OpenCode (`zen`): `gpt-` models go to the Responses API with streaming text deltas, function calls from `response.output_item.done` and usage from `response.completed`; models whose list entry names Anthropic (`saysMessages`, the same reading FormPDF uses) go to Messages, with the key as both `x-api-key` and a bearer token; the list is cached per address in `zenListed`. The inference address lists models at `/inference/v1/models` and serves Messages at `/inference/anthropic/v1/messages`; a stored `/zen/v1` address uses its own `/models` and `/zen/v1/messages`, so older settings keep working.

### internal/agentlookup, internal/claudecode · OpenCode, Ollama, Grok Build, more names
- refers-to: internal/agentlookup/agentlookup.go :: `Order`, `Programs`; internal/claudecode/opencode.go; internal/claudecode/module.go :: `openAgent`, `kinds`; internal/claudecode/agents.go :: `Tabs`; cmd/form-md/where.go
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C3. OpenCode reads MCP servers from `opencode.json` in its working folder, so each tab gets a folder of its own under `agent-tabs/opencode/<tab>` with the tab's token in the header, removed when the tab closes, like Grok's. Ollama has no MCP; its tab runs `ollama run` with the first model `/api/tags` lists (OLLAMA_HOST honoured, no proxy for the loopback call), or `ollama list` when there is none. Cursor is also found as `cursor` and then started as `cursor agent`; Antigravity also as `antigravity`. Expectations updated in the same commit: the `form-md where` usage line (where_test.go) and the dock's kind count (dock_contract_test.go), as contract C4 allows.

### internal/formslot/formslot.go · FormSlot over MCP on stdio
- refers-to: internal/formslot/formslot.go; internal/server/server.go :: `Modules`; cmd/form-md/dns_android.go
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C8. FormSlot is GPL-3.0 and ships only in the Android app as its own program; form.md starts it with `mcp`, speaks newline-delimited JSON-RPC on its pipes and never links it. One process per server, initialized on first use, stopped with the server (`Stopper`). Calls through it are owner-only. `dns_android.go`: Go without cgo on Android reads `/etc/resolv.conf`, which Android does not have, so lookups would go to 127.0.0.1:53 and fail; the app passes the active network's DNS servers in `FORMMD_DNS` and the resolver dials them in turn.

### internal/crypt/key.go · the at-rest key over standard input
- refers-to: internal/crypt/key.go :: `TakePiped`, `KeyPath`, `ReadKey`, `Piped`; internal/config/config.go :: `KeyPipe`; cmd/form-md/main.go :: `serve`
- kind: security
- logged: v0.68.0 · 2026-12-15

Contract C5, key storage (c) and (f). On Android the at-rest key is held wrapped by the Android Keystore and unwrapped by the app (android/HASHOUT_LOG.md section 5). `FORMMD_KEY_PIPE=1` (a flag, no secret) makes `serve` read one line from standard input before it starts reading the pipe to its end for the app's exit, so the key is in no file the server reads, no environment and no command line. It is accepted only with `FORMMD_DESKTOP` and without `FORMMD_KEY_FILE`. A missing or malformed line stops the server with a plain error. `KeyPath` then returns the marker `pipe:stdin`, which `ReadKey` answers from memory, so every path that already resolves the key (start, cloud sync's pull and restore, the backup module) uses it unchanged; `crypt.Load` makes `encryption.json` on an empty folder, refuses a plain folder with data, and refuses a key that does not match, as on a server with a key file.

## v0.69.0 · page editing {#pages-editing-0-69}

### tools/bundlecheck · budget 271 to 272 KB
- refers-to: tools/bundlecheck/main.go :: `budget`
- kind: decision
- logged: v0.69.0 · 2026-12-17

The start bundle was 270.7 KB at v0.68.0 and is 271.5 KB with the page editing fixes (web/HASHOUT_LOG.md #pages-editing-0-69). What must run at start grew: the block handle finding leaf blocks and its menu entries, the Viewing lock of the header and properties block, the breadcrumb ellipsis menu, the page and shared-space icon entries. Replace, Rename and Edit link for blocks, the link editor, tab dragging and both icon pickers were moved into lazy chunks first (272.7 KB before that). The budget is 272 KB, leaving 0.5 KB. No server change. With the tags and database views parts merged for the 0.69.0 release the start bundle is 271.9 KB (the tag menu, the colour picker, the block edits and the link editor all load on first use), so the budget stays at 272 KB with 0.1 KB left.

## v0.69.0 · tags: colours that stay, rename, custom colours, the empty group {#tags-0-69}

### internal/page/tree.go · the tag list counts database rows
- refers-to: internal/page/tree.go :: `tagged`, `Tags`, `ValidTagColor`, `SetTagColor`
- kind: fix (tester, Discord: "I can't seem to edit the tag's color", with a recording)
- logged: v0.69.0 · 2026-12-18

Cause. `Tags` built its list from `Tree`, which leaves out database rows (`!m.Row`), and gave a stored colour only to a tag found in that list. A tag carried only by rows (the tester's #Character-Design on a Task Database row) was stored by `SetTagColor` (`tag_colors`, 204) but never returned, so the `tags` event that every window answers by reloading the list wiped it: the chip turned for a moment and went back, the sidebar never changed, and a restart showed the old colour. `tagged` now lists every page the person can see at a given level, rows included and templates left out as before, and `Tags` counts from it. A colour is a palette name or `#rrggbb` (`ValidTagColor`, lower-cased); anything else is `bad_tag`. Old colours are untouched.

### internal/page/tree.go, internal/page/module.go · rename a tag
- refers-to: internal/page/tree.go :: `RenameResult`, `RenameTag`; internal/page/module.go :: `POST /api/workspaces/{id}/tags/{tag}/rename`
- kind: feature
- logged: v0.69.0 · 2026-12-18

`RenameTag` cleans both names as a new tag is cleaned (`cleanTags`), needs write access to the workspace, and changes every page and row the person may edit (`LevelContent`, the level `Update` asks for tags) in one transaction, one audit `page.update` with the tags field per page, then emits each page and the workspace's `tags` event. Pages the person can see but not edit keep the old name and are counted in `skipped`; the old name's colour is then kept for them. When another visible page already has the new name the call is refused with 409 `tag_exists` (data `tag`) unless `merge` is true, so the window and agents ask first. A case-only rename is not a merge. The colour moves to the new name unless the new name already had one. The answer carries the changed page ids so the window updates without waiting for the events. `Prior` and `PriorColors` (not in the JSON) are for the MCP undo.

### internal/mcp/tools_write.go · set_tag_color and rename_tag
- refers-to: internal/mcp/tools_write.go :: `set_tag_color`, `rename_tag`, `oneWorkspace`, `tagColor`, `setTagColor`, `renameTag`, the `tag.color` undo; agents/manifest.json (written by `./form-md agents manifest`)
- kind: feature
- logged: v0.69.0 · 2026-12-18

Agents get the window's two tag commands. Both record undo steps in the run: `set_tag_color` the colour before; `rename_tag` a `page.update` with the old tags for each page it changed and a `tag.color` step with both names' old colours, so `undo_run` puts the pages back first and the colours after. `tag.color` keeps the workspace id in the op's page column, which agentrun passes through as is. `rename_tag` refuses a merge without `merge: true` and says so in its description, so an agent asks the person. The manifest now lists 38 tools.

### internal/collection/query.go, service.go, public.go, schema.go · the empty group and custom option colours
- refers-to: internal/collection/query.go :: `Grouping.HideNone`, `Grouping.skip`; internal/collection/service.go :: `makeGroups`, the lanes loop; internal/collection/public.go :: the published board's groups; internal/collection/schema.go :: `hexColor`, `validColor`
- kind: feature (tester: "completely hide the 'No tag' in views (like Board, Table...)")
- logged: v0.69.0 · 2026-12-18

A grouping saved with `hide_none` leaves out the group of rows with no value (key "", labelled "No" and the property) in the query, in sub-group lanes and on a published board, with or without rows; `HideEmpty` keeps its meaning (any group with no rows). Only the group is left out; the rows themselves and the view's filter are unchanged. An option colour may now be `#rrggbb` besides the ten names; a bad value still falls back to a palette name as before. Charts and the published site's board colour only by name, so a custom option colour shows there as the default colour.

### tools/notices/main.go · FormVis credited
- refers-to: tools/notices/main.go :: `listed`; NOTICES.md (written by `go run ./tools/notices`)
- kind: notice
- logged: v0.69.0 · 2026-12-18

The colour picker in web/src/ui/colour is FormVis code by way of FormMorpheus 0.89.0, same author, Apache-2.0; it has a row in the listed components.

## v0.70.0 · the 0.69.0 follow-ups {#editing-followups-0-70}

### internal/collection/query.go, service.go, chart.go · label keys for the labels the server makes
- refers-to: internal/collection/query.go :: `groupKey.lk`, `groupKey.la`, `GroupOut.LabelKey`, `GroupOut.LabelArg`, `LaneOut`, `groupKeys`, `bucketise`; internal/collection/chart.go :: `ChartPoint`, `ChartSeries`; internal/collection/service.go :: `makeGroups`, the lanes loop
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

The empty group ("No" and the property), the checkbox groups (Checked, Unchecked) and the status groups (To do, In progress, Complete) were English in every language. Each now carries `label_key` (`none`, `checked`, `unchecked`, `todo`, `doing`, `done`) and, for `none`, `label_arg` with the property name, on query groups, lanes, chart points and chart series; the window translates them (web/HASHOUT_LOG.md #editing-followups-0-70). `label` keeps the English text for agents, the published site (which is English throughout) and older windows. Date, number and true or false group labels are unchanged.

### internal/collection/schemaops.go · restoring a deleted property under its id
- refers-to: internal/collection/schemaops.go :: `SchemaOp.Restore`, `restoreID`, the `add` case
- kind: feature
- logged: v0.70.0 · 2026-12-18

Deleting a property removes it from the schema but leaves its values in the rows, keyed by its id. An `add` with `restore: true` and the property's own id keeps that id when it has the shape of a property id (eight characters of the id alphabet) and no property of this database has it, so the window's undo brings the values back with the property. Without `restore`, or for an id in use, a new id is made as before. A two-way relation's pair is not rebuilt; the window does not offer undo for that.

### internal/site/render.go, module.go · custom colours on a published board
- refers-to: internal/site/render.go :: `scope.optionColour`, `tintCSS`, `csp`, `boardHTML`, `head`, `renderPage`, `writePage`; internal/site/module.go :: `serve`
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

A board column took its colour only from a preset name (`data-oc`), so a `#rrggbb` option showed the default colour. The site's CSP allows only `style-src 'self'`, so the colour cannot go in a style attribute. A custom colour is written as `data-oc="x<hex>"` and remembered on the request's scope; the head then carries one `<style>` with a `--oc` rule per colour, and the response's CSP adds that block's sha256 to `style-src`, so nothing else inline is allowed. For this the database page's table is rendered before the head, as a document's body already was. Responses without custom colours keep the fixed policy; an exported site has no CSP and keeps the block as is.

## v0.71.0 · one MCP command {#mcp-run-0-71}

### cmd/form-md/bridge.go, token.go; internal/mcp/offline.go · the bridge answers for itself
- refers-to: cmd/form-md/bridge.go :: `bridge`, `checkMCP`, `forward`; cmd/form-md/token.go :: `keptToken`, `saveToken`, `forgetToken`, `runningBase`; internal/mcp/offline.go :: `Offline`, `offlineMethods`; cmd/form-md/main.go; form-md; form-md.bat
- kind: fix
- logged: v0.71.0 · 2026-12-21

`run mcp`, `mcp` and `--mcp` are one command, the same in every Form app. The bridge only forwarded, so a client that started it while form.md was closed, or without a token, had its `initialize` refused and showed the server as broken. `Offline` builds the real MCP server over stand-ins for the window, the family apps and the agent runs, and answers only the methods in `offlineMethods`, none of which reads a page; the lists are therefore the server's own and cannot drift. When a server answers with a token, its answer is used; its own answer is the fallback when there is no token or no server. A tool call without a token says how to get one. The bridge no longer starts a server for the first message or a list, only for a call.

The app keeps no API token it could hand over: the window's session is held in memory and personal tokens are stored as hashes. Making one without asking would give every program on the computer write access, so the person saves one: `--save-token` reads it from standard input (never from the command line, which other programs can see) into the computer's password store under service `formmd`, one entry for this computer and one per remote address, so a token never goes to another server. go-keyring and wincred are MIT, godbus/dbus is BSD 2-Clause; all are plain Go, so the build stays without cgo.

### internal/startup/address.go · which port the open app is on
- refers-to: internal/startup/address.go :: `KeepAddress`, `RunningAddress`; internal/app/app.go :: `Run`
- kind: fix
- logged: v0.71.0 · 2026-12-21

The desktop app takes another port when 8750 is in use, and the bridge then asked the wrong one. In desktop mode the server writes `desktop.address` in its data folder with its process id, when that process began and its address, and removes it on the way out. A file left by a crash is ignored: the process must be alive and have begun at that time, and the address must be this computer's.

### agents/manifest.json · how to start it
- refers-to: internal/server/agents_manifest_test.go
- kind: feature
- logged: v0.71.0 · 2026-12-21

`mcp.launch` names the installed app's program and `["run", "mcp"]`, written by the same test that writes the tool list.

## v0.71.2 · who can open what, and work that is kept {#access-and-kept-work-0-71-2}

### internal/auth/confirm.go · sign-up by email domain
- refers-to: internal/auth/confirm.go :: `sendSignupConfirm`, `signupClaimEmail`, `handleAcceptConfirm`; internal/auth/users.go :: `handleSignup`; internal/auth/invites.go :: `handleGetInvite`, `handleAcceptInvite`
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

With `auth.signup` on `domain` the account is made when the mailed link is opened. The link carries the address and its end, sealed with the instance's box, so there is no table of people who never confirmed; it works once because the account then exists. It is built from `instance.public_url` only, never from the request's Host, which the sender chooses. Without mail or a public address there is no way to confirm, so sign-up is refused rather than let through. The name and password typed on the form are not kept: whoever opens the link sets them, because only that person is known to read the address. The link uses the invitation's page and routes, told apart by the prefix `c~`. A mail that cannot be sent has a code of its own; `mail_failed` is the sentence of the mail test.

### internal/page/write.go · changing who a page belongs to
- refers-to: internal/page/write.go :: `Update`, `Move`, `moveAcross`, `mayRehome`, `reach`
- kind: fix
- logged: v0.71.2 · 2026-12-25

Visibility and a move to another workspace need full access, or being the maker with no other person's private page above. A move inside the workspace needs the same only when it changes who is reached: `reach` writes down the shared space, the private owners and the running shares above the old and the new place and compares the two. Putting pages in order and moving them among pages the same people see stay at edit. `owner_id` is written only when the page becomes private.

### internal/workspace/workspace.go, internal/page/access.go · leaving a workspace
- refers-to: internal/workspace/workspace.go :: `dropMember`, `RemoveMember`, `SetAccess`; internal/page/access.go :: `viewer`, `Readers`
- kind: fix
- logged: v0.71.2 · 2026-12-25

Every way out of a workspace (the member list, an administrator, SCIM) goes through `dropMember`, which also takes the person out of its groups and shared spaces. The group part of `viewer` and `Readers` joins `workspace_members` as well, so data folders from earlier versions need no migration. Shares given by name are guest access and stay.

### internal/page/shares.go · shares that ended, and links
- refers-to: internal/page/shares.go :: `Share`, `GrantLink`, `AcceptGuest`, `Sharing`
- kind: fix
- logged: v0.71.2 · 2026-12-25

`created_by` says where a share came from, and turning a link off deletes the shares it made. A share by name therefore takes over `created_by`. A link replaces only a share that has ended, or one from a link with a lower level; it never lowers or shortens a share given by name. `Sharing` leaves out what the reader may not see: guests get their own entry, members without full access get names without addresses, and a title above the page is replaced by `from_hidden`.

### internal/page/write.go, teams.go · private pages through the trash
- refers-to: internal/page/write.go :: `Restore`; internal/page/teams.go :: `DeleteTeamspace`
- kind: fix
- logged: v0.71.2 · 2026-12-25

`visibility` is stored on the page that was made private, and pages below it rely on it. A page restored to the top level takes the nearest private page's owner and the shared space of its old root. Deleting a shared space that is not open makes its trashed pages private to their maker, or to the person who deletes it when the maker has left, because the foreign key would otherwise leave them with the workspace.

### internal/collection/eval.go, results.go · private rows
- refers-to: internal/collection/eval.go :: `visible`, `evaluator.snap`; internal/collection/results.go :: `ordered`; internal/collection/service.go :: `Get`, `SearchRows`, `unseenBy`, `keepLinks`
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

Each request works on a copy of the snapshot without the private rows the person may not open, so views, counts, charts, relations, rollups and exports need no check of their own. `withheld` is part of the result cache's key. If the list of private rows cannot be read, every row is withheld. A nil principal is the server's own indexing and sees all; anything that answers a person must pass one. Because a person is not shown every link of a relation cell, saving it puts back the ones they could not see.

### internal/collection/cache.go · a snapshot is never changed
- refers-to: internal/collection/cache.go :: `snap.clone`, `refresh`, `setSchema`, `refreshMu`
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

Readers held a lock on each database they touched, and two related databases could wait for each other for good. A write now clones the snapshot (the rows are shared, only the map and the order are copied) and swaps it in; readers take no lock. `refreshMu` lets one refresh run at a time, or an older read could be stored over a newer one.

### internal/collection/schemaops.go · relations to other databases
- refers-to: internal/collection/schemaops.go :: `mayLink`, `mayChange`, `addPair`, `dropPair`; internal/collection/service.go :: `cleanSchema`
- kind: fix
- logged: v0.71.2 · 2026-12-25

A new relation needs read access to its target, a pair the right to change the target's columns. The refusal uses the words for a database outside the workspace, so it does not say that the database exists.

### internal/site/published.go · what a published database shows
- refers-to: internal/site/published.go :: `narrow`, `embeds`, `underRow`; internal/collection/public.go :: `Published`, `publicRows`, `PublicProps`
- kind: fix
- logged: v0.71.2 · 2026-12-25

Row pages, the site map and files follow `sc.pages`, so rows that no published view returns leave it, with the pages below them. Published views are each database's first view and the views placed on published pages that are not rows. The placed views are found by rendering the pages once and kept per site under a stamp of the pages' `updated_at` and the edits still in memory (`doc.Unwritten`).

### internal/files/files.go · files of copies, and files without a page
- refers-to: internal/files/files.go :: `CopyFor`, `copyStored`, `canRead`, `shownTo`, `MayOpen`, `List`; internal/page/page.go :: `SetFileCheck`, `fileInWorkspace`; internal/site/site.go :: `Publish`
- kind: fix
- logged: v0.71.2 · 2026-12-25

A duplicated page gets its own copies of the files that belong to the copied pages (a hard link where the disk allows it); a file of any other page keeps its id, so a copy never opens a file to more people. Ids have one length, so replacing them inside the stored document keeps it valid. Deleting a page for good sets `files.page_id` to NULL: such a file is read by its uploader and by members who can open a page that shows it, the same references `Sweep` goes by. A cover, an icon and a site's preview picture are accepted only from a person who can open the file; the present value may be sent again by anyone who may edit the page.

### internal/webhook/webhook.go · events about pages that are not open to every member
- refers-to: internal/webhook/webhook.go :: `enqueue`, `attach`, `openToMembers`
- kind: fix
- logged: v0.71.2 · 2026-12-25

`attach` looked at the page alone; a page below a private one now counts as private. `detail` and `changes` come from the audit log and hold titles and text, so they are left out by the same question, asked through `Readers`. Pages of an open shared space keep them. A page that is gone cannot be asked and counts as closed. A `siem` hook gets the full entry: it is the audit log, which the workspace's admins read in full.

### internal/search/search.go · migration 0032, words typed before a stop
- refers-to: internal/search/search.go :: `prepare`, `drain`, `write`, `path`; internal/store/migrations/0032_search_pages.sql
- kind: fix
- logged: v0.71.2 · 2026-12-25

The list of pages to index lived in memory. `search_pages` keeps the `updated_at` each page was indexed at, and a start indexes the pages that differ, which covers a crash too. The first start after the update finds the table empty and indexes everything once. The table's name starts with `search_`, so the cloud sync digest leaves it out like the others.

### internal/doc · saving that fails, copies, offline text and migration 0033
- refers-to: internal/doc/room.go :: `flush`, `planFlush`, `setUnsaved`; internal/doc/service.go :: `unload`, `Copy`, `lockSoon`; internal/doc/versions.go :: `KeepOffline`; internal/doc/conn.go :: `open`, `syncMessage`; internal/store/migrations/0033_version_label.sql
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

A room with unsaved updates stays in memory and tries again every five seconds, and tells its windows (`unsaved`). `Copy` runs inside a transaction that holds the only writer, while lock holders here wait for that writer: it must never block on `s.mu` or `r.mu`, so it tries for a tenth of a second and then copies what is stored. Compaction starts a new document generation that old copies cannot merge into; `POST /api/pages/{id}/offline-copy` stores such a copy as a version with the label `offline`, and `dropped` in the `opened` message says that updates sent during the change of generation did not count.

### internal/collection/query.go, formula/funcs.go · days, months and weeks
- refers-to: internal/collection/formula/funcs.go :: `AddMonths`, `between`, `wall`, `monthsBetween`; internal/collection/query.go :: `WeekStart`, `firstDay`, `filterVal.blank`
- kind: fix
- logged: v0.71.2 · 2026-12-25

Days and weeks count what the clock shows, hours and shorter count real time. Month steps stay in the month they land in. The window sends the first day of its week in the cookie `formmd_week`, because without a setting it follows the locale, which the server does not know; a chosen setting wins, and Monday is the default without either. A filter whose value is not filled in yet still lets every row through.

### internal/transfer/export.go, internal/collection/csv.go · whole exports, decimal commas
- refers-to: internal/transfer/export.go :: `leave`, `writeLeft`; internal/collection/csv.go :: `ExportAll`, `decimalComma`, `wholeHead`; internal/transfer/markdown.go :: `dropPageProps`, `frontMatter`
- kind: fix
- logged: v0.71.2 · 2026-12-25

An export is a copy to keep, so it does not follow a view; the button on a view still does. The archive is written while it is sent, so what is missing is known only at the end: it goes into `Not in this export.txt`, and an `export` event tells the person's window. Whether a comma is a decimal mark is decided per column: one value such as 1,234 is unclear, a column rarely is.

### internal/doc/html.go, internal/ops/backup.go, internal/automation/exec.go · smaller ones
- refers-to: internal/doc/html.go :: `cellSpan`, `maxSpan`; internal/ops/backup.go :: `swapInPlace`; internal/automation/exec.go :: `zoneOf`, `Env.now`
- kind: fix
- logged: v0.71.2 · 2026-12-25

A cell's span is a number from the document and counts as 1 to 1000 wherever a table is written. An in-place restore undoes its moves in reverse when one fails, and names the folder with the earlier files if that fails too. Today and Now use the zone of the schedule, else of the person who acted, else the server's.

## v0.72.0 · translation memory, terms and exchange files {#translation-memory}

### internal/translation/tm · one specification, two implementations
- refers-to: internal/translation/tm/types.go; text.go :: `normalise`, `tokenise`, `compare`, `distance`; checks.go :: `Check`; split.go :: `Split`; formai-binaries/formtranslate/SPEC.md and its `vectors/`
- kind: feature
- logged: v0.72.0 · 2026-12-26

The scores, checks, term finding and exchange files are those of formtranslate, which FormPDF uses in Python: a team can move a TMX, TBX or XLIFF file between the two and see the same matches and findings. The specification decides, not this code; a change starts there. Scores are worked out in whole ten-thousandths so that no rounding differs. `Split` follows the engine's `segment.py`; its language argument is not used yet, because the engine's rules do not depend on the language.
The text of a segment holds inline codes as `{1}`, `{2}`. `Document.Codes` says which of those are codes and what they stand for, `Document.Places` which unit a segment came from and the text after it, so `Segment` keeps the shape both apps share. A `{1}` with no entry in `Codes` is written as plain text and still has to survive translation.
A segment id goes into the file as an XML name, so `WriteXLIFF` takes only letters, digits and `._:-`.

### internal/translation/tm/memory.go; internal/store/migrations/0034_translation.sql · the index
- refers-to: `Lookup`, `search.near`, `search.postings`, `writer.put`; tables `tm_pairs`, `tm_units`, `tm_words`, `tm_counts`, `tm_contexts`
- kind: feature
- logged: v0.72.0 · 2026-12-26

Everything hangs on `tm_pairs`, which belongs to a workspace, and every index word starts with the pair's number, so a lookup cannot reach another workspace's entries. Deleting the workspace deletes the pairs and, by cascade and the `tm_units_gone` trigger, all the rest.
A match of 0.70 or more shares most of its tokens with the text, so it holds at least one of the text's few rarest tokens; only their entries are read. The low eight bits of an entry's id are its length in tokens, and the index words carry a length band, so entries of an impossible length are never fetched, and a longer entry, which must share more, is looked for under fewer tokens. `probeCost` is roughly how many index rows cost as much as fetching and comparing one entry; reading a common token's list to thin out a few hundred candidates is slower than comparing them.
The index table is contentless with `contentless_delete`, so the texts are stored once.

### internal/translation/tm/tmx.go, tbx.go, xliff.go, xml.go · files from outside
- refers-to: `stream`, `meter`, `ImportTMX`, `ImportTBX`, `ReadXLIFF`
- kind: feature
- logged: v0.72.0 · 2026-12-26

encoding/xml never expands declared entities; a file that declares any is refused as well, with a line number. The size, the depth, one piece of markup and one text are bounded. A TMX file can be far larger than memory, so it is read twice, once to find out that it is whole and once to store it in batches of 1,000, so other writers get their turn; a broken file stores nothing. That needs a reader that can seek; another reader is held in memory up to 64 MB. TBX and CSV files are read whole before the transaction begins.
A context key is stored as a hash of the neighbours' texts, as the specification says, and is written into TMX as such.

### internal/translation/tm/terms.go · deleting a pair
- refers-to: `TermDelete`, `TermList`
- kind: feature
- logged: v0.72.0 · 2026-12-26

A concept may have several names in each language, and the list shows them in pairs. Deleting a pair removes its target name, unless that is the only target of several source names: then the source name goes, so the other rows stay. A concept left with one language is removed.

## v0.72.0 · translation jobs {#translation-jobs}

### internal/doc/nodes.go · text into a block in place
- refers-to: internal/doc/nodes.go :: `PageNodes`, `SetTexts`, `setText`, `sameRuns`
- kind: feature
- logged: v0.72.0 · 2026-12-25

`Apply` replaces a whole block, which moves a cursor beside it and cannot reach a toggle's title or a caption. `SetTexts` empties and refills only the inline content of one block, or sets one text attribute, and writes nothing when the content is the same. A block that holds a person's cursor is left alone for tokens and agents, as in `Apply`, and reported as busy. `PageNodes` checks no access: it is for a caller that has checked it or that follows a source page for nobody in particular (`syncDoc`).

### internal/translation/text.go · placeholders and sentences
- refers-to: internal/translation/text.go :: `tokens`, `localise`, `pieces`, `compose`, `between`, `outline`, `render`
- kind: feature
- logged: v0.72.0 · 2026-12-25

A block's runs become tokens: text, the start and end of a group of marks, an inline node, or a `{n}` typed by a person. The block is split into sentences after that, and each sentence is numbered by itself, so the same sentence has the same text in every block and the memory finds it. A typed `{n}` keeps its own number and the others pass over it, which also keeps the numbers of an imported XLIFF. A pair of marks may begin in one sentence and end in another: `Pair` joins them for the whole block and `compose` puts the block together at once. A splitter that does not give back exactly the text it was given is ignored for that block. A sentence with nothing but placeholders is stored as `fixed`, so the block can be put together, and is never shown.

### internal/translation/segments.go · following the source
- refers-to: internal/translation/segments.go :: `reconcile`, `restructure`, `touch`, `syncDoc`, `writePage`; internal/translation/service.go :: `hold`
- kind: feature
- logged: v0.72.0 · 2026-12-25

`pages.OnChange` runs under the document service's locks while a page is unloaded, so `touch` only starts a timer. Segments are matched by the same text in the same block, then by the same text elsewhere (a block that was cut and pasted), and what is left in a block is paired in order as changed. `before` keeps the text the translation was made from until it is written again; an edit that is taken back clears it. The target page follows the shape of the source top-level block by top-level block, from `outline`, the ids and shapes it last followed: a block a translator added has an id that is not in there and stays. `shape` leaves out empty attributes: a window writes the defaults that Markdown leaves out, and the first key pressed in a block would replace its translation as a whole. A block that lost its last sentence is written as the source has it (`how.bare`), or its translation would stay. Blocks are deleted last, because the first and last block of a page leave an empty paragraph behind. The page is changed as the job's creator, else the translator, else the reviewer, whoever still may; when none may, only the segments change and the next person's action (`settle`) brings the page along.
A source edit writes to the target page only where a sentence has no translation, so a changed sentence keeps showing its old translation.

### internal/translation/typed.go · what a person types into a target page
- refers-to: internal/translation/typed.go :: `takeBack`, `divide`, `cuts`, `mark`, `takeTyped`, `holding`; internal/translation/segments.go :: `writePage`, `restructure`, `Edit`, `Restore`; internal/doc/nodes.go :: `SetTexts`, `TextSum`, `AtomKey`, `adopt`; internal/store/migrations/0035_translation_written.sql
- kind: fix
- logged: v0.72.0 · 2026-12-26

A segment write used to put its text over whatever the block held. `translation_written` keeps two sums for each block or caption: what the page held after the last write, and what the segments said then. The page differs from the first: somebody typed. The segments differ from the second: they are ahead of the page, because a write was refused or a person's cursor was in the block. Only the first: the typed text is taken into the segments. Both: neither side may win unasked, and the block is left alone.

`takeBack` runs under the document's lock before every write, and about two seconds after a change of the target page. `SetTexts` compares the sum once more under the room's lock, so a key pressed between the two is safe as well. `divide` finds the one segment that holds all of the change, else splits the block again and accepts it only when there are as many sentences as segments. The result is composed and compared with the page without its white space; when it differs the block is `kept`. So a wrong guess can cost the taking back, never the words.

`TextSum` leaves out what a window or FormCite fills in by itself (a formula's drawing, a mention's name, the text and style of a citation), and `adopt` keeps the page's own copy of such a node when a segment is written, unless the source's copy changed.

A top-level block that holds kept text is neither replaced nor deleted when the source changes shape; its old sum stays in `outline`, so it follows later. A segment taken back in the same call refuses the write (`segment_changed`) even without `updated_at`, and is left out of an approval.

Undo compares `updated_at` with what the agent's write left, because the person and the agent have the same user id.

### internal/translation/jobs.go · where a target page goes, and who may
- refers-to: internal/translation/jobs.go :: `addTarget`, `fill`, `approver`, `able`, `advance`, `notify`; internal/translation/segments.go :: `shared`, `approved`
- kind: decision
- logged: v0.72.0 · 2026-12-25

A target page is a child of its source page. Beside it, the translation of a private top-level page would be open to the workspace. A document of a job is seen with view access to both pages, because a segment shows both texts, and a job with no visible document answers 404. Approval needs edit access or being the named reviewer, so a person invited to translate cannot approve their own work.
Memory is shared by the workspace and pages are not, so approved text goes in only when `Readers` gives the whole workspace for both pages, or the job says `share_memory`. A guest with a shared page never gets memory or terms.
A job's title is stored only when somebody gave one. Otherwise `fill` takes the title of the first page the reader can see: the first page's own title told people about a private page in a job with several. `moveJobs` moves a job with its pages, and `shared` also asks that both pages are in the job's workspace, or a page moved away would go on feeding the memory of the workspace it left.
Assigning, asking for a review and a due date use the inbox kinds `assign` and `reminder`, which people already have settings for. `translation` is new, for a return, an approval and a source that changed; its two sentences are in server-translation.json in 25 languages.

### internal/translation/worker.go · the machine translation program
- refers-to: internal/translation/worker.go :: `find`, `argv`, `start`, `read`, `ask`, `Stop`; internal/config/config.go :: `TRANSLATE_WORKER`
- kind: feature
- logged: v0.72.0 · 2026-12-25

One JSON object per line on standard input and output, one request at a time. An end during a request starts it once more; a timeout does not, since it would double the wait. A line over 32 MB ends it. The output pipe is closed on a kill, because a child of the program could keep it open and the reader would wait for ever. It gets a short list of environment variables, so no key or token of the server's reaches it. A `.bat` or `.cmd` is refused: Windows runs those through its shell. The server's shutdown does not wait for `Stop`, so `Drain` calls it again and waits for the first call to finish; without that the server could be gone before the program was. Ten idle minutes stop it, since a loaded model holds about 1 GB.

### internal/translation/undo.go, internal/mcp/tools_translation.go · agents
- refers-to: internal/translation/undo.go :: `Snapshot`, `Undo`; internal/translation/segments.go :: `Restore`; agents/manifest.json
- kind: feature
- logged: v0.72.0 · 2026-12-25

A write records the segments as they were. Undo leaves a segment that was changed since, or whose source changed. It does not take approved text back out of the memory. The manifest now lists 47 tools, 21 of them read-only.

## v0.72.0 · citations from FormCite {#formcite}

### internal/cite · the connection
- refers-to: internal/cite/client.go :: `address`, `send`; internal/cite/service.go :: `Pair`, `Poll`, `Status`, `Forget`; internal/cite/module.go :: `near`; internal/store/migrations/0034_formcite.sql
- kind: feature
- logged: v0.72.0 · 2026-12-25

Each person pairs for themselves, as host `formmd`: the library and the consent are theirs, not the instance's. FormCite hands the token out once, on the poll after the approval, so it is saved before anything else is answered; it is sealed with the same box as the other stored credentials and never sent to the browser. The request's secret is in memory only: a restart in the middle means asking again. The port comes from FormCite's `engine.json`, then `FORMCITE_ENGINE_PORT`, then 8330, and the address is always 127.0.0.1, without a proxy and without redirects. The scope asked for is `write` because of one route, adding a source the person does not have; FormCite lets the person approve reading only, and everything but that route works then.

FormCite answers only on its own computer. So `near` asks more than whether the server can reach it: the request must come straight from this computer (`claudecode.Direct`, the terminal's rule), and an `Origin` or `Referer` that names another host is refused too, for a proxy that forwards without saying so. On a hosted server a person would otherwise search the library of whoever runs the server. `GET /api/cite/status` answers there with `available: false`; every other route answers `cite_elsewhere`. API tokens and agents cannot reach these routes.

Migration 36: the fixes of v0.71.2 have 32 and 33, the translation work of the same day has 34 and 35, and the store's tests want no gap once they are together.

### internal/cite/service.go · formatting a page
- refers-to: internal/cite/service.go :: `Document`, `trim`, `AddToLibrary`; internal/cite/rich.go :: `rich`
- kind: feature
- logged: v0.72.0 · 2026-12-25

The whole page goes to FormCite's `/document` in one call, because a numeric style numbers by first citation and an author-date style tells names apart across the document. An id is known only to the library it came from, so every source is looked up first. When `/status` lists `sent-items` in its `features`, the page's own CSL-JSON is sent for the ones the library lacks. FormCite 0.20.1 and older takes ids only: there they are named in `missing` and nothing is formatted. `AddToLibrary` imports their CSL-JSON (a duplicate is matched, not added) and `cite_items` remembers which item stands for which source for that person, so the ids in the page stay as they are and two people do not rewrite each other's. The CSL-JSON goes back to the page with the abstract, notes, keywords, files and tags taken out: the page is shared, the library is not.

FormCite's HTML is not kept. `rich` reads it into runs of text with italic, bold, underline, small caps, raised and lowered, so nothing from the page or the library is ever written as markup. FormCite does not escape the words of a record in its HTML, so a title holding tags would lose words or gain formatting there: when the runs do not spell the same text as FormCite's plain answer, only the plain text is kept.

### internal/doc/cite.go · the two nodes, and windows that do not know them
- refers-to: internal/doc/cite.go :: `holdsCitations`, `citation`, `bibliography`, `raise`; internal/doc/room.go :: `onUpdate`, `loadRoom`; internal/doc/conn.go :: `open`
- kind: feature
- logged: v0.72.0 · 2026-12-25

`citation` (inline) and `bibliography` (block) are atoms: `items`, `text`, `rich`, `style`, `locale`, `stale`, and `style`, `locale`, `entries`. The formatted text is in the node, so the server renders, searches and exports them without FormCite. Markdown, and so Word and PDF, gets plain formatted text with no comment beside it; reading it back makes ordinary text. Raised numbers become the Unicode ones, as Markdown has no mark for them.

y-prosemirror deletes a node whose name its schema does not have, from the shared document, as soon as it draws the page. A window still running an older version would therefore strip every citation for everyone. A window now says which schema it has when it opens a page (`schema: 1`); one that says nothing is refused a page that holds either node, with `denied`, which every released window shows as "The content could not be opened. Reload to try again." When the first citation arrives while an older window has the page open, that window is refused in place of being sent the update, and what it sends after is not applied; its text stays in its own store and is sent after the reload. Pages without citations open in it as before. The test is for the node's type byte, length and name in the update's bytes: cheap, and a false match only asks an older window to reload.

## v0.73.0 · translation reuse {#translation-reuse}

### internal/translation/repeat.go · repeated segments
- refers-to: internal/translation/repeat.go :: `Write`, `repeat`, `repeatIn`, `Segment.open`, `TakeBackFill`; internal/store/migrations/0038_translation_reuse.sql
- kind: decision
- logged: v0.73.0 · 2026-12-28

`Write` is `Edit` and then the fill, so a person's save and an agent's write go the same way; the memory's own fill still uses `Edit` and starts nothing. Only a segment that has just become settled, or whose settled text changed, starts a fill. The match is the exact source text with its placeholders, not a score: anything looser is a suggestion for a person to take. Reviewed, approved, locked and person-written text is never replaced, and what is filled is `translated`, never approved, so it reaches the memory only when somebody approves it.

The fill can fail without failing the save: the person's own text is already stored, and the reason goes to the log. Each page is held while it is filled and what was typed into it is taken back first, as with every other write. New jobs start at `forward`; the migration leaves the jobs that exist at `off`, because their translators did not ask for text to appear in other segments.

`TakeBackFill` gets the earlier segments back from the client, which is why it refuses any that claim to be reviewed or approved: an undo must not be a way to approve.

### internal/translation/analysis.go, tm/phrase.go · counts and phrase search
- refers-to: internal/translation/analysis.go :: `Analyse`, `Phrase`; internal/translation/tm/phrase.go :: `Store.Phrase`, `Size`, `Inside`
- kind: feature
- logged: v0.73.0 · 2026-12-28

A segment is counted in one band, the best one it reaches: repeated in the job, then the memory, then other segments earlier in the job. Text under 75 percent alike counts as new, since the editor offers nothing below that. `Inside` compares a segment with the earlier texts of the job and is left out over 5000 different ones, where it would take too long for a request; the answer says so in `inside`.

`Phrase` finds candidates through the memory's word index and then checks whole words in order, so the place it returns can be marked in the text.

### internal/cite/files.go · words in FormCite's PDFs
- refers-to: internal/cite/files.go :: `Passages`, `Text`; internal/cite/service.go :: `Status`; internal/cite/client.go
- kind: feature
- logged: v0.73.0 · 2026-12-28

FormCite 0.21.0 added a search in the text of attached files and said form.md uses it; form.md did not. `files` in the status is true when FormCite lists `file-search` and `file-text`. The passages are read live and never stored. `~` in `FORMCITE_DATA_DIR` is expanded because FormCite does it too, and the two have to agree on the folder.

Known gaps: a data folder moved by a setting only FormCite sees leaves form.md looking in `~/FormCite`; on Android both apps keep their folder private and FormCite's port changes at each start. Both need FormCite to say where it is in a place both can read.

The agent manifest lists 49 tools, 23 of them read-only.

## v0.74.0 · meetings {#meetings}

### internal/speech/ · speech on this computer
- refers-to: internal/speech/catalog.go; internal/speech/install.go :: `Install`; internal/speech/engine.go :: `Live`, `Words`, `Speakers`, `Detect`
- kind: decision
- logged: v0.74.0 · 2026-12-29

The programs are sherpa-onnx's own builds, started as separate programs and fed files, so the form.md binary stays free of cgo and a crash in a model cannot take the server down. Every download has its size and SHA-256 in the catalogue; one that differs is refused. They run one at a time, because two at once on a small computer make the live transcript fall behind.

`Live` appends a second of silence to each window. Without it, speech that ran to the end of a window was never closed by the voice detector and its words were lost. The speaker threshold is 0.9: at the default of 0.5 a two-person sample came out as five. When people say how many they were, that number is used instead.

### internal/meeting/live.go, turns.go · from live to final
- refers-to: internal/meeting/live.go :: `session`, `settle`, `replace`, `number`; internal/meeting/turns.go
- kind: feature
- logged: v0.74.0 · 2026-12-29

Live lines come from windows of about twelve seconds. Speakers are worked out every 40 seconds over the last 120, matched to the speakers known so far by overlap. The final pass goes through the whole sound and replaces the live lines, except lines a person corrected; names stay with the speaker they overlap most. Speakers are numbered at the end, so a provisional speaker that vanished leaves no gap.

With the sound of a call shared, the microphone also hears the call through the speakers. Lines of the microphone that repeat what the call said at the same moment are dropped.

### internal/meeting/audio.go · the sound
- refers-to: internal/meeting/audio.go; internal/store/migrations/0039_meetings.sql
- kind: decision
- logged: v0.74.0 · 2026-12-29

Pieces are written through the data folder's key, with their place in samples as the name, so the same piece sent twice after a lost connection changes nothing. They are deleted after the final pass unless a person keeps them, and are not in backups: a backup would hold the voices of people who never agreed to that.

### internal/meeting/service.go :: `open`, `Note` · agents and who saw what
- kind: security
- logged: v0.74.0 · 2026-12-29

Every read goes through `open`. An agent is anything but a signed-in window. The default is `off`, since the people in a meeting did not choose the agents of whoever owns the page. A read by an agent and a transcript sent to a provider write a row in `meeting_access` in the same call that hands the text over.

### internal/meeting/summary.go :: `Sourced` · sources
- kind: decision
- logged: v0.74.0 · 2026-12-29

A model is told to end each decision and task with a time. It is not believed: times no line has are removed and points without one are marked. This finds invented sources, not a wrong reading of a real line.

## v0.75.0 · names from the call {#meeting-services}

### internal/meeting/connect.go, routes_services.go · Zoom, Google Meet, Teams
- refers-to: internal/meeting/connect.go :: `Connector`, `Recent`, `Official`; internal/meeting/routes_services.go; internal/store/migrations/0040_meeting_services.sql
- kind: decision
- logged: v0.75.0 · 2026-12-29

Zoom's live feed of a call needs a paid Developer Pack beside the plan, so it is not used. The words come from the sound on the person's own computer, and the names from the transcript Zoom makes of a cloud recording, which a plan with cloud recording includes and a free, user-managed General app may read. Teams and Google Meet have no live feed a local program can use at all.

Sign-in uses PKCE and a state that belongs to the person who started it; the return address refuses the state of anyone else. Refresh tokens are sealed with the instance's box, one per person and service. Download addresses come from the service's answers, so each is checked against that service's hosts before a token is sent to it.

### internal/meeting/official.go · putting names on lines
- refers-to: internal/meeting/official.go :: `ParseTranscript`, `Apply`, `Empty`
- kind: feature
- logged: v0.75.0 · 2026-12-29

The two transcripts start at different moments and hear different words. `Apply` first finds the shift that makes the most words agree, then gives each recorded line the name that covers it best. Only names move; the recorded words and corrections stay. A transcript without names is refused with a message that says where the service hides them.

## v0.76.0 · agents in meetings, checks and approval {#quality}

### internal/mcp/tools_meeting.go, internal/meeting/list.go · meeting tools
- refers-to: internal/mcp/tools_meeting.go; internal/meeting/list.go :: `List`, `Between`
- kind: feature
- logged: v0.76.0 · 2026-12-29

`meeting_list` shows a meeting an agent may not read, with the reason and without its speakers, so an agent can tell the person what to allow. The transcript goes inside the untrusted markers, since anyone in a call can say something that reads like an instruction. There is no tool for writing notes: the page tools do that, with a run that can be undone.

### internal/translation/quality.go, tm/across.go · findings, acceptance, gate, history
- refers-to: internal/translation/quality.go :: `findings`, `Accept`, `gate`, `gateEdits`, `History`; internal/translation/tm/across.go :: `Across`; internal/store/migrations/0041_translation_quality.sql
- kind: decision
- logged: v0.76.0 · 2026-12-29

An acceptance keeps the source and the translation it was given for and counts only while both are the same, so nobody has to remember to withdraw it. Agents are refused: an agent that wrote a translation could otherwise pass its own mistakes. The gate looks at the text as it will be after the write, because one request may change the text and approve it. It is off for jobs unless somebody turns it on, so nothing changes for running work.

`same-target` skips sources under twelve characters: short ones, such as Yes and OK, share a translation all the time.

History is written by a trigger, so no write path can forget it. It holds the last thirty versions of a segment and skips the drafts a person makes while typing.

The agent manifest lists 51 tools, 25 of them read-only.

## v0.77.0 · files in and out {#translation-files}

### internal/translation/carrier/ · text out of a file and back into it
- refers-to: internal/translation/carrier/carrier.go :: `Open`, `File.Save`, `splice`; `ftxt.go`, `docx.go`, `odt.go`, `html.go`, `rtf.go`, `tags.go`
- kind: decision
- logged: v0.77.0 · 2026-12-29

A reader finds the paragraphs of a file and remembers the bytes each came from. Saving writes the original's bytes and replaces only the paragraphs that were translated, so whatever the reader does not understand survives. FormTxt files are changed in their JSON, for the same reason: keys this code has never heard of stay.

A paragraph is a list of slots: text with its formatting, or an atom such as a picture, a note mark or a field. Slots with the same visible formatting but another look, such as a colour, become a pair of placeholders, because form.md's page has no name for that look and it would be lost. The most common look of a paragraph gets none. Numbers are given in a fixed order, so the same file always gives the same placeholders and nothing about them has to be stored.

FormTxt's engine could convert to every format itself, but it hands its documents only to its own window, and form.md does not go around that. Files are read and written here, against FormTxt's format document.

Tracked deletions keep their text. Notes blocks, which FormTxt fills from the note marks, are filled again from the translated notes.

### internal/translation/carrier/write.go, markdown.go · new files
- refers-to: internal/translation/carrier/write.go :: `Write`, `Paper`, `place`; internal/translation/deliver.go :: `asNew`
- kind: feature
- logged: v0.77.0 · 2026-12-29

A new file has a plain layout on purpose. Zip entries are written with their size and checksum in front: LibreOffice refuses stored entries that have them behind.

### internal/translation/deliver.go · delivery
- refers-to: internal/translation/deliver.go :: `Deliver`, `intoOriginal`; internal/store/migrations/0042_translation_files.sql
- kind: feature
- logged: v0.77.0 · 2026-12-29

The original is a row of its own beside the job, so it goes into backups, moves with the job and is gone when the job is deleted. A placeholder the translation lost is put at the end of its paragraph and counted, because a missing picture is worse than one in the wrong place. Word files used to go through the page importer, which kept pictures in the page but could not give the file back.

## v0.78.0 · the translation program and file conversion {#helper}

### internal/helper/ · a Python of form.md's own
- refers-to: internal/helper/helper.go :: `Manager`, `Install`, `Command`, `source`; fetch.go :: `fetch`, `wheel`, `python`; convert.go :: `Convert`; lock.json; internal/translation/programs.go; internal/translation/worker.go :: `Own`, `Release`
- kind: decision
- logged: v0.78.0 · 2026-12-29

formtranslate and FormTxt's file code are Python and need compiled packages, so form.md brings an interpreter of its own (python-build-standalone) instead of asking for one. Everything is downloaded to `helper/` in the data folder on the user's click, six files at a time, and compared with the SHA-256 in `lock.json` before it is unpacked. The Python source is embedded in the binary and written out by content hash, so it always belongs to the running version. Windows on ARM takes the x64 set, which Windows runs. Linux without glibc's loader, such as Alpine, is reported as unsupported before anything is fetched.

Two parts share the interpreter, so a second one is smaller. Removing a part leaves what the other needs. A program named by `FORMMD_TRANSLATE_WORKER` still comes first.

`lock.json` is made outside the repo: resolve the pins per platform on PyPI, take address, size and hash of each wheel, and prefer the oldest manylinux tag. To change a version, change every platform and run an install on each one that can be reached.

### internal/helper/py/ · what is ours and what is not
- refers-to: internal/helper/py/run.py; formmd_convert.py :: `main`, `add_fonts`, `check_letters`; formmd_columns.py :: `use`, `find_gutter`, `order_items`; formmd_doc.py :: `use`, `in_line`, `floating`
- kind: licence-note
- kind: warning-context
- logged: v0.78.0 · 2026-12-29

`app/` is 40 modules of FormTxt 0.43.0 and `formtranslate/` is formtranslate 0.1.0, byte for byte. Never edit them; a fix goes to their own repository and comes back as a copy. What form.md needs differently is put in from outside: `formmd_columns.use` replaces the PDF reader's column and paragraph functions, because the original joined the lines of two columns side by side and made each line a paragraph.

`formmd_doc.use` adds the pictures of old Word files, which the reader counts and leaves out: those in the text line from the Data stream (`sprmCPicLocation`), floating ones from the drawing store by way of `PlcfSpaMom`. A picture is put into the text as one private character before the paragraphs are built and taken out again as a picture run, so the reader's own walk stays as it is. Floating pictures come to stand in the line they are anchored in. Drawings in Windows Metafile format are still left out and counted, since nothing here can draw them.

`room_for_pictures`: ReportLab starts a paragraph one font size below its top, so a tall picture in the first line covered the text above. Paragraphs whose first line is taller than their type now start at that line's height. `hold_memory` ends a conversion that wants more than 4 GB, because damaged files can ask for any amount.

`add_fonts` gives the PDF writer fonts for Chinese, Japanese and Korean and for tick boxes and other signs. `check_letters` refuses a PDF whose letters no font has, and those of scripts that need shaping, which ReportLab does not do. A wrong PDF is worse than a refusal that names Word as the way out.

### internal/translation/convert.go, deliver.go, files.go · PDF, .doc and layout across formats
- refers-to: internal/translation/convert.go :: `convert`, `wanted`, `reshape`, `asPDF`; internal/translation/deliver.go :: `Deliver`, `Delivery.Layout`; internal/store/migrations/0043_translation_origin.sql
- kind: feature
- logged: v0.78.0 · 2026-12-29

A PDF or .doc becomes a FormTxt file once, on the way in, and the job keeps that file and the name it came with (`origin`). From there it is like any FormTxt job. Another format is always made from the delivered original, never from the page, so styles, tables and page setup come along. Without the converter the old plain file is still made.

### internal/translation/carrier/ftxt.go · page numbers
- refers-to: internal/translation/carrier/ftxt.go
- kind: fix
- logged: v0.78.0 · 2026-12-29

`{PAGE}` and `{NUMPAGES}` in headers and footers were plain text and a machine translated the words inside. They are placeholders now.

### Dockerfile · the runtime image
- refers-to: Dockerfile
- kind: decision
- logged: v0.78.0 · 2026-12-29

`distroless/static` has no C library, so none of the downloaded programs could start in the container, the speech programs of 0.74.0 included. `distroless/cc` has glibc and libstdc++; libz is copied in. The image was not built here.

## v0.78.0 · the computer's sound {#sound}

### internal/soundin/, internal/meeting/sound.go · hearing a call without a browser's help
- refers-to: internal/soundin/soundin.go :: `Listen`; soundin_linux.go :: `source`, `open`; soundin_darwin.go :: `open`; internal/meeting/sound.go; internal/speech :: `Status.Sound`
- kind: decision
- logged: v0.78.0 · 2026-12-29

WebKit gives a page no way to the sound of other programs, and WebKitGTK none to the microphone either. The server runs on the same computer as the window, so it records and streams 16 kHz samples to the window, which sends them on like any other recording; the meeting code did not change. On Linux it reads the monitor of the default output over the PulseAudio protocol, which PipeWire speaks too, and looks every two seconds whether the default changed. On macOS it starts the desktop program again with `--system-sound`, see src-tauri/HASHOUT_LOG.md #system-sound.

The route answers only in the desktop app and only for a session. An API token, and so an agent, can never listen. The recording ends when the request ends, so a closed window cannot leave it running.

## v0.78.0 · parts and projects {#parts-and-projects}

### internal/translation/shares.go · one language, several translators
- refers-to: internal/translation/shares.go :: `Split`, `portions`, `UpdateShare`, `stretch`, `handedIn`, `reopenShares`, `leads`, `shut`, `countWords`; internal/store/migrations/0044_translation_shares.sql
- kind: decision
- logged: v0.78.0 · 2026-12-29

A part is a mark on the segment (`share`) and a row with its person, due date and state. The table and the routes' data say share and part for the same thing: the code has `Part` for a helper's part already. Parts are runs of whole paragraphs sized by words, because a paragraph torn between two people reads as two. Everybody gets at least one paragraph, however small the weight.

Only the part's person and those who lead (the job's maker, the language's translator and reviewer, a workspace admin) may write. The page itself stays open to everyone with edit access, as before: what is typed there follows the page's rights. A repeat never fills a segment in someone else's part, for the same reason; the memory offers it there once it is approved.

`words` is stored on the segment, since a board over many jobs cannot count text on every request. Rows from before are counted in the background, 2000 at a time.

### internal/translation/projects.go · projects
- refers-to: internal/translation/projects.go :: `Projects`, `SaveProject`, `staff`, `Project.count`; internal/store/migrations/0045_translation_projects.sql; internal/mcp/tools_translation.go :: `translationProjects`
- kind: feature
- logged: v0.78.0 · 2026-12-29

A project holds people per language and lends them to every job made in it; changing the project's people later does not touch jobs that exist. Its counts come from the jobs the reader may see, so two people can see different numbers. Agents read projects with `translation_projects` and get `part` on segments; splitting and handing in stay with people.

## v0.78.1 · the translator without Intel's libraries {#worker-0-78-1}

### internal/helper/ · the published worker on Intel and AMD processors
- refers-to: internal/helper/lock.json; internal/helper/helper.go :: `bundle.program`, `needs`, `Command`, `try`, `tidy`, `clean`, `skip`; fetch.go :: `python`
- kind: licence-note
- kind: decision
- logged: v0.78.1 · 2026-12-29

CTranslate2's x86_64 wheels carry Intel's Math Kernel Library, and on Windows and Intel Macs Intel's OpenMP library, under Intel's own licences. 0.78.0 fetched those wheels, and its licence table did not say so. The owner's worker in formai-binaries is built from source without either, so `lock.json` now names its release for the three x86_64 platforms. An asset with `program` is a program of its own: it needs no Python, and its command has no arguments before the worker's.

ARM keeps Python and the wheels. They were searched and hold neither library, there is no published worker for Linux on ARM, and on Apple silicon the worker needs macOS 14 while the wheels run from macOS 11.

`New` deletes translation folders of other versions, so nobody keeps the old packages after an update; the server holds the data folder's lock by then. `tidy` deletes the Python when no installed part uses it.

The worker needs a newer system than form.md does (glibc 2.35; macOS 14 on Intel, for NumPy). Reading that from each system would be three guesses, so `try` starts the program once with `--check` after unpacking and removes it when it does not run.

Proved on Linux x64: the old packages deleted at start, install, a PDF translated by machine, no Intel library mapped in the running program, removal in both orders, and a library folder it cannot run with. Not run: Windows, Intel Mac.
