# HASHOUT_LOG · frontend · form.md

Living log of all comment content, explainers, rationale, TODOs and removed code for the web client in `web/`. Source files stay comment-free per dev-rules `hashout-log`; everything they would have said lives here, indexed. Read this first, then edit code surgically. Paths are relative to `web/`.

Current build version: v0.78.1
Last updated: 2026-12-29 · v0.78.1 no window change (the version only); 2026-12-29 · v0.78.0 projects, parts, installing programs, call sound in the apps (#projects), 46-translation-projects.json in 25 languages; 2026-12-29 · v0.77.0 Save the translated file (#translation-files), 45-translation-files.json in 25 languages; 2026-12-29 · v0.76.0 accepted problems, earlier versions, the problem list (#quality), 44-translation-quality.json in 25 languages; 2026-12-29 · v0.75.0 recordings, transcript files and the services dialog (#meeting-services), 43-meeting-services.json in 25 languages; 2026-12-29 · v0.74.0 recording and the transcript of meetings (#meetings), 42-meetings.json in 25 languages; 2026-12-28 · v0.73.0 filled segments, Look up, Word count, the citation language of translated pages (#translation-reuse), 41-translation-reuse.json in 25 languages; 2026-12-26 · v0.72.0 the translations view and editor (#translation), citations and a bibliography (#formcite), the small shared parts as one file, 38-translation.json and 38-citations.json in 25 languages; 2026-12-23 · v0.71.1 es-toolkit 1.53.2 for GHSA-mc5p-3gj7-h877, no version change (#es-toolkit-1-53-2); 2026-12-23 · v0.71.1 no browser menu on right-click, and a meeting recording that a refresh, Back or a closed window no longer ends unasked (#right-click-0-71-1), 37.json in 25 languages; 2026-12-21 · v0.71.0 the family's window: Settings as two joined panels, the menubar by keyboard, the sidebar's seam, the dock's tour once, 26 themes (#family-window-0-71); 2026-12-18 · v0.70.0 the 0.69.0 follow-ups: undo and redo for database edits, group labels in your language, collapsed groups and lanes saved, a property name saved on click elsewhere, the sidebar's Tags from the server, custom colours in charts and the graph, the Trash view and shared space dialog lazy (#editing-followups-0-70), 35.json in 25 languages; 2026-12-17 · v0.69.0 what looks editable is editable: tag colours that stay, rename, custom colours and the empty group (#tags-0-69), database views (#views-editing-0-69), pages, blocks, tabs and templates (#pages-editing-0-69), the merged release's option colours and one view-save wait (#editing-0-69-0), 34.json, 34-views.json and 34-pages.json in 25 languages; 2026-12-17 · after v0.68.0 Vite 8.3.8 for GHSA-p4f5-76q4-ffq7, no version change (#vite-8-3-8); 2026-12-15 · v0.68.0 the titlebar and Android menu row from the command list, the dock's new programs, Providers and Termux tabs (#android-suite-0-68); 2026-12-14 · v0.67.1 gradient covers on the page and on cards, file pickers kept in the page for WebKitGTK, copying without the clipboard API, no node selected on open, note card pictures (#covers-0-67-1); 2026-12-14 · v0.67.0 the Cloud sync tab in Admin settings and a cloud icon (#cloud-sync-0-67), 32.json in 25 languages; 2026-12-11 · v0.66.0 no window change (the version only; the dock's tabs on Windows come from the server, see internal/HASHOUT_LOG.md #conpty-0-66); 2026-12-11 · v0.65.0 the shared terminal panel at module 2.3.0 with Grok and Install buttons, the interface size, 26 themes with FORM-DARK and the coral accent for new users, readable text on the accent, the applications menu notice and setting, the form.md mark on Home's side panel (#suite-0-65), 31.json in 25 languages, demo, demos/views and demos/publish rebuilt; 2026-12-10 · v0.64.0 a compacted page reopens (#doc-reset), large diagrams draw and Mermaid opens as a canvas with Flows and Nodes tables for a sankey (#diagram-canvas), demo, demos/views and demos/publish rebuilt; 2026-11-30 · v0.63.0 long menus, the crumb menu and the slash and @ lists capped at three quarters of the window with a more-below hint, toolbar menus under their toolbar (#menu-cap-hint), demo, demos/views and demos/publish rebuilt; 2026-11-29 · v0.62.0 several files and zips in Files and media, and a ? on error toasts that opens What went wrong (#files-batch); 2026-11-22 · v0.61.1 Profile says when there is no password and the desktop sign-in page says where to set it (#first-password); 2026-11-20 · v0.61.0 no web change (the version only; the window check reads the key from the server's output, see internal/HASHOUT_LOG.md #p32-leftovers); 2026-11-20 · v0.60.0 no web change (the version only; demos/views and demos/publish rebuilt, see their own logs); 2026-11-20 · v0.59.0 every FormVis token name resolves, no value changed (#family-names); 2026-11-20 · v0.58.0 the shared terminal panel at module 2.2.1, its guide naming Codex, Cursor and Antigravity, and Antigravity in Connected apps (see internal/HASHOUT_LOG.md #p30-sprint-finish); 2026-11-19 · v0.57.0 no window change (the version only; see internal/HASHOUT_LOG.md #p29-windows-start); 2026-11-19 · v0.56.0 the shared terminal panel at module 2.2.0 with Antigravity as the fourth agent tab (#family-dock-2-2); 2026-11-19 · v0.55.0 the terminal panel is the Form family's shared one, at the bottom or the right, in a row or column of its own (#family-dock); 2026-11-19 · v0.54.0 AMOLED Black as a dark theme profile (#amoled) and the dev server's `/sync` proxy (#dev-sync-origin); the terminal panel itself is unchanged; 2026-11-13 · v0.53.0 the Date range control in the database toolbar and the view tab strip kept inside the database with a more-views button (#p24-date-range, #p24-tab-overflow), 30.json in 25 languages; 2026-11-09 · v0.52.2 no window change (the container image's build, see internal/HASHOUT_LOG.md); 2026-11-09 · v0.52.1 a cached page is ready only once its write flag is known, so the mode button and the editor open as Editing (#doc-ready-write); 2026-11-09 · v0.52.0 header alignment in the page style menu and the workspace default, the header spanning a database page's views; the Edited label painted by the top bar in the start bundle, so the mode button no longer moves when the lazy shell-extras chunk arrives late; 2026-11-09 · v0.51.0 the three demos open inside the window from Home, the Help menu and Find a command, in a sandboxed frame (#src-ui-demos-ts), 29.json in 25 languages, the workspace cookie write tolerated where cookies are blocked; 2026-11-03 · v0.47.8 the About tab names NodeAgentc, Inc. and links the licence; 2026-10-22 · v0.46.1: version only (releases through formcompiler); v0.46.0: Home's Templates side panel, dropdowns without scrolling, hidden scrollbars; v0.45.3: the approved icon's white .MD tag kept, approved1024.png; v0.45.2: the icon's edge without the light rim, make_icons.py; v0.45.1: the owner's app icon in favicon.svg; v0.45.0: Phase 19: Home's Data & charts and Example projects, the building state, project counts, chart number formats, KPI and gauge fitting, radial centre values, graph colours, palette order, Mermaid colours, 28.json in 25 languages; v0.44.0: Phase 18 interface: page-first shell and Home at /home, template gallery, search filters, Find a command, find and replace, rebindable keys, Preferences with theme profiles, 27.json in 25 languages; v0.41.0: per-card meters, the library Graph tab, Include the web, dark Mermaid, synced-block chrome, long-press tree drag; v0.26.0: offline row creates; v0.25.0: offline row deletes, saved styles; v0.24.0: list loading on scroll, marks in copied Markdown; v0.23.0: picking single marks, timeline windowing; v0.22.0: offline row outbox, Writing settings; v0.21.0: phone block toolbar, block presence, font rename and remove; v0.20.0: alignment on public pages, align.css; v0.19.0: offline by default, phone width, command metadata; v0.18.0: the board block; v0.17.0: custom fonts, typewriter scrolling; v0.16.0: image annotations, block alignment; v0.15.0: page styles, focus mode, word counts; v0.14.1: the vector canvas engine removed; Phase 14: the terminal and Claude Code dock, the command catalogue, 26 languages
Last updated: 2026-12-25 · v0.71.2 cells, titles and text written offline are kept, Make private waits for the server's answer, the inbox view loads just after the start (#kept-work-0-71-2), 38.json to 40-private-pages.json in 25 languages; 2026-12-23 · v0.71.1 es-toolkit 1.53.2 for GHSA-mc5p-3gj7-h877, no version change (#es-toolkit-1-53-2); 2026-12-23 · v0.71.1 no browser menu on right-click, and a meeting recording that a refresh, Back or a closed window no longer ends unasked (#right-click-0-71-1), 37.json in 25 languages; 2026-12-21 · v0.71.0 the family's window: Settings as two joined panels, the menubar by keyboard, the sidebar's seam, the dock's tour once, 26 themes (#family-window-0-71); 2026-12-18 · v0.70.0 the 0.69.0 follow-ups: undo and redo for database edits, group labels in your language, collapsed groups and lanes saved, a property name saved on click elsewhere, the sidebar's Tags from the server, custom colours in charts and the graph, the Trash view and shared space dialog lazy (#editing-followups-0-70), 35.json in 25 languages; 2026-12-17 · v0.69.0 what looks editable is editable: tag colours that stay, rename, custom colours and the empty group (#tags-0-69), database views (#views-editing-0-69), pages, blocks, tabs and templates (#pages-editing-0-69), the merged release's option colours and one view-save wait (#editing-0-69-0), 34.json, 34-views.json and 34-pages.json in 25 languages; 2026-12-17 · after v0.68.0 Vite 8.3.8 for GHSA-p4f5-76q4-ffq7, no version change (#vite-8-3-8); 2026-12-15 · v0.68.0 the titlebar and Android menu row from the command list, the dock's new programs, Providers and Termux tabs (#android-suite-0-68); 2026-12-14 · v0.67.1 gradient covers on the page and on cards, file pickers kept in the page for WebKitGTK, copying without the clipboard API, no node selected on open, note card pictures (#covers-0-67-1); 2026-12-14 · v0.67.0 the Cloud sync tab in Admin settings and a cloud icon (#cloud-sync-0-67), 32.json in 25 languages; 2026-12-11 · v0.66.0 no window change (the version only; the dock's tabs on Windows come from the server, see internal/HASHOUT_LOG.md #conpty-0-66); 2026-12-11 · v0.65.0 the shared terminal panel at module 2.3.0 with Grok and Install buttons, the interface size, 26 themes with FORM-DARK and the coral accent for new users, readable text on the accent, the applications menu notice and setting, the form.md mark on Home's side panel (#suite-0-65), 31.json in 25 languages, demo, demos/views and demos/publish rebuilt; 2026-12-10 · v0.64.0 a compacted page reopens (#doc-reset), large diagrams draw and Mermaid opens as a canvas with Flows and Nodes tables for a sankey (#diagram-canvas), demo, demos/views and demos/publish rebuilt; 2026-11-30 · v0.63.0 long menus, the crumb menu and the slash and @ lists capped at three quarters of the window with a more-below hint, toolbar menus under their toolbar (#menu-cap-hint), demo, demos/views and demos/publish rebuilt; 2026-11-29 · v0.62.0 several files and zips in Files and media, and a ? on error toasts that opens What went wrong (#files-batch); 2026-11-22 · v0.61.1 Profile says when there is no password and the desktop sign-in page says where to set it (#first-password); 2026-11-20 · v0.61.0 no web change (the version only; the window check reads the key from the server's output, see internal/HASHOUT_LOG.md #p32-leftovers); 2026-11-20 · v0.60.0 no web change (the version only; demos/views and demos/publish rebuilt, see their own logs); 2026-11-20 · v0.59.0 every FormVis token name resolves, no value changed (#family-names); 2026-11-20 · v0.58.0 the shared terminal panel at module 2.2.1, its guide naming Codex, Cursor and Antigravity, and Antigravity in Connected apps (see internal/HASHOUT_LOG.md #p30-sprint-finish); 2026-11-19 · v0.57.0 no window change (the version only; see internal/HASHOUT_LOG.md #p29-windows-start); 2026-11-19 · v0.56.0 the shared terminal panel at module 2.2.0 with Antigravity as the fourth agent tab (#family-dock-2-2); 2026-11-19 · v0.55.0 the terminal panel is the Form family's shared one, at the bottom or the right, in a row or column of its own (#family-dock); 2026-11-19 · v0.54.0 AMOLED Black as a dark theme profile (#amoled) and the dev server's `/sync` proxy (#dev-sync-origin); the terminal panel itself is unchanged; 2026-11-13 · v0.53.0 the Date range control in the database toolbar and the view tab strip kept inside the database with a more-views button (#p24-date-range, #p24-tab-overflow), 30.json in 25 languages; 2026-11-09 · v0.52.2 no window change (the container image's build, see internal/HASHOUT_LOG.md); 2026-11-09 · v0.52.1 a cached page is ready only once its write flag is known, so the mode button and the editor open as Editing (#doc-ready-write); 2026-11-09 · v0.52.0 header alignment in the page style menu and the workspace default, the header spanning a database page's views; the Edited label painted by the top bar in the start bundle, so the mode button no longer moves when the lazy shell-extras chunk arrives late; 2026-11-09 · v0.51.0 the three demos open inside the window from Home, the Help menu and Find a command, in a sandboxed frame (#src-ui-demos-ts), 29.json in 25 languages, the workspace cookie write tolerated where cookies are blocked; 2026-11-03 · v0.47.8 the About tab names NodeAgentc, Inc. and links the licence; 2026-10-22 · v0.46.1: version only (releases through formcompiler); v0.46.0: Home's Templates side panel, dropdowns without scrolling, hidden scrollbars; v0.45.3: the approved icon's white .MD tag kept, approved1024.png; v0.45.2: the icon's edge without the light rim, make_icons.py; v0.45.1: the owner's app icon in favicon.svg; v0.45.0: Phase 19: Home's Data & charts and Example projects, the building state, project counts, chart number formats, KPI and gauge fitting, radial centre values, graph colours, palette order, Mermaid colours, 28.json in 25 languages; v0.44.0: Phase 18 interface: page-first shell and Home at /home, template gallery, search filters, Find a command, find and replace, rebindable keys, Preferences with theme profiles, 27.json in 25 languages; v0.41.0: per-card meters, the library Graph tab, Include the web, dark Mermaid, synced-block chrome, long-press tree drag; v0.26.0: offline row creates; v0.25.0: offline row deletes, saved styles; v0.24.0: list loading on scroll, marks in copied Markdown; v0.23.0: picking single marks, timeline windowing; v0.22.0: offline row outbox, Writing settings; v0.21.0: phone block toolbar, block presence, font rename and remove; v0.20.0: alignment on public pages, align.css; v0.19.0: offline by default, phone width, command metadata; v0.18.0: the board block; v0.17.0: custom fonts, typewriter scrolling; v0.16.0: image annotations, block alignment; v0.15.0: page styles, focus mode, word counts; v0.14.1: the vector canvas engine removed; Phase 14: the terminal and Claude Code dock, the command catalogue, 26 languages

---

## Org-navi-map

```
web/
├── HASHOUT_LOG.md                   this file
├── index.html                       shell skeleton, pre-paint theme boot, icon placeholders, preload slot
├── sandbox.html                     second entry: the Mermaid renderer, served sandboxed
├── package.json                     scripts: dev, build, preview, typecheck; mermaid's katex overridden
├── tsconfig.json                    browser code (src/)
├── tsconfig.node.json               vite.config.ts only
├── vite.config.ts                   port 5750, host false, proxy to :8750, icon inlining, dist placeholder
├── oc_install, oc_install.bat       npm ci (or npm install without a lockfile)
├── boot_frontend, boot_frontend.bat npm run dev
├── public/
│   ├── favicon.svg                  brand mark on dark tile
│   └── sw.js                        service worker: push, asset cache, offline shell for app navigations
├── tests/window/test_window.py      F7 window smoke (pytest and Python Playwright), run in CI, never installed in the app
├── dist/                            build output, embedded into the Go binary (only .gitkeep is tracked)
└── src/
    ├── main.ts                      read boot and auth, set language, create engine, mount, start
    ├── fonts/                       Inter and JetBrains Mono variable woff2 (latin, latin-ext) plus OFL texts
    ├── engine/                      headless: no DOM access
    │   ├── index.ts                 Engine, EngineState (auth, me, workspace, route, tabs, detail, live), createEngine, Platform contract
    │   ├── pages.ts                 PageStore: pages by parent, edits, moves, favorites, tags, store changes
    │   ├── live.ts                  Live: event stream client with watchdog, backoff and cursor
    │   ├── router.ts                routes, paths and the pure tab operations
    │   ├── order.ts                 fractional sort keys for optimistic placement
    │   ├── state.ts                 per-key observable state
    │   ├── commands.ts              command registry: metadata, typed params, invoke, catalogue for agents
    │   ├── keymap.ts                scoped shortcut registry, chord parse, match, format
    │   ├── api.ts                   request() and getJSON with typed ApiError (code, message, data)
    │   ├── client.ts                typed API client: auth, me, workspaces, admin
    │   ├── types.ts                 wire types mirroring the Go JSON
    │   ├── i18n.ts                  t(), plural(), lazy catalogs, language resolution
    │   ├── format.ts                Intl date, time and relative formatting from account preferences
    │   ├── health.ts                server health polling
    │   ├── prefs.ts                 persisted preference keys and readers
    │   └── doc/
    │       ├── schema.ts            ProseMirror schema, block ids, embed and href rules (DOM matches the server)
    │       ├── sync.ts              DocSync: one socket for every open page, frames, watchdog, backoff
    │       └── docs.ts              DocSession (Y.Doc, IndexedDB, awareness, generation) and DocStore cache
    ├── extensions/
    │   ├── registry.ts              register, activateAll, disposeAll
    │   ├── harness/                 dock and Claude Code commands and keys, catalogue mirroring to the server
    │   ├── writing/                 focus mode, word and reading-time counts, the slash-at-start option
    │   ├── shell/
    │   │   └── index.ts             shell commands and their shortcuts
    │   ├── account/
    │   │   └── index.ts             account, workspace and admin commands, Ctrl or Cmd plus comma
    │   ├── pages/
    │   │   └── index.ts             page, library, notes and tab commands and their shortcuts, search.open
    │   ├── database/                databases: views, row pages, forms, CSV (loaded with the first database)
    │   └── blocks/
    │       ├── index.ts             editor commands and shortcuts (editor scope), hover prefetch, mountEditor
    │       ├── editor.ts            EditorHost: binds sessions to one view, loading, paste, drop, clicks
    │       ├── plugins.ts           block ids, placeholders, code highlight, upload widgets, keys, structure
    │       ├── rules.ts             Markdown input rules
    │       ├── triggers.ts          slash, @ and [[ menus
    │       ├── catalog.ts           the block catalogue for the slash menu and turn into
    │       ├── commands.ts          turn into, insert, move, duplicate, delete, marks, checks
    │       ├── nodeviews.ts         code, task, toggle, callout, mention, toc, file, media, link card, embed, table
    │       ├── handle.ts            block handle: add, drag, block menu, caption
    │       ├── formatbar.ts         selection toolbar
    │       ├── media.ts             uploads with progress and image sizes
    │       ├── markdown.ts          Markdown writer and paste parser (markdown-it loaded on demand)
    │       ├── popover.ts           caret-anchored list and prompt popovers
    │       ├── context.ts           EditorCtx, caret and block rectangles
    │       ├── languages.ts         code languages and aliases
    │       ├── hl.ts                highlight.js core with 29 languages (its own chunk)
    │       ├── lightbox.ts          full-size image viewer
    │       ├── math.ts, mathml.ts   equation node view and panel, MathML sanitiser
    │       ├── math-render.ts       KaTeX to MathML with mhchem (its own chunk)
    │       ├── cite.ts              citation and bibliography node view, opens the panel
    │       ├── cite-view.ts         tooltip and empty state of a citation (its own chunk)
    │       ├── cite-commands.ts     the three citation commands (their own chunk)
    │       ├── cite-panel.ts        FormCite connection, search, styles, formatting a page (its own chunk)
    │       ├── columns.ts           column view with resize, side drop, column commands, normalising
    │       ├── links.ts             link previews, media imports, paste choice, embed choice
    │       ├── diagram.ts           bridge to the sandboxed Mermaid renderer
    │       ├── ai.ts                Ask AI panel, target decoration, Ctrl+J, AI block view, safe Markdown preview
    │       ├── meeting.ts           meeting notes block: recorder, segments, transcription, summary
    │       └── synced.ts            synced block view with a nested editor, unsync
    ├── sandbox/
    │   └── main.ts                  renderer page: mermaid in strict mode, answers over postMessage
    ├── ui/                          DOM layer: renders engine state, dispatches commands
    │   ├── app.ts                   mountUI, platform and storage adapters, command click delegation
    │   ├── auth.ts                  set-up, sign-in, sign-up and invitation screens, workspace cookie
    │   ├── session.ts               workspace switcher and account menu, live names and tiles
    │   ├── routes.ts                data-route, document title, scroll memory, home view
    │   ├── tree.ts                  sidebar: favorites, tags, page tree, notes list, filter, trash link, drag
    │   ├── topbar.ts                breadcrumb, page actions, tab strip, update notice
    │   ├── page-view.ts             page header: cover, icon, title, description, tags, pages inside
    │   ├── tag-menu.ts              lazy: the tag menu, custom tag colour, rename and merge, tags.* commands
    │   ├── colour/                  lazy: the shared colour picker from FormVis (maths, views, store, picker, swatch)
    │   ├── page-actions.ts          the shared page menu and its actions
    │   ├── page-style.ts            page style menu, commands and the html attributes they set
    │   ├── share-dialog.ts          people, groups, guests, links and the publish entry
    │   ├── teamspace-dialog.ts      teamspace create and settings
    │   ├── publish-dialog.ts        publish to the web: address, SEO, picture, theme, font, password, domain
    │   ├── history-dialog.ts        page history: versions, preview, block diff, save, restore
    │   ├── offline-copy.ts          lazy: the message about text written offline that could not merge
    │   ├── analytics-dialog.ts      page analytics: KPIs, chart, creator, editors, viewers
    │   ├── bar-chart.ts             inline SVG bar chart updated in place
    │   ├── comment-view.ts          thread, composer and suggestion views
    │   ├── comments-pane.ts         the comments pane with filters
    │   ├── agent-pane.ts            the agent pane: chat, tool steps, undo, history, settings (its own chunk)
    │   ├── agent-dock.ts            bottom panel: xterm terminals, Claude Code tabs, Claude Code chat (its own chunk)
    │   ├── workspace-agents.ts      workspace settings: custom agents, editor, runs
    │   ├── account-agents.ts        account settings: connect snippets, skill download, connected apps, runs
    │   ├── admin-ai.ts              instance settings: AI providers, allow-list, defaults, limit, usage
    │   ├── admin-sync.ts            instance settings: Cloud sync (folder, passphrase, devices, conflicts), owner only
    │   ├── discussion.ts            page-level discussion under the title
    │   ├── mode-switch.ts           Editing, Suggesting and Viewing switch
    │   ├── inbox-view.ts            inbox route
    │   ├── push.ts                  web push subscription
    │   ├── workspace-sites.ts       workspace settings: published pages and the publishing switch
    │   ├── workspace-analytics.ts   workspace settings: activity, most viewed pages, view history switch
    │   ├── workspace-webhooks.ts    workspace settings: webhooks and the shared destination list
    │   ├── workspace-audit.ts       workspace settings: audit log and SIEM streams
    │   ├── workspace-identity.ts    workspace settings: SCIM tokens
    │   ├── pickers.ts               icon picker, cover picker, picture upload
    │   ├── library-view.ts          library route
    │   ├── trash-view.ts            trash route
    │   ├── search.ts                search palette: recents, actions, filters, results (its own chunk)
    │   ├── glyphs.ts                the hand-drawn page icon set, tints, icon references
    │   ├── pageicon.ts              paint a glyph, a picture or the default in place
    │   ├── account.ts               account settings: profile, security, tokens, language and time
    │   ├── workspace-settings.ts    workspace settings and the new-workspace dialog
    │   ├── admin.ts                 instance settings: general, sign-in, email, users, workspaces, about
    │   ├── settings-entry.ts        the settings chunk: mounts the account, workspace and instance dialogs
    │   ├── dialog.ts                simple, confirm and typed-confirm dialogs
    │   ├── settings-dialog.ts       the tabbed settings window and its overlay binding
    │   ├── wired.ts                 its floating rail, the wire to the window, folding, moving
    │   ├── menubar-keys.ts          the own menubar by keyboard and hover
    │   ├── browser-menu.ts          hides the browser's right-click menu except where text is typed (family module)
    │   ├── reload-guard.ts          holds the reload and Back keys and leaving the page while something is unsaved (family module)
    │   ├── close-guard.ts           lazy, desktop app: answers the shell's hold on the window's close
    │   ├── menu.ts                  anchored menus and menu buttons
    │   ├── form.ts                  form controls, status line, busy state
    │   ├── list.ts                  keyed list reconcile
    │   ├── errors.ts                API error codes to sentences
    │   ├── avatar.ts                avatars, workspace tiles, palette, tile colour hash
    │   ├── dom.ts                   ref, setText, setAttr, h, delayedIndicator, paintTint (preset or #rrggbb)
    │   ├── icons.ts                 inline currentColor SVG icons (shared with vite.config.ts)
    │   ├── layers.ts                dismissable layer stack, inert, focus return
    │   ├── floating.ts              anchored placement with flip and clamp
    │   ├── tooltip.ts               single reusable tooltip with live chord hints
    │   ├── toast.ts                 toasts with tones, actions, dedupe by id
    │   ├── keyboard.ts              window key listener, active scopes, Escape binding
    │   ├── shortcuts-sheet.ts       modal listing the live shortcut registry
    │   ├── sidebar.ts               collapse, mobile drawer, topbar scrolled state
    │   ├── status.ts                server status card and connection toasts
    │   ├── theme.ts                 theme attributes and the segmented control
    │   └── theme/
    │       ├── tokens.css           every colour, size, space, radius and motion token, tint palette
    │       └── z-layers.css         the one stacking scale
    └── styles/
        ├── main.css                 import order
        ├── fonts.css                @font-face for the shipped fonts and their metric-matched fallbacks
        ├── base.css                 reset, body ground, kbd, focus ring, hidden, reduced motion
        ├── controls.css             icon button, text button, segmented control
        ├── forms.css                tints, avatars, tiles, buttons, fields, switches, rows, badges, callouts
        ├── shell.css                app grid, sidebar, workspace switch, user chip, sheet, topbar, drawer
        ├── doc.css                  document column and status card
        ├── overlays.css             tooltip, scrim, dialog, shortcut rows, toasts
        ├── panels.css               menus, dialog sizes, tabbed dialog layout
        ├── settings.css             settings dialog parts: swatches, option cards, users pane
        ├── covers.css               cover gradients, shared with the site stylesheet
        ├── comments.css             comments, threads, suggestions, inbox
        ├── pages.css                sidebar sections and rows, tabs, views, page header, pickers, library, trash
        ├── editor.css               document typography, blocks, handle, format bar, menus, cursors, uploads, lightbox
        ├── colour-picker.css        the colour picker card and swatch (loaded with the picker's chunk)
        └── auth.css                 sign-in card and the data-auth visibility rules
```

---

## Table of contents

- [index.html](#index-html)
- [vite.config.ts](#vite-config-ts)
- [src/engine/state.ts](#src-engine-state-ts)
- [src/engine/keymap.ts](#src-engine-keymap-ts)
- [src/engine/health.ts](#src-engine-health-ts)
- [src/engine/prefs.ts](#src-engine-prefs-ts)
- [src/extensions/shell/index.ts](#src-extensions-shell-index-ts)
- [src/ui/app.ts](#src-ui-app-ts)
- [src/ui/dom.ts](#src-ui-dom-ts)
- [src/ui/icons.ts](#src-ui-icons-ts)
- [src/ui/layers.ts](#src-ui-layers-ts)
- [src/ui/floating.ts](#src-ui-floating-ts)
- [src/ui/tooltip.ts](#src-ui-tooltip-ts)
- [src/ui/toast.ts](#src-ui-toast-ts)
- [src/ui/shortcuts-sheet.ts](#src-ui-shortcuts-sheet-ts)
- [src/ui/sidebar.ts](#src-ui-sidebar-ts)
- [src/ui/status.ts](#src-ui-status-ts)
- [src/ui/theme/z-layers.css](#src-ui-theme-z-layers-css)
- [src/styles/shell.css](#src-styles-shell-css)
- [src/styles/overlays.css](#src-styles-overlays-css)
- [Phase 2: document contract and start-up](#p2-start)
- [Phase 2: engine](#p2-engine)
- [Phase 2: sign-in and session](#p2-auth)
- [Phase 2: dialogs, menus and forms](#p2-kit)
- [Phase 2: settings dialogs](#p2-settings)
- [Phase 2: styles](#p2-styles)
- [v0.2.1: fonts, appearance and in-place panes](#v021)
- [Phase 3: engine](#p3-engine)
- [Phase 3: shell](#p3-shell)
- [Phase 4: documents and editor](#p4)
- [Phase 6: search and editor completion](#p6)
- [Phase 7: collaboration, sharing and identity](#p7)
- [Phase 8: agents and AI](#p8)
- [Phase 9: automations, charts, buttons, templates, views](#p9)
- [Phase 10: import, export and API](#p10)

---

## index.html {#index-html}

### index.html · pre-paint theme boot
- refers-to: index.html :: inline `<script>` in head
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

Runs before the stylesheet link so the first painted frame already has `data-theme`, `data-theme-pref` and `data-sidebar`. Dark is the default when nothing is stored. It must stay a bare `<script>` tag with no attributes and must stay the only inline script: the Go server pins it in the CSP by SHA-256 (backend log, `internal/static/static.go · buildCSP`). The storage keys `formmd.theme` and `formmd.sidebar` must match `src/engine/prefs.ts · PREF_KEYS`. Verified under 4x CPU and 500 kbps: every recorded frame from the first one carries the final theme, in dark and light.

### index.html · static shell skeleton
- refers-to: index.html :: `#app`, `#overlay-root`, `#toast-root`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

The whole shell is in the HTML so it paints before any JavaScript runs; `src/ui/*` binds to these nodes by `data-ref` and id and only patches text and attributes afterwards. Dynamic values (version, status fields) have reserved space in CSS. Overlay and toast roots are direct children of `body` per the stacking rules.

### index.html · first paint waits for the whole shell (FB-150, FB-151, FB-155, FB-156, FB-157)
- refers-to: index.html :: `<link rel="expect" href="#overlay-root" blocking="render">`
- kind: warning-context
- logged: v0.47.5 · 2026-10-26

Wrong: the shell is server-rendered HTML that the browser parses in pieces, and under CPU and network load a paint can land between two pieces. Anything laid out from its later siblings then moves when the rest arrives: the sidebar head actions and version (58 to 88 px wide, FB-150), the sidebar foot (101 to 163 px tall, FB-151), the owner-only Claude Code button and the topbar icons beside it (1404 to 1372 px, FB-155), the page actions (125 or 93 to 189 px wide, FB-156) and Home's drop icon (37 px down, FB-157). Each showed in about 1 load in 5 under 4x CPU and a slow network, found by the window smoke (F7). Changed: the `expect` link blocks rendering until `#overlay-root`, the last element of the shell, is parsed, so the first paint always has the whole shell. Browsers that do not know the link ignore it and behave as before. Reproduce each by sending the page cut before `sb-new`, `sb-settings`, `topbar__claude`, `act-favorite` or `home-drop__text`, waiting 1.2 s, then sending the rest: each moved (4.3e-5, 1.3e-3, 2.7e-5, 4.9e-4, 9.2e-5) before and none after. The marker must stay after everything the shell paints; an element added after `#overlay-root` is not covered.

### tests/window/test_window.py · the window smoke (F7)
- refers-to: tests/window/test_window.py :: `test_window_loads_throttled_without_shift_errors_or_refusals`
- kind: rationale
- logged: v0.47.5 · 2026-10-26

Starts the Go server built from this repo (`FORMMD_TEST_BIN`, default `bin/form-md`; `go build ./cmd/form-md` after `npm run build`, because `embed.go` embeds `web/dist`) on a free loopback port with a temporary data folder and HOME, `FORMMD_FAMILY=off` and a dead update URL. The server runs in desktop mode, which stops it when stdin closes, so the script keeps stdin open as a pipe like the desktop shell. The window is signed in the way the shell does it: `/desktop/enter?key=...`, then a doc is created over the API. Three documents are loaded in Chromium at 4x CPU and 150 ms, 1.6 Mbps: `/home` (waits for data-auth app and data-route home), `/p/<id>` (waits for an editable ProseMirror, so it cannot pass on a sign-in page) and `/sandbox.html` (the Mermaid renderer, a separate document). Each must have a title, no 4xx or 5xx, no failed request, no console or page error, and layout shift 0 after load, a bounded network idle wait (20 s, timeout ignored, the window keeps an events poll open) and a 3 s settle. A shift message names each node with its rect before and after.

One allowance: Chromium reports a fetch that completed with a 204 (the page-visit POST) as `requestfailed` with `net::ERR_ABORTED` after the response arrived; the page's own fetch resolves with 204 (checked in the page) and the server sent a plain 204. A failed request is therefore ignored only when the same request already answered 204. IGNORED_REQUESTS stays empty. Run locally: `FORMMD_TEST_BIN=... python -m pytest web/tests/window -q`.

### index.html · icon placeholders
- refers-to: index.html :: `<i data-icon="...">`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Replaced at dev-serve and build time by full inline SVG from `src/ui/icons.ts` (see `vite.config.ts · inlineIcons`), so icons are in the first paint and there is one icon source. An unknown name fails the build. The optional `class` attribute must come after `data-icon`.

---

## vite.config.ts {#vite-config-ts}

### vite.config.ts · server and preview
- refers-to: vite.config.ts :: `server`, `preview`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

`host: false` and `strictPort: true` are mandatory (dev-rules vite-server-guard): the dev server listens on 127.0.0.1:5750 only and fails loudly if the port is taken. Preview is 5751. The proxy forwards API, health, notices and future `/events`, `/mcp`, `/files`, `/sync` (WebSocket) to the Go server on 127.0.0.1:8750.

### vite.config.ts · keepDistPlaceholder
- refers-to: vite.config.ts :: `keepDistPlaceholder`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

`emptyOutDir` deletes `dist/.gitkeep`, which is tracked because the Go embed needs `web/dist` to contain a file before the client has ever been built. The plugin writes it back after every build so `git status` stays clean.

---

## src/engine/state.ts {#src-engine-state-ts}

### src/engine/state.ts · State
- refers-to: src/engine/state.ts :: `State.set`, `State.watch`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Per-key watchers instead of one change event: a subscriber hears only the key it renders, which is what lets the UI patch one node per change (DOM law). `set` ignores identical values (`Object.is`), so re-entrant writes from watchers settle immediately. `State` is invariant in its type parameter, so code that needs a slice takes callbacks (see `HealthSink`) rather than a narrower `State`.

---

## src/engine/keymap.ts {#src-engine-keymap-ts}

### src/engine/keymap.ts · matching rules
- refers-to: src/engine/keymap.ts :: `parseChord`, `Keymap.matches`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Chords are written like `mod+shift+l`. `mod` is Cmd on Apple platforms and Ctrl elsewhere; the other of the two is never bound and rejects a match. Letters and digits match the physical key (`KeyL`, `Digit1`) so keyboard layouts do not move shortcuts; named keys match `event.key`; symbols such as `?` and `[` match `event.key` with Shift ignored, because the symbol already implies it. IME composition is ignored.

### src/engine/keymap.ts · resolution order
- refers-to: src/engine/keymap.ts :: `Keymap.handle`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Candidates are filtered by active scope, by typing state (`whileTyping`) and by `when`, then ordered by scope rank (modal over editor over view over global) and most recent registration. The first command that runs consumes the key; a disabled command lets the next candidate try. `list` feeds the shortcut sheet and `chordFor` feeds tooltips, so both always show what is bound right now.

---

## src/engine/health.ts {#src-engine-health-ts}

### src/engine/health.ts · HealthMonitor
- refers-to: src/engine/health.ts :: `HealthMonitor.check`, `probe`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Polls `/healthz` every 30 s while healthy and every 5 s while down; concurrent `check` calls share one request. A 503 with a body is `degraded` (server up, storage failing); no body or a network error is `down`. The previous version is kept while down so the UI does not blank it. `checking` is published separately so the UI can show a delayed indicator.

---

## src/engine/prefs.ts {#src-engine-prefs-ts}

### src/engine/prefs.ts · PREF_KEYS
- refers-to: src/engine/prefs.ts :: `PREF_KEYS`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

These keys are also read by the inline boot script in `index.html`. Renaming one here without the other brings back the first-paint flash.

---

## src/extensions/shell/index.ts {#src-extensions-shell-index-ts}

### src/extensions/shell/index.ts · commands and bindings
- refers-to: src/extensions/shell/index.ts :: `setup`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Shell commands: toggle sidebar (`mod+\`, and `[` when not typing), shortcuts sheet (`?`, `mod+/`), switch light and dark (`mod+shift+l`), the three explicit theme choices, and a connection check. Toggle sidebar collapses the column on wide screens and opens the drawer on narrow ones; the engine asks the injected `Platform.isNarrow` rather than reading the viewport itself.

---

## src/ui/app.ts {#src-ui-app-ts}

### src/ui/app.ts · command click delegation
- refers-to: src/ui/app.ts :: `mountUI`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Any element with `data-command` runs that command on click, unless it sits inside an inert region. Buttons therefore need no individual listeners and their tooltip chord comes from the same id.

### src/ui/app.ts · storageAdapter
- refers-to: src/ui/app.ts :: `storageAdapter`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Every `localStorage` access is wrapped because it throws in some private modes and sandboxed frames; preferences then fall back to defaults instead of breaking startup.

---

## src/ui/dom.ts {#src-ui-dom-ts}

### src/ui/dom.ts · setText and setAttr
- refers-to: src/ui/dom.ts :: `setText`, `setAttr`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

Write only when the value differs, so repeated renders cause no DOM mutation, no style recalculation and no mutation records.

### src/ui/dom.ts · delayedIndicator
- refers-to: src/ui/dom.ts :: `delayedIndicator`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Shows a busy state only if work takes longer than 300 ms and then keeps it at least 250 ms, so fast operations never blink (dev-rules frontend reference).

---

### src/ui/dom.ts · revealApp
- refers-to: src/ui/dom.ts :: `revealApp`; src/main.ts :: `start`
- kind: explainer
- logged: v0.49.2 · 2026-11-07

In the desktop app the main window stays unseen behind the splash until the page says its first content is in place. `start` calls `revealApp` after `engine.start()` (and in the public-form branch); it waits three animation frames, so fonts and the shell settle, then invokes the Tauri command `app_ready` through `__TAURI_INTERNALS__`, once. Outside the desktop app the global does not exist and nothing happens, and no @tauri-apps/api dependency is added. The shell side is in src-tauri/HASHOUT_LOG.md, splash-icon.

## src/ui/icons.ts {#src-ui-icons-ts}

### src/ui/icons.ts · provenance and grid
- refers-to: src/ui/icons.ts :: `PATHS`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Every glyph is hand-drawn for form.md on a 24 grid with a 1.75 stroke, round caps and joins, `currentColor` only; no third-party icon set is used, so there is no attribution obligation. The `logo` mark is three filled blocks forming an F, the lower arm at reduced opacity. The module is imported by `vite.config.ts`, so it must not touch `document` at module load; `iconNode` does so lazily.

---

## src/ui/layers.ts {#src-ui-layers-ts}

### src/ui/layers.ts · stack behaviour
- refers-to: src/ui/layers.ts :: `openLayer`, `close`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

One stack for every dismissable surface. Escape closes the top layer (bindings in `ui/keyboard.ts`); a pointerdown outside the top layer closes it when `dismissOnOutside` is set. Modal layers make `#app` inert, which both traps focus and blocks pointer input behind them. On close, focus returns to `returnFocus` or to whatever was focused at open time. After an outside tap the browser moves focus to `body` on its own; that is expected and is not fought.

### src/ui/layers.ts · drawer is non-modal
- refers-to: src/ui/sidebar.ts :: drawer `openLayer` call
- kind: rationale
- logged: v0.1.0 · 2026-10-07

The mobile drawer lives inside `#app`, so making it modal would make the drawer itself inert. It is a non-modal layer instead, and `sidebar.ts` sets `#sheet` inert while it is open.

---

## src/ui/floating.ts {#src-ui-floating-ts}

### src/ui/floating.ts · computePlacement
- refers-to: src/ui/floating.ts :: `computePlacement`, `anchorTo`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Pure function: place on the requested side, flip to the opposite side only if that overflows less, then clamp along the cross axis inside an 8 px viewport padding. `anchorTo` re-places on scroll (capture, so nested scrollers count) and resize, batched to one animation frame. This is the single positioning primitive; menus, popovers and pickers in later phases use it rather than their own maths.

---

## src/ui/tooltip.ts {#src-ui-tooltip-ts}

### src/ui/tooltip.ts · one node, measured before visible
- refers-to: src/ui/tooltip.ts :: `mountTooltip`, `show`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

A single tooltip element is created once and reused; showing one patches its text and key caps in place. It is unhidden at opacity 0, measured and positioned, and only then faded in on the next frame, so it never flashes at a stale position. Hover shows after 450 ms, or immediately within 300 ms of another tooltip closing; keyboard focus shows it only for `:focus-visible`. Touch pointers never trigger it.

---

## src/ui/toast.ts {#src-ui-toast-ts}

### src/ui/toast.ts · lifecycle
- refers-to: src/ui/toast.ts :: `toast`, `leave`, `arm`, `pause`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Tones: info, success, warning, danger (danger uses `role="alert"`). A toast with the same `id` as a live one updates it in place and resets its timer instead of stacking a duplicate. `durationMs: 0` keeps it until dismissed. Hover and focus pause the timer. Leaving collapses the row height (`grid-template-rows` 1fr to 0fr) so the stack closes smoothly; a 400 ms fallback removes the node if `transitionend` never fires.

---

## src/ui/shortcuts-sheet.ts {#src-ui-shortcuts-sheet-ts}

### src/ui/shortcuts-sheet.ts · fill while hidden
- refers-to: src/ui/shortcuts-sheet.ts :: `fill`, `open`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

The dialog is built once. Its rows are regenerated only while the dialog is hidden, just before it opens, because bindings can change between openings; content is never rebuilt while visible. It lists global and view scopes, i.e. what works on the screen underneath.

---

## src/ui/sidebar.ts {#src-ui-sidebar-ts}

### src/ui/sidebar.ts · NARROW_QUERY
- refers-to: src/ui/sidebar.ts :: `NARROW_QUERY`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

Must match the `max-width: 767px` media queries in `src/styles/shell.css`, `doc.css` and `overlays.css`; widening past the breakpoint closes an open drawer.

---

## src/ui/status.ts {#src-ui-status-ts}

### src/ui/status.ts · connection toasts
- refers-to: src/ui/status.ts :: `mountStatus`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

Only phase transitions raise a toast, all under one id so they replace each other: down shows a persistent danger toast with Retry, degraded a persistent warning, and recovery a short success toast. Visibility and the browser `online` event trigger an immediate check.

---

## src/ui/theme/z-layers.css {#src-ui-theme-z-layers-css}

### src/ui/theme/z-layers.css · the layer table
- refers-to: src/ui/theme/z-layers.css :: `:root`
- kind: explainer
- logged: v0.1.0 · 2026-10-07

| Token | Value | Used by |
| --- | --- | --- |
| `--z-base` | 0 | normal flow |
| `--z-raised` | 100 | reserved |
| `--z-sticky` | 200 | reserved |
| `--z-chrome` | 300 | reserved |
| `--z-dropdown` | 400 | reserved for menus |
| `--z-scrim` | 500 | dialog scrim, drawer scrim |
| `--z-overlay` | 600 | dialog, mobile drawer |
| `--z-popover` | 700 | reserved for popovers inside dialogs |
| `--z-toast` | 800 | `#toast-root` |
| `--z-tooltip` | 900 | tooltip |
| `--z-debug` | 1000 | never shipped enabled |

No component file writes a numeric `z-index`.

---

## src/styles/shell.css {#src-styles-shell-css}

### src/styles/shell.css · topbar columns
- refers-to: src/styles/shell.css :: `.topbar__menu`, `.crumbs`, `.topbar__actions`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

Each topbar child has an explicit `grid-column`. Without it, hiding the menu button on desktop let auto-placement pull the action cluster into the flexible middle column, next to the breadcrumb, instead of the trailing edge. Found by the screenshot review during throttled verification.

### src/styles/shell.css · topbar actions anchored at the trailing edge (FB-149)
- refers-to: src/styles/shell.css :: `.topbar__actions`, `.crumbs`; src/styles/pages.css :: `.topbar__page-actions`; index.html :: `act-presence`, `act-mode`, `act-edited`
- kind: warning-context
- logged: v0.47.5 · 2026-10-26

Wrong: on a page the action cluster was an auto-width grid column, so when "Edited ..." text, the mode button and the visibility and share buttons arrived after first paint (and the skeleton's first state differed from the route's), the cluster grew leftwards and its box moved: three to five layout shifts (about 0.0004 each, 0.0018 in total) at 4x CPU and a slow network, found by the new window smoke (F7). Why it matters: the zero-shift law counts any move of a painted box. Changed: `.topbar__actions` and `.topbar__page-actions` are zero-width flex boxes with `justify-content: flex-end`, so their items overflow towards the leading edge and the right-hand items never move; `.crumbs` takes the room back with `padding-inline-end` (25rem, 15rem under 768px); in `index.html` the late arrivals come first (presence, mode, then the edited text), so one arriving never pushes an item that is already painted. Still moving by design: the edited text changes width when its relative time changes (once a minute), which moves the items left of it; not reserved here. Verified: window smoke 3 of 3 pass, shift 0, from 0.0018 before.

### src/styles/shell.css · collapse animation
- refers-to: src/styles/shell.css :: `.app`, `.sidebar`, `.sidebar__inner`
- kind: rationale
- logged: v0.1.0 · 2026-10-07

The grid column animates while `.sidebar__inner` keeps a fixed width, so text is clipped rather than re-wrapped during the motion. Visibility switches off only after the transition, which also removes the hidden sidebar from the tab order.

---

## src/styles/overlays.css {#src-styles-overlays-css}

### src/styles/overlays.css · #overlay-root is not positioned
- refers-to: src/styles/overlays.css :: `#overlay-root`
- kind: warning-context
- logged: v0.1.0 · 2026-10-07

A fixed or z-indexed overlay root would be a stacking context of its own and trap every overlay at one level, which put tooltips under toasts in the first draft. It stays `position: static`; each child is `position: fixed` and takes its own layer from the scale. `#toast-root` is positioned because it lays out its own stack.

### src/styles/overlays.css · removed draft rule
- refers-to: src/styles/overlays.css :: top of file
- kind: removed-code
- logged: v0.1.0 · 2026-10-07

```css
#overlay-root,
#toast-root {
  position: fixed;
  inset: 0;
  pointer-events: none;
}

#overlay-root {
  z-index: var(--z-overlay);
}
```

Replaced before the first commit for the stacking reason above.

---

## Phase 2: document contract and start-up {#p2-start}

### index.html · server-rendered hooks
- refers-to: index.html :: `data-auth="pending"`, `<!--slot:...-->`, `#boot`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

`index.html` is a template the Go server fills per request (see `internal/server/server.go · renderDocument contract` in the backend log). `data-auth="pending"` must stay exactly that string on the html tag, slot comments must sit directly inside the element whose text they become, and the boot placeholder must stay `<script type="application/json" id="boot">null</script>`. The auth screens live in `#auth` next to `#app`; `auth.css` shows one or the other from `data-auth`, so the right screen is the first frame. Static English text in this file is translated server-side in Phase 10 (German), not by the client, to keep that guarantee.

### src/main.ts · start order
- refers-to: src/main.ts :: `start`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Read `data-auth` and the boot block, load the language catalog (a no-op for English), create the engine, register extensions, mount the always-present UI and the auth screens, and mount the session chrome and settings dialogs only when signed in. Health polling starts only in the app; the sign-in page makes no background requests.

### src/main.ts · devBoot
- refers-to: src/main.ts :: `devBoot`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Stands in for the server-rendered document when Vite serves the raw page on :5750, by asking `/api/auth/policy` and `/api/me` for the same state and setting `data-sso` and `data-signup` itself. Production documents always arrive with `data-auth` and the boot block filled in, so this path never runs there. In development the screen can therefore change after first paint; that is expected and is the only place it happens. (Moved here from a source comment.)

### src/main.ts · guardSession
- refers-to: src/main.ts :: `guardSession`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

Sends the person back to `/login?next=...` when their session ends while the app is open (expired, signed out elsewhere, revoked by a password change), instead of leaving every later request failing in place. It reacts only to the `unauthorized` code while signed in, never to sign-in errors such as `bad_credentials` or `totp_required`. (Moved here from a source comment.)

---

## Phase 2: engine {#p2-engine}

### src/engine/index.ts · pickWorkspace
- refers-to: src/engine/index.ts :: `pickWorkspace`, `createEngine`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

The initial workspace prefers the server's `boot.workspace_id` (which came from the `formmd_ws` cookie), then the stored id, then the first shared workspace, then the first. The fallback order must match `currentWorkspace` on the server so the client never repaints the header with a different workspace.

### src/engine/index.ts · openOverlay
- refers-to: src/engine/index.ts :: `openOverlay`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Sets `overlayTab` to empty and then to the requested tab before setting `overlay`. The empty step makes asking for the same tab twice still fire, so a command such as "Language and time" switches tabs even when the account dialog is already open on another one.

### src/engine/client.ts · typed client
- refers-to: src/engine/client.ts :: `createClient`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

One namespace per server area (auth, me, workspaces, admin), every path in one place, every response typed from `types.ts`. 204 responses resolve to undefined. Errors are `ApiError` with the server's code, message and data.

### src/engine/i18n.ts · catalogs
- refers-to: src/engine/i18n.ts :: `t`, `plural`, `setLang`, `resolveLang`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Source strings are English and double as keys; catalogs live in `src/i18n/<lang>/*.json` (several parts per language) and load lazily, so English costs nothing. Since v0.34.0 the `form-md-i18n-catalogs` plugin in `vite.config.ts` serves `virtual:i18n` (a map of language to one dynamic import) and `virtual:i18n/<lang>` (that language's files merged in name order, the same order the old glob merged them); before, `import.meta.glob` put a loader per file (about 550) into a preloaded chunk, 38 KB raw, and a German start fetched 21 chunks. Types for the virtual module are in `src/i18n.d.ts`. `plural` keys are `"one|other"` with the translation in the same form. Supported languages are English and German (since v0.11.0). The server embeds the same files to translate index.html, so a string shown before the client starts must be a catalog key too.

### src/main.ts · the library view loads on demand
- refers-to: src/main.ts (`loadLibrary`); src/ui/library-view.ts :: `mountLibraryView`
- kind: rationale
- logged: v0.34.0 · 2026-10-17

The library view is mounted from its own chunk: at once when the app starts on `/library`, on the first navigation there, or in idle time three seconds after start. `mountLibraryView` already draws the current route when mounted late. Throttled probe p26 found the library pane never shown empty on a cold `/library` load, a click right after start, or a click after idle; the pane only becomes visible with its content.

### src/ui/page-view.ts, src/extensions/blocks/nodeviews.ts, src/extensions/blocks/board.ts · pickers on demand
- refers-to: src/ui/pickers.ts :: `openIconPicker`, `openCoverPicker`, `pickFile`; src/main.ts (idle prefetch)
- kind: rationale
- logged: v0.35.0 · 2026-10-17

The page icon and cover pickers, the callout icon picker and the board's picture button import `pickers.ts` when clicked, so it left the up-front script (about 1.6 KB gzip). `main.ts` prefetches it in idle time three seconds after start, so the first click rarely waits; the board's file chooser opens after that import, which matters because a file input needs a recent user activation. Other importers (account, workspace settings, CSV import, the file property editor) were already in on-demand chunks and keep their static imports.

### src/engine/format.ts · canonical
- refers-to: src/engine/format.ts :: `canonical`, `locale`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

Turns a language tag into one `Intl` accepts. Browsers can report forms such as `en-US@posix` (the headless test browser does), and every `Intl` constructor throws on them, which broke the sessions, tokens and language tabs in the first browser run. The `@...` suffix is dropped and the tag canonicalised, falling back to the plain language. (Moved here from a source comment.)

---

## Phase 2: sign-in and session {#p2-auth}

### src/ui/auth.ts · next and open redirects
- refers-to: src/ui/auth.ts :: `nextPath`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

`?next=` is honoured only for same-origin paths: it must start with `/` and not with `//` or `/\`, which browsers treat as another host. Anything else goes to `/`.

### src/ui/auth.ts · rememberWorkspace
- refers-to: src/ui/auth.ts :: `rememberWorkspace`, `WORKSPACE_COOKIE`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

The current workspace is a cookie (`formmd_ws`, one year, SameSite=Lax), not only local storage, because the server reads it to render the right workspace name into the first frame. Accepting an invitation sets it to the invited workspace.

### src/ui/session.ts · painting
- refers-to: src/ui/session.ts :: `mountSession`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

The header tile and name and the footer avatar and name are server-rendered; this module only updates them through `setText`/`setAttr`, which skip unchanged values, so the first paint is never touched. Menus are built from the command registry at open time, so their entries follow permissions (`enabled`) and show live shortcut hints. The owner sees how many workspaces they are not in, linking to emergency access.

### src/extensions/account/index.ts · commands
- refers-to: src/extensions/account/index.ts :: `setup`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Account, workspace and admin actions are commands, so menus, shortcuts and the Phase 6 command palette share them. Ctrl or Cmd plus comma opens account settings and works while typing. Sign-out navigates through `Platform.navigate` to keep the engine free of DOM access.

---

## Phase 2: dialogs, menus and forms {#p2-kit}

### src/ui/dialog.ts · tabbedDialog and overlayDialog
- refers-to: src/ui/dialog.ts :: `tabbedDialog`, `overlayDialog`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

The dialog DOM is built on first open, and each tab renders on its first visit; later visits call the refresh function the tab returned. `overlayDialog` binds a dialog to `state.overlay` and `overlayTab`: the state opens and closes it, and closing it by Escape, the close button or an outside click resets the state. Tabs can be hidden per open through `visible`.

### src/ui/dialog.ts · confirmTyped
- refers-to: src/ui/dialog.ts :: `confirmTyped`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Irreversible deletions (a workspace, a stranded workspace, an account) ask for the exact name or email to be typed; the button stays disabled until it matches.

### src/ui/menu.ts · reopen guard
- refers-to: src/ui/menu.ts :: `menuButton`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Clicking the anchor of an open menu closes it on pointerdown (outside-dismiss) and would reopen it on click. The anchor records when its menu closed and ignores a click within 350 ms of that. The guard applies only when a close was recorded.

### src/ui/menu.ts · removed reopen guard
- refers-to: src/ui/menu.ts :: `menuButton`
- kind: removed-code
- logged: v0.2.0 · 2026-10-07

```ts
const closedAt = Number(anchor.dataset.menuClosedAt ?? 0);
if (anchor.getAttribute("aria-expanded") === "true" || performance.now() - closedAt < 350) return;
```

With no close recorded, `closedAt` was 0, and `performance.now()` counts from page load, so every click in the first 350 ms after a load was ignored. Found by the browser verification clicking the account menu right after a reload.

### src/ui/form.ts · status and busy
- refers-to: src/ui/form.ts :: `status`, `busy`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

The status line reserves one line of height (`.form-status`), so showing an error never shifts the layout. `busy` disables the button at once but shows the busy look only after 300 ms and keeps it at least 250 ms, so fast requests do not flicker. Errors that are not `ApiError` are written to the console before the generic sentence is shown, so a client bug cannot hide behind "Something went wrong".

### src/ui/avatar.ts · tileColor
- refers-to: src/ui/avatar.ts :: `tileColor`, `COLORS`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

Must stay identical to `TileColor` in `internal/server/server.go` (hash `h*31 + code point`, unsigned 32-bit, modulo the palette in this order), or a workspace tile changes colour after the first paint.

---

## Phase 2: settings dialogs {#p2-settings}

### src/ui/account.ts · QR code
- refers-to: src/ui/account.ts :: `twoFactorSection`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

The server's SVG is shown through an `<img>` with a data URL rather than inserted as markup, so nothing in it can run; the document CSP already allows `data:` images. The key is also shown in groups of four for typing by hand.

### src/ui/account.ts · language change
- refers-to: src/ui/account.ts :: `languageTab`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Every control saves on change. A language change shows a "Reload now" note instead of re-rendering the open app, because the server renders the page in the chosen language and a reload is the one clean way to switch every string.

### src/ui/workspace-settings.ts · boundTab
- refers-to: src/ui/workspace-settings.ts :: `boundTab`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

Rebuilds a tab whenever the dialog opens on a different workspace than the one it was built for, and otherwise runs the tab's own refresh. (Moved here from a source comment.)

### src/ui/admin.ts · SettingsStore and SettingsForm
- refers-to: src/ui/admin.ts :: `SettingsStore`, `SettingsForm`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`SettingsStore` holds one snapshot of the instance settings, shared by every tab of the dialog so a save on one tab is seen by the others (the sign-in tab's redirect addresses follow the public address saved on the general tab). `SettingsForm` binds controls to setting keys and sends only the keys whose value changed. Secret fields send the stored sentinel back unless typed into or removed (see `settings.go` in the backend log). A refused value marks its field invalid and names it. (Moved here from source comments.)

---

## Phase 2: styles {#p2-styles}

### src/styles/base.css · hidden attribute
- refers-to: src/styles/base.css :: `[hidden]`
- kind: rationale
- logged: v0.2.0 · 2026-10-07

The hidden attribute always wins over a component's own display value. Without `!important`, any class that sets `display` (`.btn`, `.section`, `.callout`) beat the attribute at equal specificity, which left a "Sign out" button on the current device, an empty emergency section and a reload note visible. This is the one deliberate `!important` outside the reduced-motion block. (Moved here from a source comment.)

### src/styles/base.css, forms.css, panels.css, settings.css · removed hidden overrides
- refers-to: src/styles/forms.css :: `.field`; src/styles/panels.css :: `.dialog__panel`; src/styles/settings.css :: `.check-list`
- kind: removed-code
- logged: v0.2.0 · 2026-10-07

```css
.field[hidden] { display: none; }
.dialog__panel[hidden] { display: none; }
.check-list[hidden] { display: none; }
```

Per-component patches for the problem above, made redundant by the global rule.

### src/styles/forms.css · tint fallback
- refers-to: src/styles/forms.css :: `.avatar`, `.tile`, `[data-color]`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

The default tint is a `var()` fallback (`var(--tint, var(--text-muted))`), not a declaration on `.avatar, .tile`. A declaration there has the same specificity as `[data-color="..."]` and comes later, so it overrode every chosen colour and all avatars rendered grey.

### src/styles/forms.css · removed rules
- refers-to: src/styles/forms.css :: `.avatar, .tile`, `.qr`
- kind: removed-code
- logged: v0.2.0 · 2026-10-07

```css
  --tint: var(--text-muted);
```

```css
.qr svg {
  display: block;
  inline-size: 100%;
  block-size: 100%;
}
```

The first was the grey override described above. The second styled an inline SVG QR code; the code is now an image (see `account.ts · QR code`).

### src/styles/forms.css · field alignment
- refers-to: src/styles/forms.css :: `.field`
- kind: explainer
- logged: v0.2.0 · 2026-10-07

`align-content: start` keeps a field's control at its natural height when a neighbour in the same `.form-row` is taller because of a hint line; without it a select next to a hinted input stretched to a taller box.

### src/styles/overlays.css · clicks while closing
- refers-to: src/styles/overlays.css :: `.scrim`, `.dialog`
- kind: warning-context
- logged: v0.2.0 · 2026-10-07

Scrims and dialogs take pointer events only while `.is-visible`. During the 220 ms fade-out they used to swallow clicks, so clicking the account menu right after closing a dialog did nothing. Found by the browser verification.

---

## v0.2.1: fonts, appearance and in-place panes {#v021}

### src/styles/fonts.css · no flash, no reflow
- refers-to: src/styles/fonts.css :: every `@font-face`; index.html :: font preload; src/ui/theme/tokens.css :: `--font-sans`, `--font-mono`
- kind: rationale
- logged: v0.2.1 · 2026-10-07

Three parts work together. The Inter latin text face is preloaded from the document head, so on a normal connection it is ready before first paint. Every face uses `font-display: optional`: if a face is not ready within the browser's short block period it is not used for that page at all, so text is never re-laid out when it arrives later (it is cached for the next load). The fallbacks "Inter Fallback" and "JetBrains Mono Fallback" are local Arial or Liberation Sans and Courier New or Liberation Mono with size, ascent, descent and line-gap overrides computed from the fonts' metrics (capsize's method, run once in scratch), so even a fallback page has the same line boxes. Verified: title and user-name widths constant across every frame of a throttled cold load and a warm load, CLS 0.

### src/styles/fonts.css · subsets and weights
- refers-to: src/styles/fonts.css :: `unicode-range`, `font-weight`
- kind: explainer
- logged: v0.2.1 · 2026-10-07

Latin covers English and German (including umlauts and sharp s); latin-ext is fetched only when a character in its range is on the page. Inter ships upright and italic (italic for the editor in Phase 4), JetBrains Mono upright only; a mono italic is synthesised. Variable weights: Inter 100 to 900, JetBrains Mono 100 to 800. Glyphs outside the subsets (for example the arrows and Mac modifier symbols in shortcut hints) come from the system stack in the token.

### src/ui/theme/tokens.css · data-font
- refers-to: src/ui/theme/tokens.css :: `--font-system-sans`, `--font-system-mono`, `:root[data-font="system"]`
- kind: explainer
- logged: v0.2.1 · 2026-10-07

The system stacks are tokens of their own; the shipped fonts sit in front of them in `--font-sans` and `--font-mono`. `data-font="system"` on the html tag points both at the system stacks. The server writes the attribute for people who chose it; `session.ts` keeps it in step when the choice changes.

### src/ui/account.ts · Appearance
- refers-to: src/ui/account.ts :: `profileTab` (Appearance section)
- kind: explainer
- logged: v0.2.1 · 2026-10-07

The theme choice mirrors `state.themePref` both ways, so it and the sidebar's segmented control always agree; it stays per device. The system font switch is an account preference saved at once and undone if the save fails.

### src/ui/account.ts · token workspace picker
- refers-to: src/ui/account.ts :: `tokensTab` (`fillPicks`)
- kind: explainer
- logged: v0.2.1 · 2026-10-07

The checkboxes are a keyed list now: a refresh adds or removes only the workspaces that changed and keeps the ticks and focus of the rest.

### src/ui/account.ts · removed picker rebuild
- refers-to: src/ui/account.ts :: `fillPicks`
- kind: removed-code
- logged: v0.2.1 · 2026-10-07

```ts
const chosen = new Set([...picks.querySelectorAll<HTMLInputElement>("input:checked")].map((i) => i.value));
picks.replaceChildren(
  ...me(engine)
    .workspaces.filter((w) => !w.break_glass)
    .map((w) => {
      const box = h("input", { attrs: { type: "checkbox", value: w.id } });
      box.checked = chosen.has(w.id);
      return h("label", { class: "check" }, box, h("span", { text: w.name }));
    }),
);
```

Rebuilt the visible list on every refresh of the tab.

### src/ui/admin.ts · users detail
- refers-to: src/ui/admin.ts :: `usersTab` (`paintDetail`, `buildDetail`, `accessSection`)
- kind: rationale
- logged: v0.2.1 · 2026-10-07

The detail pane is built once per selected person (keyed by id, whether it is you, whether it is the owner, whether you are the owner, and whether you may manage them) and patched on every later refresh through the collected patch functions. Handlers read the latest copy of the person, not the one the pane was built with. Selecting someone else swaps the pane in one operation, built off the page first. The previous version rebuilt the whole pane after every role change, deactivation or two-factor reset, which lost focus and redrew everything; it was replaced before v0.2.1 and is in git history at v0.2.0 (`paintDetail` in `web/src/ui/admin.ts`).

### src/ui/admin.ts · paintBadges and the overview row
- refers-to: src/ui/admin.ts :: `paintBadges`, `workspacesTab` (`overviewRow`, `updateOverview`)
- kind: explainer
- logged: v0.2.1 · 2026-10-07

Badge rows are replaced only when their signature (role, two-factor, deactivated) changes. Overview rows create their two badges and the emergency button once and only toggle `hidden`; the button looks up the latest copy of its workspace in `latest`.

### src/ui/workspace-settings.ts · proposal callout
- refers-to: src/ui/workspace-settings.ts :: `agentsTab` (`proposed`, `proposalBy`, `proposalText`)
- kind: explainer
- logged: v0.2.1 · 2026-10-07

Built once; a reload of the rules only sets its texts and visibility. "Load into editor" uses the latest proposal text.

### deliberate content swaps
- refers-to: src/ui/account.ts :: `twoFactorSection`; src/ui/account.ts :: token reveal; src/ui/workspace-settings.ts :: invitation link; src/ui/workspace-settings.ts :: `boundTab`
- kind: warning-context
- logged: v0.2.1 · 2026-10-07

These are the remaining places that replace a container's children, all on purpose: the two-factor steps (off, enrol, recovery codes, on) after a click, the one-time token and invitation link after a click, and a settings tab built for a different workspace while its dialog is opening (before it paints). Each builds the new content off the page and swaps it in one operation. Do not add a refresh path that calls them for unchanged content.

---

## Phase 3: engine {#p3-engine}

### src/engine/pages.ts · PageStore
- refers-to: src/engine/pages.ts :: `PageStore`, `StoreChange`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

One map of pages by id plus a set of child ids per `workspace:parent` slot; sorted child lists are cached per slot and dropped when a page enters or leaves it. Every change is one `StoreChange` (`upsert` with the previous version, `remove`, `loaded`, `favorites`, `tags`, `trash`), so views patch exactly the rows involved. A listener that throws is logged and does not stop the others or the write in progress. Pages from workspaces that are not loaded (favorites, tabs) live in the same map; `isLoaded` says whether a workspace's whole tree is there.

### src/engine/pages.ts · edit and flush
- refers-to: src/engine/pages.ts :: `edit`, `flush`, `withEdits`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

Field edits apply locally at once and go to the server 350 ms after the last keystroke (immediately for icon, cover, tags and visibility). While a request is in flight, its values and any newer local values overlay whatever the server or the event stream sends, so an echo of an older title can never jump the caret back. On failure the edit is dropped, an error is reported and the page is fetched fresh. `flushAll` runs on page hide.

### src/engine/pages.ts · optimistic moves
- refers-to: src/engine/pages.ts :: `move`, `keyFor`, `wouldCycle`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Within a workspace the page is placed at once with a client-side key between its new neighbours; the server's answer carries the real key, which sorts the same way, so nothing moves twice. A failed move puts the page back. Moves to another workspace are not optimistic: the page leaves when the server says so.

### src/engine/live.ts · stream client
- refers-to: src/engine/live.ts :: `Live`
- kind: rationale
- logged: v0.3.0 · 2026-10-07

Uses `EventSource` but does its own reconnecting, because the built-in retry has no backoff and no watchdog. Any message (including the 20 second ping) re-arms a 45 second watchdog; silence reconnects. Errors back off 1, 2, 5, 10, 20 seconds. The cursor is the last event id seen; it is replaced by the hello's sequence only on reset or first contact, so replayed events still advance it.

### src/engine/index.ts · start, resync and queueing
- refers-to: src/engine/index.ts :: `start`, `resync`, `dispatch`, `onEvent`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

With boot data the store is seeded synchronously and the stream starts at the boot cursor. Without it (the Vite dev server) the stream starts first and the first hello triggers a load. A hello with `reset` refetches every loaded workspace, favorites, the account and the open page; events that arrive meanwhile are queued and applied in order afterwards, so the snapshot never overwrites something newer. A hello with a different server version than the first one sets `newVersion`. Workspace `members`, `settings`, `rules` and `deleted` notices and user `workspaces` notices refresh the account.

### src/engine/router.ts and index.ts · tabs and history
- refers-to: src/engine/router.ts :: `openTab`, `openNewTab`, `closeTab`, `cycleTab`; src/engine/index.ts :: `commit`, `restoreNav`, `landing`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Opening a page reuses its tab, else replaces the active tab, else appends; opening in a new tab inserts after the active one. Every history entry stores the tab list and route, so back and forward restore the exact tab set. Tabs persist in `formmd.tabs`. Closing the active tab activates the neighbour that slides in, else the previous one, else home. Home is a waypoint: once the workspace's tree is loaded it opens the last page seen in that workspace (`formmd.last.<workspace>`), a tab from it, or its first page. The current workspace follows the open page.

---

## Phase 3: shell {#p3-shell}

### src/ui/tree.ts · keyed rendering
- refers-to: src/ui/tree.ts :: `renderList`, `syncChildren`, `patchRow`, `renderParent`, `onChange`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

Each page has one `li` for its lifetime (in `nodes`), with the row first and the child group second. A store change re-renders only the parents involved; a content change patches one row. The insertion cursor is recomputed from the previous sibling on every step, and leftovers are removed only if they are still in the list being rendered, because rendering a child group can pull a node out of the list the outer loop is walking (a page dropped inside its own former neighbour). Getting either wrong throws `NotFoundError` or deletes a row that just moved.

### src/ui/tree.ts · reveal and expansion
- refers-to: src/ui/tree.ts :: `setActive`, `revealActive`, `toggle`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Expanded rows persist per workspace in `formmd.expanded.<workspace>`. Opening a page expands its ancestors and scrolls its row into view; this runs again when the tree loads, since the shell mounts before the store is seeded.

### src/ui/tree.ts · pointer drag
- refers-to: src/ui/tree.ts :: `pointerdown` handler, `resolveTarget`, `updateDrag`, `endDrag`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Pointer events, not HTML drag and drop, so the ghost, zones and scrolling are ours. A drag starts after 5 px. The top 30 percent of a row means before, the bottom 30 percent after, the middle inside; dropping into the page's own subtree is not a target. After an expanded row with children means first child. Hovering inside for 650 ms expands the row; the list scrolls near its edges. Favorites accept before and after, and a tree row dropped there becomes a favorite at that spot. Escape cancels; the click that ends a drag is swallowed. Touch keeps native scrolling and does not drag.

### src/ui/tree.ts · keyboard
- refers-to: src/ui/tree.ts :: `keydown` handler, `setRoving`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

One row at a time has `tabindex="0"`. Up and down walk visible rows, right expands or enters, left collapses or climbs, Home and End jump, Enter opens (with Ctrl or Cmd in a new tab), F2 opens and focuses the title, Ctrl or Cmd plus Backspace (or Delete) trashes with an undo toast and hands focus to the next row, Shift+F10 or the context-menu key opens the menu.

### src/ui/page-view.ts · in-place header
- refers-to: src/ui/page-view.ts :: `paint`, `setValue`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

The header is built once. Switching pages rewrites its fields in one pass; until the next page's data exists (a link to a page outside the loaded tree) the previous page stays rather than blanking. A focused title or description is never overwritten except when the page changes. `field-sizing: content` sizes the textareas where supported; elsewhere `autosize` sets the height.

### src/ui/page-view.ts · tags
- refers-to: src/ui/page-view.ts :: `suggestTags`, `cleanTag`, tag input handlers
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Suggestions come from the workspace's tags by frequency: prefix matches, then substring matches, then close spellings (edit distance 1 from three letters, 2 from five). Enter, comma or Tab add the typed text unless a suggestion was chosen with the arrows; Backspace in an empty field removes the last tag. Tags are trimmed, lose a leading `#`, and spaces become hyphens, matching the server. A chip opens a menu to filter by the tag, set its workspace colour or remove it.

### src/ui/pickers.ts · popovers
- refers-to: src/ui/pickers.ts :: `popover`, `openIconPicker`, `openCoverPicker`, `uploadPicture`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

Pickers are anchored, non-modal layers on the popover layer, so they open above dialogs (workspace settings) and close on an outside press or Escape. The icon grid filters by hiding buttons, never rebuilding; a tint chosen while the page already has an icon recolours it at once. Uploads go through a temporary file input and report progress, success or the server's refusal in one toast.

### src/ui/routes.ts · views
- refers-to: src/ui/routes.ts :: `mountRoutes`; src/styles/pages.css :: `.view` rules
- kind: explainer
- logged: v0.3.0 · 2026-10-07

All four views exist in the document; `data-route` on the root shows one (the server sets it too, so the first paint shows the right one). Scroll positions are remembered per route and page.

### src/ui/topbar.ts · update notice
- refers-to: src/ui/topbar.ts :: `paintBanner`; src/styles/pages.css :: `.banner`
- kind: rationale
- logged: v0.3.0 · 2026-10-07

The notice floats over the sheet instead of taking a grid row, so its arrival never pushes the page down. Reload flushes pending edits first.

### src/styles/pages.css · picture placeholders
- refers-to: src/styles/pages.css :: `.tile[data-kind]`, `.avatar[data-kind]`
- kind: explainer
- logged: v0.3.0 · 2026-10-07

The server renders the initial letter and the kind of picture; until the client paints the icon or image, the letter is transparent, so a workspace with an icon never flashes its letter first.

### z-index: menus and popovers
- refers-to: src/styles/panels.css :: `.menu`; src/styles/pages.css :: `.popover`, `.drag-ghost`
- kind: warning-context
- logged: v0.3.0 · 2026-10-07

Menus, popovers and the drag ghost moved from `--z-dropdown` to `--z-popover`: anything anchored must be able to open from inside a modal dialog, which sits on `--z-overlay`. `--z-dropdown` is now unused and kept in the scale.

---

## Phase 4: documents and editor {#p4}

### src/engine/doc/docs.ts · sessions, readiness and generation
- refers-to: src/engine/doc/docs.ts :: `DocSession.opened`, `message`, `markReady`, `reset`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

A session is ready when IndexedDB has loaded a non-empty fragment or the server's step 2 has arrived, whichever is first, or when access is denied (so a waiting view can show the notice). On `opened` the session reads the generation stored in IndexedDB before it answers anything: incoming sync frames are queued in `gate` until then, and a mismatch clears the local copy and starts a fresh Y.Doc (`reset`), which the editor rebinds to. Local updates are sent only while the socket is live and the person may write; updates applied from IndexedDB or from the server (origin is the persistence or the session) are never echoed, and offline edits reach the server through the step 2 that answers the server's step 1 on the next `opened`. A read-only session does not answer the server's step 1.

### src/engine/doc/docs.ts · DocStore
- refers-to: src/engine/doc/docs.ts :: `DocStore.open`, `release`, `prefetch`, `trim`, `clearLocal`, `dbName`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

Sessions are kept in insertion order as an LRU of eight; a session with references is never evicted. `prefetch` opens and releases, so hovering a row loads the page into memory and IndexedDB without holding it. Database names are `formmd-doc-<user>-<page>`, so two accounts in one browser never share a copy, and sign-out deletes every `formmd-doc-` database. Hidden tabs set every local awareness state to null and restore an empty state when visible again; the cursor plugin refills it on the next selection.

### src/engine/doc/sync.ts · DocSync
- refers-to: src/engine/doc/sync.ts; backend log `internal/doc/conn.go · the socket protocol`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

One socket serves every page. Each channel is re-opened after a reconnect. The watchdog closes a socket that has heard nothing for 45 s (the server pings every 20 s). Backoff is jittered from 0.5 s to 15 s and reset by `reconnectNow` on online and visibility. Close code 4001 (signed out) stops reconnecting.

### src/engine/doc/schema.ts · names and DOM are a contract
- refers-to: src/engine/doc/schema.ts; backend log `internal/doc/html.go · first-frame HTML must match the editor`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

Node and mark names are the CRDT's element and format names, read by the Go side; renaming one orphans stored documents. Mark order (link, strong, em, strike, underline, highlight, color, code) decides nesting in the DOM and matches the server's. Block ids come from `newBlockId` (ten base32 characters) and are not read from pasted HTML, so a pasted block always gets a fresh id. The callout's class is `doc-callout` because `.callout` is the settings dialogs' notice box.

### src/extensions/blocks/editor.ts · zero-flash binding
- refers-to: src/extensions/blocks/editor.ts :: `bind`, `show`, `loading`
- kind: rationale
- logged: v0.4.0 · 2026-10-08

The view is created once with the server-rendered body element as its root (`mount`), and every later page is an `updateState` on the same view. The state's document comes from `initProseMirrorDoc` and its mapping is passed to `ySyncPlugin`, so the first render already shows the content and the plugin does not re-render on a timer. A page that is not ready yet shows nothing new: the page view holds (see below), and only past the hold does the editor switch to an empty, read-only state with a reserved height (`is-loading`). External pictures in pasted HTML are removed, because the document CSP allows only this site's images.

### src/ui/page-view.ts · the page switch hold
- refers-to: src/ui/page-view.ts :: `paint`, `HOLD_MS`, `onPage`
- kind: rationale
- logged: v0.4.0 · 2026-10-08

When the route moves from one page to another and the next document is not ready, the whole page view (header and body) keeps showing the old page until the document is ready or 450 ms pass, so a title is never painted over another page's body. Coming from another route, or the first paint, never holds. Hovering a page row for 90 ms prefetches its document, which makes most switches instant.

### src/extensions/blocks/plugins.ts · block ids
- refers-to: src/extensions/blocks/plugins.ts :: `idsPlugin`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

After any local change, blocks without an id or with an id already seen earlier in the document get a fresh one, so the first copy keeps its id after a split or a paste. Transactions that come from the sync plugin are skipped, so two people never fight over one block's id, and the fix is kept out of undo history.

### src/extensions/blocks/triggers.ts · slash, @ and [[
- refers-to: src/extensions/blocks/triggers.ts :: `triggerPlugin`, `TriggerView`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

A trigger opens only at the start of a text block or after whitespace, never in code. The typed character is inserted by the plugin in the same transaction that opens the menu, so the menu's start position is exact. The menu closes when the cursor leaves the run, the trigger character is deleted, the query has two spaces in a row, or (for the slash menu) nothing matches and a space was typed. Members for @ are fetched once a minute per workspace.

### src/extensions/blocks/index.ts · editor shortcuts in the shared keymap
- refers-to: src/extensions/blocks/index.ts :: `setup`; src/ui/keyboard.ts :: `activeScopes`; src/ui/shortcuts-sheet.ts :: `LISTED_SCOPES`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

Marks, turn into, undo and redo, moving and duplicating blocks and ticking to-dos are commands bound in the `editor` scope, which is active while focus is inside a `.ProseMirror` element. The window capture listener runs them before ProseMirror sees the key, and a command that is not enabled lets the key through (Ctrl+Enter falls back to leaving a code block). Enter, Backspace, Tab and the arrows stay in ProseMirror's own keymap.

### src/extensions/blocks/markdown.ts · on-demand parser
- refers-to: src/extensions/blocks/markdown.ts :: `preloadMarkdown`, `looksLikeMarkdown`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

markdown-it is loaded the first time the editor gets focus. Until it has loaded (or if loading failed offline, which resets the loader so the next focus retries) pasted text is handled as plain text. The highlighter chunk follows the same retry rule.

### src/extensions/blocks/nodeviews.ts · CSP and node views
- refers-to: src/extensions/blocks/nodeviews.ts; src/extensions/blocks/editor.ts :: `cursorBuilder`, `selectionBuilder`
- kind: warning-context
- logged: v0.4.0 · 2026-10-08

Nothing in the editor may set a `style` attribute: the document CSP has no `unsafe-inline` for styles. Colours travel as `data-color` or `data-tone` and resolve through the `--tint` tokens; positions use the CSSOM (`el.style.transform`), which the CSP allows. That is why the collaborator cursor and selection builders replace y-prosemirror's defaults.

### src/extensions/blocks/media.ts · uploads
- refers-to: src/extensions/blocks/media.ts :: `uploadFiles`, `boundary`
- kind: explainer
- logged: v0.4.0 · 2026-10-08

Uploads use XMLHttpRequest for progress. A local-only widget marks the insertion point at a block boundary while the file uploads; the finished block is inserted where the widget has been mapped to, so other people's edits in between do not misplace it. Images are measured first so the block reserves its height. The form fields keep the order the server reads: purpose, page_id, name, then the file.

### src/engine/collections.ts · query sessions and windows
- refers-to: src/engine/collections.ts :: `QuerySession`, `setVisible`, `pump`, `window`, `dropWindows`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

A session holds one view's result as `slots` (row ids by position, `undefined` until loaded) plus the rows and refs it has seen. Rows load in windows of 100. `setVisible` cancels any window that has left the visible range by more than one window, waits until scrolling pauses for 70 ms (or 220 ms at most while it keeps moving) and then fetches at most three missing windows, nearest first; each finished window pulls the next. A cancelled request rejects with `cancelled` and is never reported. Grouped views keep `groups` and `lanes` instead of slots and page within a group with `moreInGroup`.

### src/engine/collections.ts · edits are optimistic
- refers-to: src/engine/collections.ts :: `setValue`, `flushRow`, `pending`, `apply`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

`setValue` patches every open session at once and sends the change after the debounce; changes made while a write is in flight are folded into the next write. While a row has pending changes, live events for only that row are ignored, so a slow echo cannot undo typing. A failed write reports the error and refreshes the row from the server.

### src/engine/collections.ts · first pages
- refers-to: src/engine/collections.ts :: `seedQuery`, `takeBootQuery`, `load`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

The boot document and `GET /api/collections/{id}?view=` both carry the first 100 rows of a table or list view. They are kept per view id and taken once, within 15 seconds; an older one is ignored and the view queries instead. `load(id, false, view)` asks for the first page only when the collection is not cached yet.

### src/engine/api.ts · cancellable requests
- refers-to: src/engine/api.ts :: `request` (`cancel`); src/engine/client.ts :: `collections.query`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

`request` takes an optional `AbortSignal`. Aborting it throws `ApiError` with code `cancelled`, which callers drop silently; the timeout still throws `timeout`.

### src/ui/page-view.ts · switching to a database
- refers-to: src/ui/page-view.ts :: `HOLD_MS`, `HOLD_DB_MS`, `prepareDb`, `showDb`, `paint`; src/styles/shell.css :: `.topbar::after`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

The current page stays on screen until the next one is ready: 450 ms at most for a document, 1,600 ms for a database, whose readiness means its first rows are painted in a detached box. While a switch is held the root carries `data-navigating`, and after 180 ms a thin line moves along the bottom of the top bar; a switch that is ready sooner never shows it. Do not shorten the database hold below one slow round trip, or a database title appears over an empty table.

### src/styles/database.css · full-width databases without a width change
- refers-to: src/styles/database.css :: `.view--page`, `.page-db`, `--db-w`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

The page column keeps the same width for documents and databases; a database breaks out of it with container query units (`--db-w: max(100%, calc(100cqi - 2 * var(--space-10)))` and a negative start margin). Changing `.page` width by page kind made every switch between a document and a database shift the layout.

### src/extensions/database/views/table.ts · virtual rows
- refers-to: src/extensions/database/views/table.ts :: `ROW_H`, `OVERSCAN`, `paintFlat`, `visibleRange`
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

Ungrouped tables give the body the full height (`total * 34px`) and position only the visible rows plus 10 above and below with `transform`. Rows not yet loaded are drawn as placeholders of the same height, so nothing below moves when they fill. Grouped tables flow normally and page within each group. Keep `ROW_H` equal to `--row-h` in the stylesheet.

### src/extensions/database/surface.ts · switching views
- refers-to: src/extensions/database/surface.ts :: `mountView`, `ready`
- kind: explainer
- logged: v0.5.0 · 2026-10-08

A new view renders off screen and replaces the old one when its first result is painted, or after 450 ms. The surface's `ready` resolves after the first view has painted, which is what the page switch waits for.

### src/extensions/database/views/timeline.ts and calendar.ts · keyed painting
- refers-to: src/extensions/database/views/timeline.ts :: `ResizeObserver`; src/extensions/database/views/calendar.ts :: reconcile of cells and items
- kind: warning-context
- logged: v0.5.0 · 2026-10-08

The calendar reconciles days and items by key; it never rebuilds the month grid. The timeline measures its width before placing bars and scrolling to today, and repaints once through a ResizeObserver when it was first painted detached with zero width.

## Phase 6: search and editor completion {#p6}

### src/extensions/database/load.ts · the database chunk and module preload
- refers-to: src/extensions/database/load.ts :: `loadDatabase`, `databaseViews`; src/extensions/database/views-entry.ts; ../internal/static/static.go :: `readPreloads`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

The views, row pages, forms and CSV import load as one chunk the first time a database is shown, which brought the up-front script back under its budget. When the server renders a page that needs the chunk, it reads the Vite manifest and adds `modulepreload` links for it in the head, so a database page loaded directly does not wait for a second round trip.

### src/ui/search.ts · the palette
- refers-to: src/ui/search.ts :: `mountSearch`, `fillMarked`; src/main.ts :: `ensureSearch`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

Ctrl or Cmd plus K (or P) opens it; the chunk is fetched on first use and preloaded when the browser is idle. Typing is debounced and every request carries an abort signal, results are reconciled by key, and `\x02`/`\x03` markers from the server become `mark` elements through DOM nodes, never through HTML. A leading `>` switches to actions. Escape goes through the layer stack, whose close handler hides the palette.

### src/extensions/blocks/math.ts · equations
- refers-to: src/extensions/blocks/math.ts :: `MathView`, `mathRules`, `mathKeys`; src/extensions/blocks/math-render.ts :: `renderTex`; src/extensions/blocks/mathml.ts :: `mathElement`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

Block and inline equations store TeX and the rendered MathML; KaTeX (with mhchem) loads on first edit and produces MathML only, which every browser draws natively, so readers and the first frame need no script. MathML is rebuilt through an element and attribute allow-list on the client as on the server. `$$x$$` typed in text becomes inline math and `$$` on an empty line a block; a single `$` is left alone so prices stay prices.

### src/extensions/blocks/columns.ts · never touch the row's attributes
- refers-to: src/extensions/blocks/columns.ts :: `ColumnView.drag`, `is-resizing`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

The `columns` node has no node view, so ProseMirror re-reads any attribute change on its element: adding a class to the row while dragging a resize grip made the editor re-parse the row, rebuild every column and drop the pointer capture. State during a drag lives on the column's own element (its node view ignores its own attribute mutations); widths are painted as `data-w` on each column and written to the document once, on pointer up.

### src/extensions/blocks/columns.ts · side drops and empty columns
- refers-to: src/extensions/blocks/columns.ts :: `sideTarget`, `sideDrop`, `removeDragged`, `columnsPlugins`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

A drag over the outer fifth of a block (at most 64 px) shows a vertical marker and drops beside it; a drag anywhere else is ProseMirror's own drop. When that ordinary drop lifts the only block out of a column, ProseMirror leaves an empty paragraph to satisfy the schema; the drop handler remembers the column and the next drop transaction removes it (or unwraps a two-column row). Any row left with one column is unwrapped by the normalising plugin.

### src/extensions/blocks/handle.ts · the handle inside columns
- refers-to: src/extensions/blocks/handle.ts :: `track`, `lastX`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

The handle probes the column under the pointer rather than the editor's left edge, so blocks in later columns get their own handle. Pointer moves over the handle itself are ignored (the target stays put) and moves over a column resize grip hide it.

### src/extensions/blocks/links.ts · previews and imports
- refers-to: src/extensions/blocks/links.ts :: `linksPlugin`, `importMedia`, `unfurlBookmark`, `offerLinkChoice`, `embedFor`
- kind: explainer
- logged: v0.6.0 · 2026-10-08

Local transactions that add media or link cards mark the plugin dirty; the scan runs after the dispatch. Media whose source is another site or a data URL are imported once per block and replaced by the file block with its size, and an import that fails offers a retry in the block. Link cards are marked `fetched` before the request so collaborators do not fetch the same card. The paste menu anchors to a 1 px element in the editor wrapper, outside ProseMirror's DOM, because the menu sets attributes on its anchor.

### src/extensions/blocks/diagram.ts · the renderer bridge
- refers-to: src/extensions/blocks/diagram.ts :: `drawDiagram`, `sourceSum`; src/sandbox/main.ts; src/extensions/blocks/nodeviews.ts :: `CodeView.paintDiagram`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

One hidden iframe (`sandbox="allow-scripts"`, opaque origin) renders every diagram; replies are accepted only from its window. The SVG comes back sized from its viewBox and is shown only as an `img` from a data URL, so nothing it contains can run. The drawing, its size and a checksum of the source are stored on the code block by a writer, so readers and the first frame need no renderer; a stale checksum triggers a redraw. Dark themes invert the neutral drawing with a CSS filter. Mermaid splits labels into word spans, so tests must not look for a phrase inside the SVG.

### src/extensions/blocks/synced.ts · nested editors
- refers-to: src/extensions/blocks/synced.ts :: `SyncedView`, `createSynced`, `contentOf`; src/extensions/blocks/editor.ts :: `prepare`, `syncedSnapshot`, `doc`
- kind: warning-context
- logged: v0.6.0 · 2026-10-08

A synced block is an atom whose view opens the original page's session and mounts a nested editor bound with `ySyncPlugin` to that document's `s:<key>` root, with its own undo manager. The nested editor's context is the host's with `pageId`, `view` and `writable` overridden, so uploads land on the original page. The global keymap only handles editor shortcuts when the main view has focus, so the nested editor binds undo, redo and the marks itself. The view rebinds after a session reset (a new Y.Doc). The first frame's synced HTML is captured before ProseMirror replaces it and shown until the source session is ready; page switches inside the app prefetch the source documents (up to six, 1.5 s at most) so they are usually ready. Unsync all sets `released` in the original document's `synced` map; copies convert themselves when a writer has them open.

---

## Phase 7: collaboration, sharing and identity {#p7}

### src/engine/index.ts · can() and guests
- refers-to: src/engine/index.ts :: `can`, `canWrite`; src/engine/pages.ts :: `teams`, `roots`, `shared`, `teamOf`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

Every page row carries its level from the server; `can(id, level)` compares against it, so menus, the editor and the share dialog never compute access themselves. Guests have no workspace role: their tree is the shared roots only, and pages detached from a hidden parent arrive with `detached` set.

### src/extensions/blocks/comments.ts · anchors follow the text
- refers-to: src/extensions/blocks/comments.ts :: `encodeRange`, `resolveAnchor`, `commentsPlugin`
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

Anchors are Yjs relative positions encoded as base64. Remote transactions (ySync origin) rebuild the highlight decorations from the anchors; local ones map them. Read-only bubbles set the range before placing the floating element, or they place off-screen.

### src/extensions/blocks/suggest.ts · drafts as decorations
- refers-to: src/extensions/blocks/suggest.ts :: `suggestPlugin`, `suggestKey`, `suggestUI`; src/extensions/blocks/editor.ts :: modes
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

In Suggesting, `filterTransaction` blocks document changes and typing, keys and paste build drafts drawn as decorations (deletions inline, insertions as widgets with `side: -1`). The draft takes the server id as soon as the POST returns and keeps the widget key `${id}:${text}`, so the stored suggestion does not render twice. Accepting dispatches with meta `{apply: true}`, the only way past the filter; `restoreDoc` uses the same meta.

### src/extensions/blocks/editor.ts · restoreDoc keeps blocks being typed in
- refers-to: src/extensions/blocks/editor.ts :: `restoreDoc`, `remoteBlocks`; src/ui/history-dialog.ts :: restore
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

A restore replaces the whole document in one transaction; y-prosemirror turns it into a minimal Yjs diff, so typing that has not reached this browser yet merges. Top-level blocks holding another collaborator's cursor (from awareness, mapped through the binding) are taken from the live document instead of the version; such a block absent from the version is inserted after its nearest kept neighbour. The history dialog saves a `restore` version first.

### src/ui/history-dialog.ts · preview from the stored state
- refers-to: src/ui/history-dialog.ts :: `versionDoc`, `compare`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

A version's base64 Yjs state is applied to a scratch Y.Doc and turned into a ProseMirror node with `yXmlFragmentToProseMirrorRootNode`, then serialised with the schema's DOM serializer into the preview. Blocks are compared by block id (by position when a block has none): `changed` when the content differs, `gone` when the live page no longer has it.

### src/site · the published page script and stylesheet
- refers-to: src/site/main.ts; src/site/site.css; vite.config.ts :: input `site`, `iconTable`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The server renders published pages; this entry only opens toggles and reveals anchors inside closed toggles. The stylesheet imports the tokens, base, covers and editor styles so published blocks look like the editor, and overrides `body` to scroll. The build also emits `.vite/icons.json` (every UI icon and page glyph as SVG) for the server to inline.

### src/ui/publish-dialog.ts · partial updates
- refers-to: src/ui/publish-dialog.ts :: submit; internal/site/site.go :: `Input`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

Every site field is optional on the server and omitted fields keep their value; `password: ""` removes the password and an omitted password keeps it. The status is fetched before the dialog opens so it never opens empty and then fills.

### src/ui/form.ts and forms.css · switches that load
- refers-to: src/styles/forms.css :: `.switch[data-loading]`; src/ui/workspace-sites.ts, workspace-analytics.ts, account.ts
- kind: warning-context
- logged: v0.7.0 · 2026-10-09

A switch whose value comes from the server keeps its control invisible (`data-loading`) until the value arrives, so it never flips after paint. Lists that load start with their empty message hidden for the same reason.

### src/ui/bar-chart.ts · in-place bars
- refers-to: src/ui/bar-chart.ts :: `barChart`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The SVG and its bars are created once and reused; a new series only changes attributes, adding or removing bars when the number of days changes. Each bar has a `title` with the date, views and people.

### src/ui/auth.ts and index.html · the SAML button and SAML-only
- refers-to: index.html :: `data-sso-id="saml"`, `<!--slot:saml-name-->`, `.auth__alt--owner`; src/styles/auth.css :: `data-saml-only`; src/ui/auth.ts :: `owner-password`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The button's label is a server slot so it is right in the first frame. `data-saml-only="true"` hides the password step, the submit button, the divider and the sign-up line; the owner link sets it to `false` on the client to reveal the password form.

### src/main.ts and src/ui/settings-entry.ts · the settings chunk
- refers-to: src/main.ts :: `ensureSettings`; src/ui/settings-entry.ts :: `mountSettings`; src/ui/dialog.ts :: `overlayDialog`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The account, workspace and instance settings dialogs with all their tabs load as one chunk (23 KB gzipped), fetched when one of their overlays is asked for or at idle 2.5 s after start, like the search palette; this took the up-front script from 251 KB back to 229 KB. Because the chunk can arrive after the overlay was set, `overlayDialog` and the workspace dialog's overlay watchers run immediately on mount, so a dialog asked for early opens as soon as its code is there. A failed load clears the overlay so asking again retries.

### src/engine/index.ts · a role change refreshes page levels
- refers-to: src/engine/index.ts :: `setMe`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

Page levels come with the tree and the page detail, so a changed workspace role (for example member to viewer) would leave the old levels in place and the editor writable. `setMe` compares each workspace's role with the previous `me`; for each workspace whose role changed it reloads that tree if loaded and the open page's detail, and the editor's `detail` watcher then rechecks `editable`.

### src/styles/pages.css and index.html · first-frame chrome
- refers-to: src/styles/pages.css :: `:root:not([data-route="page"]) .topbar__page-actions`; index.html :: `<!--slot:version-->`
- kind: explainer
- logged: v0.7.0 · 2026-10-09

The page actions in the top bar are hidden by CSS on every route but a page, so a home or library load does not paint them and then remove them. The sidebar version text is a server slot, so the footer line has its height in the first frame instead of growing when health arrives.

## Phase 8: agents and AI {#p8}

### src/engine/api.ts · stream
- refers-to: src/engine/api.ts :: `stream`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

POSTs JSON and reads server-sent events from the response body with a `TextDecoderStream`, splitting on blank lines. An `error` event becomes an `ApiError` with the server's code; an aborted signal becomes code `cancelled`, which callers treat as a quiet stop.

### src/extensions/blocks/ai.ts · the Ask AI panel
- refers-to: src/extensions/blocks/ai.ts :: `openAI`, `aiPlugins`, `AIPanel`, `domSelection`, `render`, `reconcile`, `clean`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

The target range lives in plugin state and is mapped through every transaction, so remote edits during a stream move it correctly; a non-empty target is drawn with an inline decoration because focus moves to the panel. `openAI` first reads the DOM selection with `posAtDOM`: a key pressed right after a click or End can arrive before ProseMirror has read the new selection. The preview renders Markdown by parsing it into the schema and serializing that, never by inserting markdown-it's HTML, and drops media nodes first so a prompt injection cannot make the preview or the page load remote URLs. `reconcile` updates the preview in place (text data, matching elements recursively), so streaming replaces nothing.

### src/extensions/blocks/ai.ts · the AI block
- refers-to: src/extensions/blocks/ai.ts :: `AIBlockView`, `newAIBlock`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

The stream shows in a live layer while the body is hidden by a class on the block, then one transaction replaces the body and the layer goes in the same frame. The Regenerate button is hidden for readers by CSS on a read-only editor, not by the view, because a node view is not rebuilt when writability changes.

### src/extensions/database/autofill.ts · autofill
- refers-to: src/extensions/database/autofill.ts :: `autofillEditor`, `runAutofill`; src/extensions/database/propedit.ts
- kind: explainer
- logged: v0.8.0 · 2026-10-09

Saving a property whose autofill was just turned on or whose instruction changed fills every row; progress goes to one toast that updates in place. A second run on the same property aborts the first.

### src/engine/collections.ts · coalesced refreshes
- refers-to: src/engine/collections.ts :: `scheduleRefresh`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

Changed row ids accumulate in `dirty` until a refresh lands that was not superseded (its `seq` is still the latest). Before this, a burst of row events kept only the last event's ids, so rows updated in quick succession had fresh data but were never repainted.

### src/ui/agent-pane.ts · the agent pane
- refers-to: src/ui/agent-pane.ts :: `mountAgentPane`, `send`, `showMessage`; src/main.ts :: `ensureAgent`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

Loaded on first open as its own chunk; `main.ts` owns the top-bar click and the Ctrl+Shift+J command so a click before the chunk loads still opens it. The pane is a flex column, not a grid: hidden children leave a grid's row assignment and pushed the composer into the stretching row. The person's message and a thinking row are added on send, before the network, so the empty state leaves inside the input window and nothing shifts when the stream starts. Escape closes the pane only when no menu or other layer is open.

### src/ui/workspace-agents.ts · custom agents
- refers-to: src/ui/workspace-agents.ts :: `customAgentsSection`, `editor`, `describe`
- kind: explainer
- logged: v0.8.0 · 2026-10-09

Schedules are sent with the browser's IANA time zone. The trigger fields shown follow the trigger and repeat choices. Rows reconcile by id, and Edit reads the latest agent kept on the row element.

### src/extensions/blocks/meeting.ts · recording
- refers-to: src/extensions/blocks/meeting.ts :: `Recorder`, `MeetingView`, `process`, `place`
- kind: warning-context
- logged: v0.8.0 · 2026-10-09

The microphone and, when chosen, the shared tab or system audio are mixed in an `AudioContext` into one stream recorded as 32 kbps Opus; the recorder restarts every ten minutes so each segment is a file the transcription model can read alone (a timeslice chunk would lack headers), and stops itself after four hours. Recorders live in a map by block id so a rebuilt node view picks up a recording in progress. A block left in a working state by a closed tab offers Reset.

### src/ui/search.ts · AI answers
- refers-to: src/ui/search.ts :: `runAnswer`, `stopAnswer`, `QUESTION`; src/styles/search.css :: `.srch__*` grid rows
- kind: explainer
- logged: v0.8.0 · 2026-10-09

"Ask AI" is listed first when the query reads as a question and after the pages otherwise, so Enter keeps opening the best page for ordinary searches. Each palette part has an explicit grid row because the answer section is hidden most of the time.

## Phase 9: automations, charts, buttons, templates, views {#p9}

### src/extensions/database/views/chartdraw.ts · keyed SVG and export
- refers-to: src/extensions/database/views/chartdraw.ts :: `drawChart`, `keyed`, `layer`, `standalone`, `exportChart`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

Marks are reconciled by key inside fixed layers (grid, marks, labels), so a live update moves a bar's attributes instead of replacing the chart, and the frame keeps its size. The export copies computed fill, stroke and font values into presentation attributes, never a `style` attribute: the CSP forbids inline styles and the file must look right outside the app. PNG export draws that SVG onto a canvas at twice the size.

### src/extensions/database/views/chart.ts and dashboard.ts · settings and widgets
- refers-to: src/extensions/database/views/chart.ts :: `chartView`, `chartSettings`, `defaultSpec`; src/extensions/database/views/dashboard.ts :: `dashboardView`, `defaultWidgets`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The chart spec lives in `layout.chart` of the view config and a dashboard's cards in `layout.widgets`; both save through `saveConfig` with a short debounce. Each card asks the server for its own figures and redraws on the session's `watch` callback, which fires on live events without running the table query.

### src/engine/collections.ts · pending view edits
- refers-to: src/engine/collections.ts :: `viewEdits`, `withEdits`, `SessionOptions.watch`, `SessionOptions.tree`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

A view change is overlaid on every collection reload until the server confirms it (by sequence number), because on a slow link a reload triggered by an unrelated event could otherwise land first and put the old config back for a moment. `tree` and `expanded` pass the sub-items state to the query.

### src/extensions/database/automations.ts and src/extensions/automation · the dialog
- refers-to: src/extensions/database/automations.ts :: `openAutomations`; src/extensions/automation/actions.ts :: `actionEditor`; src/extensions/automation/api.ts :: `automationApi`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The dialog and the action editor load on first use; the action editor is shared with buttons so both offer the same actions. The API client is a thin wrapper over `engine.api.http` in the lazy chunk rather than methods on the engine client, which keeps the up-front script under budget.

### src/extensions/blocks/button.ts and buttonrun.ts · buttons
- refers-to: src/extensions/blocks/button.ts :: `ButtonView`, `buttonRunner`, `newButton`; src/extensions/blocks/buttonrun.ts :: `runButton`, `insert`, `editButton`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The node view is tiny and always loaded; running and editing load `buttonrun.ts` on first press. Confirm runs first, insert and open happen in the editor, and the remaining actions go to `POST /api/buttons/run` in one request. Inserted Markdown goes through the editor's Markdown parser with variables filled, in one transaction.

### src/extensions/database/views/map.ts · fitting
- refers-to: src/extensions/database/views/map.ts :: `mapView`, `fit`, `project`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

The basemap is Web Mercator paths precomputed into `public/maps/world-110m.json` and fetched once. `fit` needs the frame's size; when the view is built before layout it sets `needFit` and the ResizeObserver fits on the first real size. Until then the SVG has no `data-ready` and its layers are hidden, so pins never show at the wrong scale.

### src/extensions/database/views/feed.ts · posts
- refers-to: src/extensions/database/views/feed.ts :: `feedView`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The body excerpt has a fixed collapsed height and the Show more button is absolutely placed inside its wrapper, so measuring whether it is needed (with a ResizeObserver) never moves the post.

### src/ui/page-actions.ts · lazy page dialogs
- refers-to: src/ui/page-actions.ts :: `openShareDialog`, `prefetchPageDialogs`, `pageMenu` ("Save as template")
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The share, publish and history dialogs load on first use and are prefetched at idle from the top bar, so the first click is not slower in practice and the up-front script lost about 5 KB.

### src/ui/templates-dialog.ts · the gallery
- refers-to: src/ui/templates-dialog.ts :: `openTemplates`, `useTemplate`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

One dialog serves the sidebar (new page) and the page view (into a parent). Starters and the workspace's templates come from one request; using one opens the new page.

### src/extensions/database/views/table.ts · sub-items and fitting columns
- refers-to: src/extensions/database/views/table.ts :: `paintRow`, `applyTree`, `autoFit`, `lastGrip`
- kind: warning-context
- logged: v0.9.0 · 2026-10-09

The chevron is prepended to the title cell, so the value span is found by class, not as the first child (painting the first child overwrote the chevron). Open branches live in localStorage per view and are sent with each query; the first-paint seed is skipped in tree mode because the seeded window is in flat order. The resize handle calls `preventDefault` on pointerdown, which suppresses `dblclick`, so a double press is detected by hand: two presses on the same handle within 400 ms.

### src/ui/graph-view.ts · the link graph
- refers-to: src/ui/graph-view.ts :: `openGraph`, `layout`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

The force layout runs a fixed number of ticks before the first draw (fewer above 1,500 nodes) with repulsion limited to neighbouring grid cells, so it settles in one pass instead of animating. Drawing is on a canvas at device pixel ratio; every interaction schedules one frame.

### src/ui/tree.ts · Databases section
- refers-to: src/ui/tree.ts :: `renderDatabases`
- kind: explainer
- logged: v0.9.0 · 2026-10-09

Recomputed only when a page event touches a database page (created, renamed, moved, trashed) and reconciled with `reconcileFlat`, so existing rows are kept and only changed ones are patched. Templates and databases that are themselves rows of another database are left out.

## Phase 10: import, export and API {#p10}

### src/ui/transfer-dialog.ts · import and export
- refers-to: src/ui/transfer-dialog.ts :: `openImport`, `send`, `openExport`, `download`
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

The upload uses XMLHttpRequest for upload progress (fetch has none); the job is then polled every 600 ms. The status area has a fixed three-row grid (bar, line, result row) present from the start, so starting, progress, finishing and the Open buttons never resize or move the dialog; the file list stays as it was until new files are picked. Exports are plain downloads through a temporary anchor, so the browser handles large zips and the session cookie. Both dialogs load on first use from the sidebar, the page menu and workspace settings.

### src/ui/menu.ts · reopening after an item
- refers-to: src/ui/menu.ts :: `menuButton`, the item click handler
- kind: warning-context
- logged: v0.10.0 · 2026-10-09

`menuClosedAt` stops the press that closed a menu from reopening it; choosing an item now clears it, since that close did not come from the anchor.

## Phase 11: offline and German {#p11}

### public/sw.js · offline start
- refers-to: public/sw.js :: `precache`, `refreshShell`, `fromCache`, `navigate`, the message handler
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

Install caches the core assets from `/offline.json` (they come from the HTTP cache, already loaded); `offline-precache` caches the rest and drops assets no longer built. `/assets/*` is cache-first with `ignoreVary` (assets vary on Accept-Encoding). App navigations (`/`, `/p/<id>`, `/library`, `/trash`, `/inbox`) are network-first; on failure the cached `/offline-shell` is returned with `data-route` injected for the requested path, which keeps the first paint still. The shell is cached only when it is a signed-in document; sign-out deletes it and the API cache (`DocStore.clearLocal`). `GET /api/collections/<id>` and `GET /api/rows/<id>` are network-first into `formmd-api`, so a database opened or kept online opens offline with its first window of rows (read-only); a miss on the exact URL falls back to the same path with another query. The worker never claims an open page: claiming mid-load made Chrome discard the modulepreloads as a cross-world mismatch and fetch those chunks twice. "Available offline" also asks the worker to cache a kept database's `?view=` read, because the page that asks may not be controlled yet.

### src/ui/offline.ts and offline-list.ts · Available offline
- refers-to: src/ui/offline.ts :: `startOffline`, `toggleOffline`, `syncDoc`, `refreshKept`; src/ui/offline-list.ts; src/ui/page-actions.ts :: the Available offline entry
- kind: explainer
- logged: v0.11.0 · 2026-10-09

Loaded 2.5 s after start. It registers the worker, refreshes the shell after start and 4 s after tree changes, asks for the full precache after 20 s idle (not with Save-Data) and re-syncs kept pages after 30 s. A kept page and its subpages are opened one by one until the server's step 2 arrives, which writes them to the per-account IndexedDB store. The list of kept roots is per account in localStorage; the menu reads it synchronously, so that part stays in the main chunk.

### src/ui/page-view.ts · first paint without a server body
- refers-to: src/ui/page-view.ts :: `paint` (the pending branch), `data-ready`; src/styles/pages.css :: `:root[data-shell="offline"] .view--page:not([data-ready]) > *`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

The first paint used to be immediate because the server always rendered the body. When it did not (the offline shell), the page painted empty and jumped when the document loaded. Now a first paint whose page is not the server-rendered one waits for the document like a navigation, up to 1.6 s, behind a hidden view.

### src/ui/topbar.ts · tabs offline, and the reserved tab bar
- refers-to: src/ui/topbar.ts :: `tabPage`, `paintTabs`; index.html :: the pre-paint script (`data-tabbar`); src/styles/pages.css :: `:root[data-tabbar="open"] .tabbar`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

`tabPage` fetches a page missing from the tree; it closed the tab on any failure, so offline every tab not yet seeded was closed and the route fell back to home. It now closes only on 404 or 403. The pre-paint script reserves the tab bar from history state or the saved tabs plus the current page, removing a 34 px push on every reload with more than one tab; `paintTabs` clears the attribute.

### src/main.ts and src/ui/status.ts · network errors
- refers-to: src/main.ts :: the `onError` handler; src/ui/status.ts
- kind: explainer
- logged: v0.11.0 · 2026-10-09

An `ApiError` with code `network` no longer raises its own toast; it asks the health check, whose single connection notice (a warning) says saved pages stay open and text edits sync later. The sidebar version keeps its last value while the server is unreachable.

### vite.config.ts · dev proxy Origin
- refers-to: vite.config.ts :: `toBackend`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

The string shorthand proxies with changeOrigin, so the backend saw Host 127.0.0.1:8750 and Origin localhost:5750 and refused every POST as cross-site (setup and sign-in included). Every HTTP proxy entry now rewrites Origin to the backend when one is present, as the sync socket already did.

### public/manifest.webmanifest, src/ui/pull.ts, shell.sync · installed app
- refers-to: public/manifest.webmanifest; index.html :: `.topbar__sync`; src/extensions/shell/index.ts :: `syncNow`, `shell.sync`; src/ui/pull.ts :: `mountPullToRefresh`; src/styles/shell.css :: `.topbar__sync`, `.pull`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

The manifest makes the app installable (standalone, dark background, the SVG mark). An installed window has no reload button, so a Sync button appears through `(display-mode: standalone)` in CSS, decided at first paint so nothing moves; it reconnects the live stream and the sync socket, checks health and reloads the tree. On touch devices in standalone mode, pulling the top of the page down past 72 px runs the same sync; the marker lives in the overlay root and moves by transform only.

### src/ui/admin.ts · the About tab names NodeAgentc, Inc. and links the licence
- refers-to: src/ui/admin.ts :: `aboutTab` (the "This instance" row's meta spans)
- kind: decision
- logged: v0.47.8 · 2026-11-03

Owner request of 2026-11-03: the About of a downloaded app says NodeAgentc, Inc., not nodemode-ai, and lists the licence. The row under the form.md name now reads "Copyright 2026 NodeAgentc, Inc." (still `translate="no"`) with a link after it, "Apache License 2.0", to the LICENSE file on GitHub (`nodemode-dev/form.md/blob/main/LICENSE`), opened in a new tab like the Open-source licences button beside it. The desktop shell's bundle names the publisher and the licence too (see `src-tauri/HASHOUT_LOG.md`).

### src/ui/admin.ts · tunnel, mail accounts, HTTPS, backup and updates
- refers-to: src/ui/admin.ts :: `generalTab` (tunnel status and buttons, `https.domain`, `https.auto`, `net.trust_proxy`), `emailTab` (Gmail and Graph connect), `aboutTab` (backup download, latest version); src/ui/status.ts :: `data-update`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

Tunnel start and stop call `/api/admin/tunnel/*` and paint the returned status in place. Connecting a mail account opens the provider in a new tab after the settings are saved; the redirect address shown is built from the public address. The backup button is a plain download link, owner only. When `/healthz` reports a newer release, About says so and, for owners and admins, the sidebar version turns accent-coloured with the version in its title.

### src/engine/doc/docs.ts · editing kept pages after a cold offline start
- refers-to: src/engine/doc/docs.ts :: `DocSession.attach` (idb `gen`, `write`), `DocSession.opened`, `loaded`; src/extensions/blocks/editor.ts :: `prepare(id, local)`; src/ui/page-view.ts :: `HOLD_LOCAL_MS`
- kind: warning-context
- logged: v0.11.0 · 2026-10-09

Edit rights come from the server's `opened` frame, which never arrives offline, so each session stores `write` (1 or 0; y-indexeddb takes no booleans) beside `gen` and restores it from IndexedDB while not live. A page with stored `gen` but an empty fragment is still ready. The session marks ready as soon as IndexedDB has content, before reading the two keys, so the first paint is not delayed. In the offline shell, the page view waits on `loaded` (IndexedDB finished, content or not) with a 6 s ceiling instead of the 450 ms hold, because the hold used to release a kept page before IndexedDB answered under a slow CPU and showed the loading box, which then collapsed.

### public/sw.js, src/main.ts · file cache and session end
- refers-to: public/sw.js :: `FILES`, `fileRead`; src/main.ts :: `guardSession`; src/engine/doc/docs.ts :: `clearLocal`
- kind: explainer
- logged: v0.11.0 · 2026-10-09

Whole `200` responses for `/files/<id>` are kept network-first, so pictures on kept pages show offline; range responses are not stored. A `401 unauthorized` while in the app deletes the shell, API and file caches before the redirect to sign-in, so an expired session leaves no account data in the worker's caches.

### public/sw.js · view queries kept for offline
- refers-to: public/sw.js :: `QUERY_READS`, `queryKey`, `queryRead`, the fetch handler's POST branch
- kind: rationale
- logged: v0.32.0 · 2026-10-17

Board, gallery, calendar, timeline, map and chart views read through `POST .../query` and `.../chart`, each with its own body (group limits, a month range, aggregates), so a server-side first window like the table's would have had to copy every view's query and drift from it. The worker instead keeps the answer to the view's own request: Cache API entries must be GET requests, so the key is a synthetic GET of the same path with `?q=` and the hex SHA-256 of the body. Searches, later windows (`offset` above 0) and `ids` lookups are not kept, which bounds the entries to roughly one per view and calendar month visited. Answers are network-first and served only when `fetch` throws, and they live in the same `formmd-api` cache that a `401` on session end deletes. The keeper does not open these views itself, so only views opened online in this browser work offline.

### src/ui/offline.ts, public/sw.js, internal/static/offline.go · the keeper warms views
- refers-to: src/ui/offline.ts :: `warmView`, `keep`; public/sw.js :: `queryKey` (the `view` key), `queryRead`, the `/maps/` branch; internal/static/offline.go :: `offline`
- kind: rationale
- logged: v0.33.0 · 2026-10-17

The keeper cannot send the exact body a view would (the calendar's month range, the board's search state), so the worker also stores each answer under `?view=<view_id>` and falls back to it after the exact key. The keeper then asks once per board and gallery view (100 rows, 50 per group, as a grouped answer) and per calendar, timeline and map view (1000 rows, no groups), and builds a chart's request with the chart view's own `chartOf`, loaded by dynamic import so the up-front bundle does not carry it. Feed, dashboard, heatmap and graph views make several requests each and are not warmed. The map draws nothing without `/maps/world-110m.json`, a public file outside `/assets/`, so the manifest lists `.json` files under `/maps/` and the worker serves that path cache-first like the built assets.

### public/sw.js, src/ui/offline.ts · offline views, corrected
- refers-to: public/sw.js :: `SHAPED`, `queryKey`, the `offline-query` message, the `activate` handler; src/ui/offline.ts :: `warmView`, the route watcher in `startOffline`; src/extensions/database/views/dashboard.ts :: `widgetsOf`, `sparkSpecOf`
- kind: rationale
- logged: v0.37.0 · 2026-10-17

v0.32.0 and v0.33.0 were checked with Playwright's offline switch, which does not reach the service worker; the worker kept fetching from the server, so those checks passed whether or not the cache worked. With the server process stopped instead, none of the views opened offline. Two causes: the keeper's warm requests went from the page, which is not controlled by the worker on a first visit (registration, then a page load before activation), so they bypassed the worker and were never stored; and a database opened after the keeper's pass was never kept at all, so its own GET, which online arrives embedded in the page read, was missing offline. The keeper now hands each request to the worker (`offline-query`, the same route as `offline-api`), the worker claims pages on activation, and opening a database online keeps it two seconds later, once per session. The per-view fallback key is limited to plain `/query` bodies: a dashboard's widgets share a `view_id`, and a chart mark's `pick` request shares the `/chart` path, so a view-level fallback there served one widget's numbers to another and a chart's totals as a pick (an empty row list). Dashboard warming uses `widgetsOf` and `sparkSpecOf` from the dashboard module so the keeper sends byte-identical bodies. Offline checks for anything the worker serves must stop the server, not use the browser's offline switch.

### src/main.ts · the row outbox replays on reconnect
- refers-to: src/main.ts (the `live` watcher next to the `online` listener); src/engine/collections.ts :: `replay`, `queued`
- kind: rationale
- logged: v0.38.0 · 2026-10-17

The outbox replayed on the window `online` event and at start, which covers a device losing its network but not the commoner self-hosted case of the server restarting: the browser stays online, no event fires, and queued creates and edits waited for a reload. Probe p31, with the server process stopped and restarted, showed a row added during the outage still missing on the server 25 s after it was back; replaying when the `live` state returns to `live` fixed it. The same probe rechecked, with the server really stopped, what v0.11.0 to v0.26.0 had verified with a browser offline switch: the app starts, a kept page shows its text and picture and accepts typing, the typed text reaches the server once it is back (the sync socket reconnects on its own), and a kept database shows its rows.

### src/engine/collections.ts · the row outbox belongs to one account
- refers-to: src/engine/collections.ts :: `setOwner`, `key`; src/engine/index.ts (the `me` watcher); src/main.ts (`LAST_USER_KEY`); src/engine/doc/docs.ts :: `wipeLocalData`
- kind: rationale
- logged: v0.39.0 · 2026-10-17

The outbox, create and delete queues sat under fixed `localStorage` keys, so changes queued by one account on a shared browser were replayed under the next account's session after a sign-in. Each key now carries the user id; a legacy unsuffixed queue is moved to the first owner set, the one whose session the app starts with. The app also remembers the last user id and, when a different one starts it, deletes the caches and document databases first, because the session guard only clears them on a 401 and a fresh sign-in from the login page never passes through it. The queues are kept, not wiped, so an account that signs back in still sends what it queued. The legacy unsuffixed queues are deleted instead of adopted when the remembered last user differs from the one starting, since they were written by that last user; with no remembered user (the first start after the upgrade) the starting account takes them, the best guess available. `LAST_USER_KEY` is written only after the wipe finishes, so a tab closed mid-wipe wipes again at the next start.

### public/sw.js · view fallback and message origins
- refers-to: public/sw.js :: `queryKey` (`canonical`), `queryRead`, the `offline-api`, `offline-query` and `offline-files` message filters
- kind: rationale
- logged: v0.39.0 · 2026-10-17

The per-view fallback key was overwritten by every plain `/query` answer, so the last calendar month or a sort override seen online became what every other request for that view got offline. Only a canonical body (no range and no sorts, the keeper's own warm request) now writes it; any plain body may still read it. The message handlers resolved page-supplied URLs against the worker's origin but only tested the path, so an absolute URL to another origin with a matching path would be fetched; each filter now requires the worker's own origin.

### src/engine/i18n.ts · own-property lookups
- refers-to: src/engine/i18n.ts :: `resolveLang`, `setLang`
- kind: rationale
- logged: v0.39.0 · 2026-10-17

The language tag comes from a saved preference or the browser; `ALIASES[tag]` and `loaders[next]` on plain objects would return `Object.prototype` members for tags such as `constructor`. `Object.hasOwn` limits both to the listed languages.

### src/ui/session.ts · the offline shell's workspace
- refers-to: src/ui/session.ts :: `mountSession` (`rememberWorkspace(startWs)`)
- kind: bug-context
- logged: v0.11.0 · 2026-10-09

The server renders `/offline-shell` for the workspace in the remembered-workspace cookie. That cookie was only written on a switch, so after a deep link into another workspace the cached shell showed the wrong tree. The workspace the app boots into is now remembered at start.

### src/ui/offline.ts, public/sw.js · row pages and pictures offline
- refers-to: src/ui/offline.ts :: `keep`, `keepRows`, `fileRefs`, `postFiles`, `startOffline` (boot row); public/sw.js :: `API_READS` (`pages/<id>`), `offline-files`
- kind: explainer
- logged: v0.11.1 · 2026-10-09

A row page is not in the tree, so offline it can only be drawn from the cached page detail (`GET /api/pages/<id>`, which the engine's `loadDetail` reads on every page route) and the cached row read (`GET /api/rows/<id>`). Keeping a database caches both for every row in its first window and syncs each row's body into IndexedDB, four at a time. A row page opened from a server-rendered boot never fetches `/api/rows/<id>` (the boot carries it), so the worker is asked to fetch it once at start. After a kept page syncs, every `f:` attribute in its document, its cover and its icon are sent to the worker, which fetches the files it does not hold yet into `formmd-files`.

## Phase 12 · visual data views

### src/extensions/database/views/chartkinds.ts · the eight new kinds
- refers-to: src/extensions/database/views/chartkinds.ts :: `drawExtra`, `layoutCalendar`, `paintCells`, `heatLevel`; chartdraw.ts :: the helper exports
- kind: explainer
- logged: v0.12.0 · 2026-10-09

`drawChart` hands the new kinds to `drawExtra` before anything else, so the original bar, line and donut code is untouched. Everything is keyed SVG on the same six layers, so a live update moves marks. Heat levels run 0 to 5: linear divides by the maximum, quantile cuts the non-zero values at the 20th to 80th percentiles (with few distinct values fewer levels appear). The dot plot places dots by value along a band and steps them up and down until they do not overlap; overflow is placed by a hash of the row id rather than at random, so a redraw does not shuffle them. `layoutCalendar` is shared by the calendar chart kind and the heatmap view.

### src/extensions/database/views/heatmap.ts · fixed heights
- refers-to: src/extensions/database/views/heatmap.ts :: `heatmapView`, `paintBar`; src/styles/viz.css :: `.heatv[data-domain]`
- kind: warning-context
- logged: v0.12.0 · 2026-10-09

The frame height comes from CSS by layout (`data-domain`, set synchronously at mount) and the grid is fitted into it, so the view never grows when data arrives; before the first answer the cells paint at level 0. Ranges move by whole domains and are fetched with a `between` filter on the date property, so a year's request carries only that year.

### src/extensions/database/views/graph.ts and graphsim.ts · the graph
- refers-to: graph.ts :: `build`, `startSim`, `link`, `unlink`, `paintSide`; graphsim.ts :: `charge`, `linkForce`, `clusterForce`
- kind: explainer
- logged: v0.12.0 · 2026-10-09

Rows are fetched in pages of 1,000 up to 2,000 with `no_groups`; relation values become edges deduplicated per unordered pair (two-way relations would otherwise draw twice). The worker runs Barnes-Hut (theta 0.9) with d3-style link strength (one over the smaller degree) and a weak pull to each colour group's centroid, ticking in 14 ms slices and posting positions as transferable arrays; positions survive a rebuild by id. Edits go through `collections.setValue` and are mirrored in `rowVals` and the edge list at once, then the session's live update reloads the graph with a small reheat. Node colours are read from a probe element with `data-color`, converting `color(srgb …)` results for the canvas.

### src/extensions/database/views/dashboard.ts and board.ts · upgrades
- refers-to: dashboard.ts :: `Widget.size`, `Widget.kpi`, `startMove`; kpi.ts :: `drawKpi`; board.ts :: `fetchSummary`, `startEdit`, `layout().limits/collapsed/total/progress`
- kind: explainer
- logged: v0.12.0 · 2026-10-09

Old widgets with `wide` read as size `l`. A KPI asks the chart endpoint twice (the number and a line by the trend period) and shows the last 24 buckets. Board totals and progress come from one chart request each over the board's own grouping (and sub-grouping as series), so they count every row, not just the loaded window. Card editing is a mode: the pencil starts it, a click on a property inside an editing card opens that property's editor instead of the row page, and a press outside the card (but not inside an editor in the overlay root) ends it.

### src/extensions/database/views/dashboard.ts, graph.ts · keyboard and screen readers
- refers-to: dashboard.ts :: `keyMove`, `refocus`, `announce`; graph.ts :: `paintList`, `showNode`, `a11y`; styles/viz.css :: `.graphv__a11y`
- kind: rationale
- logged: v0.36.0 · 2026-10-17

Arrow keys on a widget's grip swap it with its neighbour through the same `save` the menu uses. `reconcile` moves the card with `insertBefore`, and moving a focused node drops focus, so `paint` puts focus back on the moved card's grip; a polite live region says the new position. The graph's canvas cannot be read, so a list of its rows (built with `reconcile`, keyed by row id, after every `build`) sits after it. It is clipped while focus is outside it rather than `hidden`, so screen readers still read it, and appears as a corner panel on `:focus-within`, so a sighted keyboard user never has focus on something invisible. A row's button calls `showNode`, the code the Find box's Enter used, now shared. Five neighbour names are spelled out, then "and N more", to keep each entry short.

## Phase 13 · context for agents

### src/ui/account-agents.ts · client snippets
- refers-to: account-agents.ts :: `snippets`
- kind: explainer
- logged: v0.13.0 · 2026-10-09

The labels are product and file names, so they are not run through `t()`. Codex starts MCP servers as commands, so its snippet runs the binary's `form-md mcp` bridge with `--url` set to this origin (the bridge appends `/mcp`) and a placeholder token, written as TOML that `~/.codex/config.toml` accepts as is. The snippets are built once when the tab renders and never change, so the tab cannot shift.

## Phase 14 · agent harness, commands, languages

### src/ui/agent-dock.ts · the bottom panel
- refers-to: src/ui/agent-dock.ts :: `mountAgentDock`, `TermView`, `buildChat`; src/extensions/harness/index.ts
- kind: explainer
- logged: v0.14.0 · 2026-10-16

Loaded on first use as its own chunk with xterm.js 6 and its fit addon (both MIT). The panel is a fixed sheet at `--z-chrome` with a top grip whose height is kept in localStorage (wrapped in try). Each terminal tab owns one xterm and one WebSocket; panes are created once and toggled with `hidden`, never rebuilt, and fit only while visible. Theme colours are read from the CSS tokens and reapplied when the theme preference changes. The chat renders Markdown through the same `render` and `reconcile` pair the agent pane uses, so a growing reply patches its existing nodes instead of replacing them. Keys: Mod+J panel, Mod+Alt+J Claude Code, Mod+Alt+K chat (Mod+Shift+J stays the built-in agent).

### src/ui/agent-dock.ts · xterm under the CSP, font, first open, restart
- refers-to: src/ui/agent-dock.ts :: `TermView.mount`, `adoptStyle`, `syncSheet`, `monoFamily`, `ready`, `show`, `restart`
- kind: rationale
- logged: v0.31.0 · 2026-10-17

xterm 6's DOM renderer and viewport write cell sizes, theme colours and scrollbar colours into `<style>` elements, which the app's `style-src 'self'` refuses, so terminals drew with the wrong cells since v0.14.0. Rather than loosening the policy or adding the WebGL renderer (which still injects the scrollbar style), each terminal adopts one constructable stylesheet: style elements xterm adds under its pane are detached, watched, and their text copied into the sheet, a CSSOM path the policy does not cover. Their first contents are set synchronously inside `term.open()`, before any observer runs, so each opening still logs about ten refused-style console messages; every later update is silent and nothing is lost. The font list is resolved from `--font-mono` because xterm measures cells on a canvas, where `var()` is not a font, and it measured 10px sans (11px rows, 1.66px letter spacing) instead; the font load runs in parallel with the first `/api/claude` request so the first measure sees the real font. `show()` opens the panel only once a terminal exists, so the first Mod+J no longer shows an empty panel for a round trip. Restart swaps the pane in place and keeps the tab element, where it used to remove the tab and append a new one at the end.

Since v0.39.4 the copied rules are scoped. The sheet is adopted by the whole document, so any `<style>` that appeared under a pane applied page-wide; xterm's own rules happen to name its owner class, but nothing enforced that. `syncSheet` parses the collected text into a scratch sheet and nests each style rule under `.dock__term[data-view="N"]`, a number unique to the view (a restart in place makes a new view for the same terminal id, so the id would not be unique). At-rules such as the cursor-blink `@keyframes` stay top level, where nesting would drop them. Checked in Chrome: a `body` rule injected into a pane no longer reached the body, a `.xterm-rows` rule still applied, all 791 adopted style rules carried the prefix, and the throttled dock pass (CPU 4x, 500 kbps, 400 ms) matched the unchanged build in shifts, removals, timing and screenshots.

### src/ui/agent-dock.ts · terminal colours follow `data-theme`
- refers-to: src/ui/agent-dock.ts :: `mountAgentDock` (the theme observer), `TermView.restyle`, `themeOf`; src/ui/theme.ts
- kind: rationale
- logged: v0.31.1 · 2026-10-17

Terminals re-read their colours when the root's `data-theme` attribute changes, not when `themePref` changes. With "Match the system theme" a system switch changes the resolved theme without touching the preference, so watching the preference left a dark terminal on a light page. The observer callback runs as a microtask before the next paint, so the terminal changes in the same frame as the page; `src/extensions/database/views/graph.ts` watches the same attribute for the same reason.

### src/engine/commands.ts · the catalogue
- refers-to: src/engine/commands.ts :: `Command`, `invoke`, `catalogue`; src/engine/index.ts :: `dispatch` (command.run)
- kind: explainer
- logged: v0.14.0 · 2026-10-16

The command shape follows formvis's: description, a "use when" sentence, typed parameters with enum and range, mutates and risky. `invoke` checks parameters before running, returns `{ ok: true }` when a command returns nothing, and is what agents reach: the harness extension mirrors `catalogue()` to the server 400 ms after any registration change, and a `command.run` event from the server runs `invoke` and posts the result or error back with its call id. Existing commands carry only id, label and group until Phase 15 fills in their metadata.

### src/engine/i18n.ts · 26 languages
- refers-to: src/engine/i18n.ts :: `LANGUAGES`, `resolveLang`; internal/i18n/i18n.go :: `Resolve`
- kind: explainer
- logged: v0.14.0 · 2026-10-16

Catalogue folders are named by BCP 47 tag (`es-MX`, `pt-BR`, `zh-Hant`), and each holds `01.json` to `08.json` (the interface strings in the canonical order) plus `server.json` (mail and notification strings the Go side reads from the same embedded tree). Resolution is exact tag first, then aliases (zh-TW and zh-HK to zh-Hant, zh-CN to zh-Hans, pt to pt-BR, es-419 to es-MX, no and nn to nb), then the base language; Go and TypeScript use the same table. German keeps its older 01 to 10 files and gains 11.json with this release's strings.

### src/canvas/ · removed
- refers-to: src/canvas/engine/geometry.ts, src/canvas/engine/ops.ts (deleted in v0.14.1)
- kind: removed-code
- logged: v0.14.1 · 2026-10-16

A DOM-free vector engine (anchors with handles, per-point corner rounding, shapes and path operations) landed in v0.14.0 as the start of an Illustrator-parity canvas. Your instruction of 2026-10-16: Illustrator parity does not belong in form.md, so the engine is deleted and no canvas page, block or route exists. The code stays reachable in history at commit `2680de4` if a vector surface is ever wanted for another form* product.

## Phase 15 · creative wishlist

### src/ui/page-style.ts · the Style menu
- refers-to: src/ui/page-style.ts :: `effectiveStyle`, `applyStyle`, `openStyleMenu`, `registerStyleCommands`; src/styles/page-style.css
- kind: explainer
- logged: v0.15.0 · 2026-10-16

Attributes go on the html element, not the page view, because the server writes them there for the first frame and the client must agree with it; a default value removes the attribute. Width works through `--doc-w` on `.view--page`, size through `--doc-text`, spacing through line height and `--block-gap`, alignment on paragraphs, list items and quotes only, so tables, code and databases keep their own alignment. The Style entry opens its own menu on the next frame from the page menu's anchor, after the page menu has closed.

### src/extensions/writing · focus mode and counts
- refers-to: src/extensions/writing/index.ts :: `countWords`, `countsFor`, `setup`; src/extensions/blocks/triggers.ts :: `slashAtStartOnly`; index.html (boot script)
- kind: explainer
- logged: v0.15.0 · 2026-10-16

Focus mode is `data-focus` on the html element, restored by the boot script before first paint, and hides chrome with `visibility` so nothing reflows; the app grid closes the sidebar column the same way the collapsed sidebar does. Counts run on the next animation frame after input in the document body or any selection change, never on a timer, and read the ProseMirror document rather than the DOM; `Intl.Segmenter` gives word counts for languages without spaces. The counter is hidden while the terminal panel is open so the two never overlap. The slash rule reads localStorage each time, so the setting applies without reloading the editor.

### src/extensions/blocks/annotate.ts · image annotations
- refers-to: src/extensions/blocks/annotate.ts :: `parseMarks`, `markNodes`, `paintMarks`, `startAnnotating`; nodeviews.ts :: `MediaView.annotate`; engine/doc/schema.ts (image `marks`, data-marks); internal/doc/marks.go :: `marksSVG`
- kind: explainer
- logged: v0.16.0 · 2026-10-16

Marks are stored in the picture's own pixel space (`w`, `h` at the time of the first mark) and drawn in an SVG with that viewBox and `xMidYMid meet`, laid over the image inside the frame, so they scale with any display width and stay put after resizing. Arrow heads are polygons computed from the line, not SVG markers, so there are no ids to collide between images. Each finished shape is one `setNodeMarkup` transaction; the overlay is repainted only when the JSON of the items changes, and the drawing in progress lives in its own nodes until it is committed. Colours are a fixed set of six-digit hex values, checked again by the Go renderer before they reach HTML, and text is escaped on both sides. Freehand strokes over 200 points are thinned by half before saving.

### src/extensions/blocks/align.ts · block alignment
- refers-to: src/extensions/blocks/align.ts :: `setAlign`; engine/doc/schema.ts :: `ALIGNS`, `alignOf`, `alignAttr`; internal/doc/marks.go :: `align`; styles/page-style.css
- kind: explainer
- logged: v0.16.0 · 2026-10-16

Alignment is an attribute on paragraphs and headings only, empty for left so existing documents are unchanged. Its CSS rule sits after the page-style rules with the same specificity, so a block's own alignment wins over the page's. `right` maps to `text-align: end` so right-to-left text behaves.

### src/ui/page-style.ts and src/extensions/writing · custom fonts and typewriter scrolling
- refers-to: page-style.ts :: `syncFonts`, `uploadFont`; writing/index.ts :: `centerCaret`; styles/writing.css; index.html (boot script)
- kind: explainer
- logged: v0.17.0 · 2026-10-16

`syncFonts` adds the workspace's fonts stylesheet as a link only when a page uses a custom font, with a version made from the font ids so a new upload is fetched, and removes the older link once the new one has loaded so nothing unstyles in between. Typewriter scrolling acts only after keystrokes in the document (a pointer press clears the flag), finds the nearest scrolling ancestor and moves it so the caret sits at 45 percent; focus mode adds 55vh of space under the page so the last line can reach that point. `data-typewriter-off` is restored by the boot script like `data-focus`.

### src/extensions/blocks/board.ts · board block
- refers-to: src/extensions/blocks/board.ts :: `BoardView`, `newBoard`, `readBoard`; styles/board.css; site/site.css
- kind: explainer
- logged: v0.18.0 · 2026-10-16

The board is an SVG with a fixed viewBox, so its height is known from the first frame and pictures arriving later never move the page. `sync` keeps one foreignObject per card id and only rebuilds a card when its kind, picture, link or editability changes; a note's text is set in place unless the note has focus, and cards are reordered only when their order differs, so a focused note is never moved. A drag moves the card's attributes directly and commits once on release (the moved card goes last, which brings it to the front); `update` skips syncing while a drag is running. `pointerdown` calls preventDefault, because the block is draggable and the browser's native drag would otherwise cancel the pointer stream after a few pixels; a press that does not move focuses a note's text, and a link card still opens on click. New cards go to the first free spot on a 40-unit grid, or under everything with the board grown to fit. Pictures dropped on the board upload as page attachments and keep their aspect ratio. The public site stylesheet imports `board.css` and `annotate.css`.

### src/ui/offline.ts and public/sw.js · recent pages and kept rows
- refers-to: src/ui/offline.ts :: `keep`, `recentPages`, `refreshKept`, `registerOfflineCommands`; public/sw.js :: `apiRead`
- kind: explainer
- logged: v0.19.0 · 2026-10-16

Keeping a database caches `?view=<id>&rows=1000` for every table and list view (and `?view=&rows=1000` for the default) and syncs the row pages of the first 1000 rows of the first view. Offline, `apiRead` answers a collection read that has no `rows` parameter from the `rows=1000` copy first, then the exact URL, then any variant. `refreshKept` adds the 20 most recent pages from `/api/recent` unless `formmd.offlineRecentOff` is set; the recent list comes from the server, so pages visited on another device are kept too. The `offline.recent` command registers when the service worker starts, so it is absent in browsers without one.

### src/extensions/blocks/handle.ts · phone block toolbar
- refers-to: src/extensions/blocks/handle.ts :: `BlockHandle` (phone bar, `caretBlock`, `moveCaretBlock`, `menu(anchor)`); styles/editor.css (.block-phonebar)
- kind: explainer
- logged: v0.21.0 · 2026-10-16

The hover handle is useless on touch, so at 720px and below a toolbar shows while the editor has focus, chosen purely in CSS (`:has(.ProseMirror-focused)`), so no script toggles it. It sits at `--keyboard-h` from the bottom, the height the visualViewport says the on-screen keyboard covers. Buttons prevent default on pointerdown so the editor keeps focus and the keyboard stays up; each click first points the handle's target at the block holding the cursor. The bar stays while its own menu is open (`:has([aria-expanded="true"])`), because the menu stays anchored to the button. The focused editor gets bottom padding the height of the bar so the last line is never under it.

### src/extensions/blocks/editor.ts · block presence for the agent guard
- refers-to: src/extensions/blocks/editor.ts :: `plugins` (formmd-presence); internal/doc/blocks.go :: `personIn`
- kind: explainer
- logged: v0.21.0 · 2026-10-16

The editor writes the ids of every block around the cursor (outermost first) into its awareness state as `blocks`, only when they change, and clears them on blur; a focus event dispatches an empty transaction so the ids come back. The server reads them to refuse agent replaces and deletes of a block a person is in.

### src/ui/page-style.ts · renaming and removing fonts
- refers-to: src/ui/page-style.ts :: `renameFont`, `removeFont`, `saveFonts`
- kind: explainer
- logged: v0.21.0 · 2026-10-16

The entries show only for admins and only when the page uses an uploaded font, so they always act on a font the person can see. Removing switches this page to Sans and drops the font from the workspace default style before saving the shorter list; other pages that used it fall back to the default face because the generated stylesheet no longer has a rule for it.

### src/engine/collections.ts · offline row outbox
- refers-to: src/engine/collections.ts :: `flushRow`, `queue`, `overlay`, `replay`, `resync`; src/main.ts (onQueued notice, online listener)
- kind: explainer
- logged: v0.22.0 · 2026-10-16

A row update that fails with status 0 (no network) is merged into `formmd.rowOutbox` in localStorage per row id, values last-wins, keeping the oldest time for ordering. `QuerySession.absorb` passes every row through `overlay`, so cached views and offline reloads show the queued values; the outbox is cached in memory after the first read. `replay` runs on the online event, on resync (before views refresh, so a refresh cannot paint old values) and at start when online; it stops at the first network failure and drops an entry the server refuses, reporting it. Only cell and title edits are queued: creating, deleting and moving rows still need the server because they change row ids and order.

### src/extensions/blocks/annotate.ts · picking single marks
- refers-to: src/extensions/blocks/annotate.ts :: `startAnnotating` (bbox, hit, showSel, remove, editText, keys)
- kind: explainer
- logged: v0.23.0 · 2026-10-16

Hit testing uses each mark's bounding box widened by three stroke widths, newest first, which is generous for thin lines and good enough for annotations; a text mark's box is estimated from its length and font size. A drag rewrites the picked mark's points from a copy taken at press time and repaints without writing; the write happens once on release. The Delete and Backspace listener is on the document in the capture phase and stops the event, because the picture sits inside the editor and the editor would otherwise delete the image block. The dashed outline is a separate rect with class `annot__selected`, appended after each repaint and removed when annotating stops.

### src/extensions/database/views/timeline.ts · bar windowing
- refers-to: src/extensions/database/views/timeline.ts :: `rowWindow`, `paint` (shown), scroll listener
- kind: explainer
- logged: v0.23.0 · 2026-10-16

Above 200 rows only bars within 30 rows of the visible area are reconciled into the canvas; `reconcile` keys them by row id, so bars that stay in the window are not touched when it moves. The scroll handler compares the window on an animation frame and repaints only when it changes. The canvas height and dependency paths still use every row.

### src/extensions/database/views/list.ts · loading on scroll
- refers-to: src/extensions/database/views/list.ts :: `autoMore`
- kind: explainer
- logged: v0.24.0 · 2026-10-16

The observer only presses the existing Load more button, so loading has one code path; it watches with a 600 px margin so the next rows usually arrive before the reader reaches the end, and it is disconnected in `destroy`. Inline lists inside pages are left alone so a page with an inline database does not load its rows just by scrolling past it.

### src/engine/collections.ts · offline row deletes
- refers-to: src/engine/collections.ts :: `deleteRows`, `deletes`, `deletedLocally`, `QuerySession.hide`, `apply`, `replay`
- kind: explainer
- logged: v0.25.0 · 2026-10-16

A delete that fails for lack of a network records each row id with its database in `formmd.rowDeletes`, drops any queued edits for those rows, and hides them from every open session (`hide` removes them from slots, groups and lanes and lowers the total). `apply` filters them out of every later result, which covers cached reads after an offline reload. `replay` sends deletes after edits, grouped per database, and refreshes those views.

### src/engine/collections.ts · offline row creates
- refers-to: src/engine/collections.ts :: `createRow`, `creates`, `localRows`, `newRowId`, `localRow`, `QuerySession.insertLocal`, `apply`, `replay`
- kind: explainer
- logged: v0.26.0 · 2026-10-16

`newRowId` encodes 16 random bytes as lowercase base32 without padding, 26 characters, which is what the server's `ids.New` makes. The new row is inserted into open sessions on a zero-delay timer, after the promise has resolved, because views record which row to focus in the promise's `then` and focus it on the next paint. `apply` appends this database's local rows when the result reaches the end of the list, so they appear after an offline reload; offline edits to them go through the normal edit outbox and the overlay. A delete of a row that exists only in `formmd.rowCreates` removes it there instead of queuing a delete.

### src/ui/account.ts · Writing section
- refers-to: src/ui/account.ts :: profileTab (Writing); src/extensions/blocks/triggers.ts :: `SLASH_KEY`
- kind: explainer
- logged: v0.22.0 · 2026-10-16

The toggle reads and writes the same localStorage key the editor reads at each slash, so it applies at once without a reload and matches the editor.slashAtStart command.

### src/engine/commands.ts · mutates defaults to true
- refers-to: src/engine/commands.ts :: `catalogue`; internal/claudecode/module.go (read-only check)
- kind: rationale
- logged: v0.19.0 · 2026-10-16

The catalogue tells the server whether a command changes data, and a read-only MCP credential may run only commands marked as not changing anything. A command that forgets the flag is therefore listed as changing data, so the mistake fails closed. Every command declares the flag explicitly anyway; a command that only changes the view or local preferences of this window says `mutates: false`.

### src/styles/shell.css and editor.css · phone width
- refers-to: src/styles/shell.css (max-width 767px block); src/styles/editor.css :: `.code`
- kind: rationale
- logged: v0.19.0 · 2026-10-16

At phone width the terminal and shortcut buttons are hidden (neither is usable on a touch screen) and the mode button keeps only its icon, its aria-label still naming the mode, so the page title in the top bar keeps room. `.code` is a grid whose implicit column sized to the longest line; `minmax(0, 1fr)` bounds it so `.code__pre` scrolls instead of widening the block.

### src/extensions/database/views/board.ts · per-card bars and rings
- refers-to: src/extensions/database/views/board.ts :: `paintCard`, `isMeter`; src/styles/database.css :: `.card__prop[data-meter]`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

Cards already drew a number property shown as a bar or ring, but only while it had a value, so typing the first value made the card taller. A bar or ring row now stays on the card when empty, marked `data-meter`, with 16px (the ring height) reserved. Existing card nodes are reconciled and the attribute is set in place; nothing is rebuilt.

### src/ui/library-view.ts · the Graph tab
- refers-to: src/ui/library-view.ts :: `VIEWS`, `graphBox`, `syncGraph`; src/ui/graph-view.ts :: `mountGraph`, `openGraph`; src/engine/router.ts :: `LibraryView`, `LIBRARY_VIEWS`; src/styles/pages.css :: `.lib-graph`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

`mountGraph` holds what the dialog did and returns a dispose that disconnects the ResizeObserver and cancels the frame; the dialog and the tab both call it. The tab imports graph-view only when entered, so the start bundle does not grow, and disposes on leaving the tab, the library route or the workspace. `.lib-graph` reserves the canvas height plus its bar before data arrives, so loading does not shift the page.

### src/ui/search.ts and src/ui/admin-ai.ts · Include the web
- refers-to: src/ui/search.ts (answer filter row, sources list); src/ui/admin-ai.ts (Web search for answers); src/engine/client.ts :: `ai.answer`, `ai.answerOptions`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The "Include the web" chip sits in the existing filter row and stays hidden unless `GET /api/ai/answer/options` says the web is on, so instances without a service see nothing new. It is off by default and resets after each question, so the web is chosen per question, never sticky. Web sources render as external links with their URL beside the number. The admin section keeps all fields visible whatever the mode, so changing the mode never moves the form.

### src/extensions/blocks/diagram.ts · Mermaid in dark appearance
- refers-to: src/extensions/blocks/diagram.ts :: `drawDiagram`, `darkAppearance`, `watchAppearance`; src/extensions/blocks/nodeviews.ts :: `CodeView.setLight`, `ensureDark`, `apply`; src/sandbox/main.ts (theme per render); src/styles/editor.css :: `.diagram__img:not([data-tone="dark"])`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

Inverting a neutral drawing turned a diagram's own colours into their opposites. The sandbox renders Mermaid's dark theme on request, re-initialised with the full config each render, and the dark drawing is cached apart from the light one and never stored, so the document and public pages keep the light svg. The new image is decoded off the page and then src, data-tone, width and height are written in one task, so there is no blank or resize; the box keeps a min-block-size while the first dark drawing is pending. The filter still applies to any image not marked dark, which is what published pages show.

### src/extensions/blocks/synced.ts · the nested editor's chrome
- refers-to: src/extensions/blocks/synced.ts :: `SyncedView.bind`; src/extensions/blocks/editor.ts :: `EditorHost.nested`; src/extensions/blocks/context.ts :: `NestedKit`; src/extensions/blocks/cursors.ts; src/extensions/blocks/formatbar.ts :: `detach`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

The nested editor reuses the host's trigger plugin, AI plugins, format bar and upload plugin rather than forks of them. The host builds them through `EditorCtx.nested()` because importing the format bar or triggers into synced.ts closes a cycle (nodeviews, synced, format bar, catalog, board) whose evaluation order left a module undefined at boot. The nested context's `doc()` is the source page's session document, so a block created inside the synced block lands in the document that owns it. `FormatBar.attach` registers its window mouseup listener with an AbortController and `detach` aborts it, so destroyed synced blocks leave no listener behind. There is no block handle inside: the handle is bound to the main editor's wrapper and hover.

### src/ui/tree.ts · long-press drag and the Databases section
- refers-to: src/ui/tree.ts :: `mountTree` pointerdown handler, `splitMode`, `renderRoot`, `renderDatabases`
- kind: rationale
- logged: v0.41.0 · 2026-10-19

Touch keeps native scrolling: a press arms a 450 ms timer that 8 px of movement cancels, and only when it fires does the mouse drag path begin. The non-passive touchmove and the capturing contextmenu listener exist only while a drag is live, so taps and scrolls are unaffected; on Android a long hold on a row now drags instead of opening the browser menu, and the row's own menu button still opens the row menu. In two-sections mode root databases leave Documents for the Databases section, and in one-tree mode the section hides, so no database is listed twice; only a mode change re-renders the two lists.

### src/ui/icons.ts · formlit's icon art
- refers-to: src/ui/icons.ts :: `PATHS`
- kind: rationale
- logged: v0.42.0 · 2026-10-19

The owner wants one icon language across form.md and formlit, so every entry with a formlit counterpart is redrawn from formlit's art under form.md's name and no caller changes. Shapes formlit draws filled carry fill="currentColor" with stroke none; other strokes use the wrapper's 1.75 except the small plus in search, whose look depends on its thinner width. agent, agent-chat, send and ai-chip come from formlit; sparkle is removed (banned), and formlit's wand and burst icons were not copied, so the only star left is the single rating star. Filled icons are heavier than stroked ones; that matches formlit.

### src/ui/agent-dock.ts · the dock as formlit has it
- refers-to: src/ui/agent-dock.ts (header, ask bar, select, TermView.reattach, the chat); src/styles/dock.css; src/engine/keymap.ts :: `KeyContext.only`; src/ui/keyboard.ts (data-own-keys)
- kind: rationale
- logged: v0.42.0 · 2026-10-19

The dock follows formlit's three-row grid (header, stage, ask bar) and its tab and chat proportions in form.md tokens. One ask bar serves the Claude Code tab and the chat, so the chat has no composer of its own. Restart reuses the same xterm and pane: the server's restart keeps the subscription, the client resets the terminal and re-attaches. App shortcuts run in a window capture listener, so a stage handler cannot stop them; a `data-own-keys` allow-list and `KeyContext.only` let the stage pass only the dock toggle. The Chat tab is appended and moved to the end when shown so opening it never shifts tabs on screen; the status text has a minimum width so "Claude is working..." never pushes the meter. Not yet like formlit: the dock overlays the page instead of taking a row of the shell, the client does not yet listen to `/api/claude/chat/events` after a reload, and there is no Claude section in settings.

### src/ui/home-view.ts and index.html · home, topbar and first paint
- refers-to: web/index.html (boot script order, data-home, data-owner, data-dev, home markup); src/ui/home-view.ts; src/main.ts (syncDev, the Claude probe); src/ui/status.ts; src/styles/shell.css, pages.css, doc.css
- kind: rationale
- logged: v0.42.0 · 2026-10-19

The boot JSON and a small inline script now sit before `#app`, so `data-home`, `data-owner` and `data-dev` exist before the first frame; the home's two states are CSS toggled by `data-home`, and the only runtime writes are the recents list children inside reserved rows and the offline notice's hidden flag. Recents load in a lazy chunk at boot and on workspace change, so they can be stale until the next of those. The Claude Code button shows from the owner role at first paint and hides only if the harness probe says it is off. The account switch sets `data-dev` directly as well as storing it, because the storage event reaches other tabs only. The theme boot defaults to auto, so a new browser follows the system from the first frame.

### src/ui/disclosure.ts · dialogs for everyday people
- refers-to: src/ui/disclosure.ts; src/ui/publish-dialog.ts; src/ui/share-dialog.ts; src/ui/account.ts (Advanced); src/ui/admin.ts (Advanced: network); src/ui/auth.ts (Show password)
- kind: rationale
- logged: v0.42.0 · 2026-10-19

Every disclosure is a native details element and only the summary chevron moves, by transform, so opening one never moves what sits above it. The publish dialog stacks its intro and the live address in one grid cell toggled by `data-off`, so publishing changes no height, and its sticky Publish bar covers the body padding so content never shows beneath it. The password toggle wraps the input in a same-size span in the same task as the form mounts, with end padding in CSS, so nothing shifts. The Advanced panels render on first open, which also defers their token and agent fetches.

### src/extensions/database · tables everyday people can find
- refers-to: src/extensions/database/index.ts (createCollection title, focusNew), surface.ts (empty hint, More menu, Rules), props.ts :: `typeEntries`, propedit.ts; src/extensions/blocks/catalog.ts; src/styles/editor.css, database.css
- kind: rationale
- logged: v0.42.0 · 2026-10-19

The empty-table hint is a sibling after the stage, so it appears below content and nothing above moves, and its hidden flag is written only when the state changes. Group, Properties, Layout and Rules share the existing More menu instead of a new button, and panels anchor to it. Toolbar buttons keep a fixed 28px height so labels widen the bar without changing its height. The common nine property types come first and the rest follow "More types" under plain names; type ids are untouched so stored schemas and the API are unchanged.

## Phase 18 · shell {#p18-shell}

### index.html · flat shell and the sidebar in the first frame
- refers-to: web/index.html (body boot script, `#sidebar`, `.topbar__nav`, `act-edited`, `act-presence`, `help-btn`, `view-home`); src/styles/shell.css :: `.sidebar`, `.sheet`, `.sb-item`, `:root[data-route] .sb-item[data-route-link]`
- kind: rationale
- logged: v0.44.0 · 2026-10-20

The main area is full-bleed beside the sidebar: no margin, border, radius or shadow on `.sheet`, and the sidebar carries `--surface` with a 1px end border, so the dotted ground in base.css only shows behind the sign-in card. Every sidebar row (Search, Home, Library, Templates, Import, Trash, Settings, Help) and the header buttons (collapse, Inbox, New) are static markup, so they paint in the first frame and the server localizes their text; scripts only bind them. Home, Library and Trash highlight from the root `data-route` in CSS, so the active row is right before any script runs. The body boot script, which already ran before `#app`, now also sets `data-daypart` (the greeting is three spans toggled by CSS, never a text swap), `data-desktop` from `me.instance.desktop`, and `--sidebar-w` from `formmd.sidebarWidth` when it is within 220 to 480. `status.ts` still binds `live-dot` and `version-text`: the dot sits next to the workspace switcher and the version text is kept for assistive tech and the Help menu. The theme control left the sidebar; theme choice belongs to Settings. The user chip stays on the web for the account menu and Sign out and is hidden by CSS under `data-desktop`.

### src/ui/app.ts · back and forward know where they are
- refers-to: src/ui/app.ts :: `navSpan`, `platformAdapter` pushHistory and replaceHistory, popstate listener
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

The browser does not say whether a back or forward entry exists, so every entry the app writes carries `nav`, its position, and the furthest position is kept in sessionStorage under `formmd.navTop` so forward survives a reload. A push truncates forward history, as the browser does. Position 0 is the first entry this tab wrote, so Back never leaves the app. The popstate listener must update the position before `restoreNav`, because route watchers repaint the buttons. The extra `nav` field is ignored by `isNavState`.

### src/ui/shell-extras.ts · the shell's on-demand chunk
- refers-to: src/ui/shell-extras.ts :: `mountHistory`, `mountResize`, `mountSidebarExtras`, `mountCrumbSiblings`, `mountPageMeta`, `mountHelp`; src/main.ts (dynamic import after `mountTopbar`)
- kind: rationale
- logged: v0.44.0 · 2026-10-20

The up-front budget had about 1 KB left, so everything new in the shell that is not needed for the first frame loads as one chunk right after the top bar mounts: `nav.back` and `nav.forward` (Ctrl or Cmd with [ and ], disabled through `enabled` when `navSpan` says there is nowhere to go), the New menu, the Search shortcut hint, Home and Library row clicks, Settings (`prefs.open` when registered, else `account.open`), the resize handle, the breadcrumb sibling menu, the "Edited" time, presence avatars and the Help button. Until the chunk arrives the buttons are inert and back and forward stay disabled, which changes colour only. Resizing writes `--sidebar-w` on the root once per frame, turns the grid transition off through `data-resizing`, and saves on release; a double click resets, arrows step 16px. The sibling menu opens after 400 ms of hover, never takes focus (the editor keeps the caret) and is built while detached, then anchored. Presence reads the awareness states the server stamps with `user` (id, name, tint, avatar) and skips this window and this user; it waits for the page view to open the doc session, retrying for up to ten seconds.

### src/ui/tree.ts · static rows and dropping on Trash
- refers-to: src/ui/tree.ts :: `inboxRow`, `templatesRow`, `importRow`, `trashRow`, `resolveTarget`, `endDrag`, `autoscroll`, `paintWritable`
- kind: explainer
- logged: v0.44.0 · 2026-10-20

The Inbox, Templates, Import and Trash rows are bound by `data-ref` instead of created, and the sections now run Favorites, tag filter, notes, Shared spaces, Shared with me, the root tree, Databases, Tags. The root tree is labelled Private in a personal workspace and Pages otherwise, because in a shared workspace those pages are visible to members and the label must not claim otherwise. Trash lives in the pinned footer, outside the scrolling nav, so `resolveTarget` checks it before the nav bounds; dropping a tree row there trashes it with the usual undo toast. Autoscroll now runs only while the pointer is inside the nav's own band, so hovering Trash does not scroll the tree.

### src/ui/home-view.ts and src/styles/home.css · Home as a start page
- refers-to: src/ui/home-view.ts :: `mountHome`, `patchCards`, `handFiles`; web/index.html (`view-home` markup); src/styles/home.css; src/styles/doc.css (`data-when`, `.home-offline`)
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

Home is static markup with skeleton cards: six in the one-row Recently visited grid (later rows have zero height and are clipped) and ten in the Templates grid. `patchCards` puts each real card in a skeleton's place and drops the leftovers, so the grids keep their height while data arrives; the category chips row has a reserved height and scrolls sideways instead of wrapping. The template catalogue and previews come from templates-dialog.ts (`loadTemplateCatalog`, `mountTemplatePreview`, `openTemplates`), imported on first need; previews mount when a card nears the viewport. Dropped, chosen or pasted material goes to the existing import dialog: transfer-dialog.ts has no files parameter, so the files are put on its file input through a DataTransfer and a change event, the same path a person picking files takes. The drop area and Templates section are hidden for read-only access, which can move content for viewers once at load.

## Phase 18 · preferences {#p18-prefs}

### index.html · pre-paint appearance
- refers-to: index.html :: inline `<script>` in head; src/engine/prefs.ts :: `PREF_KEYS.look`, `accentTone`; src/ui/theme.ts :: `paintLook`
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

The head script now also reads `formmd.look` (JSON: dark, light, accent, density, contrast, at) and writes `data-dark-theme`, `data-light-theme`, `data-density`, `data-contrast-pref`, `data-contrast="high"` (resolved against `prefers-contrast: more`), `data-accent` (the accent's tone) and the `--accent-pick` custom property through the CSSOM, which the `style-src 'self'` policy allows where a style attribute would be refused. Each block has its own try, so a corrupt look value never skips the sidebar and tab attributes. If the html tag carries `data-look` (the account's appearance as JSON, written by the server) and its `at` is newer than the local one, it wins, including its light, dark or system mode, so another device paints the account's choice from the first frame. The tone formula and the 132 threshold must stay identical to `accentTone` in prefs.ts, and the attribute values must match what `paintLook` writes (always the normalised id, never absent), or the first module run changes an attribute. The meta theme colour is set for light here and refined from `--ground` by theme.ts. The CSP hash is computed from the built file at server start, so editing the script needs no server change.

### src/ui/theme/tokens.css · theme profiles, contrast, accent and density
- refers-to: src/ui/theme/tokens.css :: `[data-dark-theme]`, `[data-light-theme]`, `[data-contrast="high"]`, `[data-accent]`, `[data-density]` rules, `.theme-swatch`
- kind: explainer
- logged: v0.44.0 · 2026-10-20

Profiles keep form.md's token names and only set the colour tokens (ground, sheet, surface, surface-2, border, border-strong, text, text-muted, text-faint; the high contrast ones also hover and active); everything else falls through from the base dark or light block. A dark profile applies only while `data-theme="dark"` and a light one only while light, so following the system keeps working with two separate choices. The palettes are formdeck's theme profiles mapped onto these tokens (sheet halfway between its primary and secondary background, surface its secondary, surface-2 its tertiary); Night and Graphite are formdeck's two brand-named dark profiles renamed, and Sage and Mist are new light ones so the light grid is not sparse. Each profile selector also matches `.theme-swatch[data-dark=id]` or `[data-light=id]`, and the base blocks match every swatch of their scheme, so a preferences swatch paints the real palette from the same values instead of a copy. The contrast and accent rules have three-part selectors and come after the profiles, so they win over a profile's (0,3,0) rules by order. A custom accent derives `--accent`, `--accent-hover`, `--accent-wash`, `--on-accent` and `--focus` with color-mix: lifted toward white in dark, darkened toward black in light, and darkened further when `data-accent="light"` (yellow, orange, green, teal) so white text on it stays readable. Density changes only `--control`, `--row` (which is also the sidebar row height), `--text-nav` and `--topbar-h`.

### src/engine/prefs.ts · the look and the startup choice
- refers-to: src/engine/prefs.ts :: `Look`, `ServerLook`, `DARK_THEMES`, `LIGHT_THEMES`, `ACCENTS`, `normalizeLook`, `normalizeServerLook`, `readLook`, `writeLook`, `accentTone`, `readStartup`, `writeStartup`, `startOnHome`
- kind: explainer
- logged: v0.44.0 · 2026-10-20

`normalizeLook` is the one validator for anything read from storage, the server or another tab: unknown ids fall back to the default dark or light, a bad accent to none, a missing `at` to 0. The theme id lists must match the selectors in tokens.css and the server's pattern (lowercase letters, at most 12). `at` is the time of the last change in milliseconds and decides which copy wins between this browser and the account. `startOnHome(store)` is the hook for the desktop app's "On startup" choice: it is true when the person chose Home, and the shell is expected to skip restoring the last page at boot in that case; "Continue where you left off" is the existing behaviour.

### src/ui/theme.ts · the look store and account sync
- refers-to: src/ui/theme.ts :: `currentLook`, `watchLook`, `setLook`, `mountTheme` (`paintLook`, `paintMeta`, `push`, `adopt`, storage listener)
- kind: rationale
- logged: v0.44.0 · 2026-10-20

The look lives in its own small `State` beside the engine's, because it is a view concern and the preferences chunk reads and writes it without widening `EngineState`. Every change writes `formmd.look`, repaints in place through `setAttr` (an unchanged value writes nothing, so the first run after the head script changes no attribute) and, 800 ms after the last change, saves `appearance` with the mode into the account's prefs, which also covers the sidebar's light, system and dark buttons. A `me` update adopts the account's look when its `at` is newer, sets the mode too, and does not echo it back; when the local copy is newer it is pushed once (`sent` stops a server that does not store the field from causing a loop). A newer look written by another tab is adopted from the storage event. The meta theme colour follows the computed `--ground`, so it matches the profile in use.

### src/ui/preferences.ts · the Preferences pane
- refers-to: src/ui/preferences.ts :: `preferencesTab`, `appearanceGroup`, `languageGroup`, `writingGroup`, `privacyGroup`, `desktopGroup`, `radios`, `seg`, `themeGrid`; src/styles/prefs.css; src/ui/account.ts :: `mountAccount`
- kind: rationale
- logged: v0.44.0 · 2026-10-20

The pane is a tab of the account settings dialog, so it loads in the settings chunk and adds nothing to the start bundle. The layout follows formdeck's Preferences dialog: small uppercase group titles, a fixed label column and the control beside it, a segmented control for each small choice, theme swatches 28px with the name underneath, round accent swatches with a custom colour well. Every control applies at once; there is no Save. Segmented controls, theme grids and accents are radio groups of buttons: one tab stop, arrow keys move and choose, and only `aria-checked` and `tabindex` change, so nothing re-renders. Preset accent swatches get their colour through `style.setProperty`, which the style policy allows. The pane listens to `themePref` and the look, so a command, the sidebar buttons or another device update it while open. "Start week on Monday" writes `monday` when on; turning it off returns to automatic, and saving other fields keeps an existing Sunday or Saturday choice. The Desktop app group shows only when `/api/me` says `instance.desktop`, and its choice is stored on this computer under `formmd.startup`.

### src/ui/account.ts · moved into Preferences
- refers-to: src/ui/account.ts :: `profileTab`, `notificationsTab`, `mountAccount` (former `languageTab`, `REGIONS`)
- kind: removed-code
- logged: v0.44.0 · 2026-10-20

Profile's Appearance section (theme choices and the system font switch) and Writing section (the block menu switch), Notifications' Page views section (show my name in page analytics, now under Privacy) and the whole Language and time tab (language, region, time zone, clock, week start and the reload callout) moved into `src/ui/preferences.ts` with the same API calls and storage keys. The theme radio group became the Appearance segmented control; the week-start select became the Monday switch. The tab order is Profile, Preferences, Notifications, Security, Advanced.

### src/extensions/shell/index.ts and src/extensions/account/index.ts · theme toggle and Preferences commands
- refers-to: src/extensions/shell/index.ts :: `shell.theme.toggle`, `prefs.open`; src/extensions/account/index.ts :: `account.languageTime`; src-tauri/src/menu.rs :: `cmd:prefs.open`, `cmd:shell.theme.toggle`
- kind: explainer
- logged: v0.44.0 · 2026-10-20

`shell.toggleTheme` is renamed `shell.theme.toggle` (still Ctrl/Cmd+Shift+L), the id the desktop menubar already calls, next to `shell.theme.light`, `dark` and `auto`. `prefs.open` opens the account dialog on the Preferences tab and is what the menubar's Settings item runs. `account.languageTime` now opens Preferences because the Language and time tab is gone.

## Phase 18 · finder {#p18-finder}

### src/ui/search.ts · filters, sorts and fixed rows
- refers-to: src/ui/search.ts :: `Filters`, `FinderQuery`, `searchURL`, `runSearch`, `destinations`, `compose`, the In picker; src/styles/search.css (.srch__row, .srch__main, .is-stale, .srch-pick)
- kind: rationale
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

The filter row reads Title only, Created by, Shared space, In, Date, then Sort on the right; the Shared space chip is hidden when the workspace has none, decided before the dialog shows. In opens a small picker with its own field: empty it offers the open page and its parents, then recently visited pages; typed, it filters every page of the workspace by title, and the server keeps sub-pages of the pick. Sorts are Best match and edited or created, newest or oldest first; the oldest-first variants send `dir=asc`. The engine client (`engine/client.ts`, not owned here) does not forward `teamspace` or `dir`, so `runSearch` builds the URL itself only when one of them is set and otherwise keeps using `api.pages.search`; once the client forwards both, `runSearch` can call it unconditionally. Every option row is 48px with title on the first line and path plus snippet on the second, headings are 28px, so results swap in place by key without the list changing height. A request slower than 220 ms dims the rows it is about to replace rather than clearing them. Typing three or more letters of home or settings adds a Go to group above the pages; Settings runs `prefs.open` when that command exists and opens account settings otherwise. Up to three commands follow the pages under Commands. With an empty query only recently visited pages show, timed by when they were visited, not edited.

### src/ui/command-palette.ts · Find a command
- refers-to: src/ui/command-palette.ts :: `Palette`, `openPalette`, `readRecent`, `remember`; src/ui/keyboard.ts (palette.open); src/styles/finder.css (.cpal)
- kind: explainer
- logged: v0.44.0 · 2026-10-20

Ported from formdeck's palette: twelve rows are built once and rewritten in place, every query word must appear in the id, label or group, and ranking gives 4 when the label starts with the first word, 2 when the label holds every word and 1 when the command is enabled, then sorts by label. Disabled commands stay in the list, muted, and Enter ignores them. Commands with required parameters are left out because the palette cannot supply them. With an empty query the last five commands run from the palette (localStorage `formmd.palette.recent`) come first under Recently used; group labels use two of the twelve rows. Shortcuts come from `keymap.chordsFor` so a rebinding shows at once, and `keymap.text` joins Mac glyphs without separators and other platforms with plus signs. Ctrl or Cmd plus Shift plus P opens it from anywhere, the editor included; the module loads on first use.

### src/ui/find-in-page.ts · find and replace in the page
- refers-to: src/ui/find-in-page.ts :: `FindBar`, `findHits`, `openFind`; src/ui/keyboard.ts :: `findReady`, `findWanted`; src/styles/finder.css (.findbar, .find-hit)
- kind: rationale
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

Highlights are a `decorations` prop set once on the page's EditorView with `setProps`, not a plugin added by `state.reconfigure`: reconfiguring rebuilds every plugin view, and the y-prosemirror sync and undo views would be torn down and recreated, which can lose undo history. `setProps` merges with the host's props, so the host's own `setProps` calls and its `updateState` on page switch keep it; the function returns nothing while the bar is closed. Matches are computed per textblock with inline nodes as one placeholder character, so a match never spans a mention or equation, and recomputed whenever the document object changes, which covers collaborators' edits. Replace and Replace all are ordinary transactions (all matches in one, applied from the end), so undo and collaborators see them. The bar is a non-modal layer: Escape closes it through the existing layer binding and selects the current match in the editor. Ctrl or Cmd plus F is taken only when an editor is bound to the open page and focus is not in a text field outside the page, so the browser's find still works everywhere else. Read-only and suggesting pages get Find only.

### src/ui/shortcuts-editor.ts and src/engine/keymap.ts · rebinding
- refers-to: src/ui/shortcuts-sheet.ts :: `mountShortcutsSheet`; src/ui/shortcuts-editor.ts :: `mountShortcutsEditor`; src/engine/keymap.ts :: `setCustom`, `loadCustoms`, `customs`, `chordsFor`, `defaultChords`, `conflicts`, `fromEvent`, `text`; src/ui/keyboard.ts :: `KEYS_STORAGE`
- kind: explainer
- kind: decision
- logged: v0.44.0 · 2026-10-20

The sheet module is now a hook that loads the editor chunk the first time the overlay opens, so the up-front bundle shrank. A custom binding is stored per command and replaces the chords of every binding of that command while keeping each binding's scope, typing rule and condition; a command with no binding gets a global one, active while typing only when the chord has a modifier. Customs live in localStorage `formmd.keys` and are loaded by `mountKeyboard` before any key is handled; they are read lazily, so commands registered later are covered. Recording sets `data-own-keys` on the dialog so no shortcut fires, Backspace clears (an empty list, which hides the defaults), Escape cancels, and a chord equal to the only default removes the custom entry. Conflicts are any two commands sharing a chord in a common scope and are shown under each row; the editor does not refuse them, because the scope order in `handle` already decides which runs. Default chords whose binding condition is false right now (the desktop-only new page shortcut in a browser) are not shown.

### src/ui/keyboard.ts · new shortcuts
- refers-to: src/ui/keyboard.ts :: `registerFinder`
- kind: decision
- logged: v0.44.0 · 2026-10-20

Added: palette.open (Ctrl or Cmd plus Shift plus P, also while typing), page.find (Ctrl or Cmd plus F), page.copyLink (Ctrl or Cmd plus L, view scope, so never in a text field, where the browser's own use is left alone) and Ctrl or Cmd plus N for page.new only when `/api/me` says `instance.desktop`, since browsers keep that key. Ctrl or Cmd plus Shift plus L stays with the shell extension's theme toggle; if another module binds the same chord to a second theme command, the most recent registration runs alone and the shortcuts editor shows the overlap.

## Phase 18 · templates {#p18-templates}

### src/ui/templates-dialog.ts · the gallery
- refers-to: src/ui/templates-dialog.ts :: `openTemplates`, `loadTemplateCatalog`, `useTemplate`; src/styles/templates.css (.tplgal, .tplcard); src/styles/automations.css (old .tplgal and .tplcard rules removed)
- kind: explainer
- kind: decision
- logged: v0.44.0 · 2026-10-20

One 1040 by 80vh dialog with two modes in the same element: browse (left rail with search and categories with live counts, right a card grid) and detail (large preview left, name, description, what is inside, title field and buttons right). The grid is built once when the catalogue arrives; search and category only toggle `hidden` on cards and rewrite count text, and switching modes toggles two containers, so nothing is rebuilt. Search needs every typed word somewhere in the name, description, category or tags, inside the selected category. Workspace templates sit first in All and alone under From this workspace; they have no server preview, so their box shows the page icon. A cached catalogue paints at once and is then refetched, and only workspace cards are patched by id. While detail is open the dialog carries `data-own-keys`, which stops the global Escape binding so the dialog's own handler goes back to the grid; a second Escape closes. Arrow keys move by column count measured from the first row's offsetTop, Up from the first row returns to search, Down or Enter in search reaches the first visible card. `opts.category` accepts a category id or name or `workspace`; `opts.preview` takes a starter id or a workspace template page id.

### src/ui/templates-dialog.ts · mountTemplatePreview
- refers-to: src/ui/templates-dialog.ts :: `mountTemplatePreview`, `loadPreview`, `paintPreview`, `rescale`, `watchSize`; src/styles/templates.css (.tplprev, .tplp)
- kind: explainer
- kind: warning-context
- logged: v0.44.0 · 2026-10-20

The preview is a 720 px page scaled with a CSS transform to the host's width; one shared ResizeObserver rescales and drops hosts that left the document. A sizer element carries the scaled height so `.tplprev--scroll` hosts (the detail pane) scroll the whole page, while cards clip it. The host gets `.tplprev` (sheet background, 16:9 by default) synchronously, before any fetch, so the box never blinks; callers that size the host themselves win over the default aspect ratio. Requests are memoised per id and the resolved previews kept, so a preview already seen paints in the same task with no empty frame. The HTML is the server's escaped preview markup inserted with innerHTML; it never contains scripts, handlers or raw HTML from users because starters are compiled into the server. Gallery cards mount through an IntersectionObserver rooted at the scrolling grid with a 240 px margin.

## Phase 18 · integration {#p18-integration}

### src/engine/index.ts · Home is a place you can stay
- refers-to: src/engine/index.ts :: `landing`, `autoLand`, `bootDesktop`, `openPage`, `navigate`, `restoreNav`, the workspaceId watcher
- kind: explainer
- kind: decision
- logged: v0.44.0 · 2026-10-20

Before v0.44.0 `landing()` sent every arrival on the home route to the last page you had open, so Home was only ever seen in an empty workspace. Now it does that once: at boot when the start route is home, and after a workspace switch (`autoLand`). Any navigation by the person (`openPage`, `navigate`, `restoreNav`) clears it, so clicking Home, the Home menubar item or closing the last tab shows Home and stays there. In the desktop app (`boot.me.instance.desktop`) with Preferences, Desktop app, On startup set to Home (`startOnHome`), boot does not jump at all.

### src/extensions/shell/index.ts · commands the menubar needed
- refers-to: src/extensions/shell/index.ts :: `route.home`, `templates.open`, `transfer.import`; src/extensions/account/index.ts :: `account.signOut` (enabled)
- kind: explainer
- logged: v0.44.0 · 2026-10-20

The desktop menubar (src-tauri/src/menu.rs) calls commands by id; these three had no command before, so they are registered here and lazy-load their dialogs. Sign out is disabled inside the desktop app, where there is no password to sign back in with.

### src/ui/keyboard.ts · the palette and find load early
- refers-to: src/ui/keyboard.ts :: `registerFinder` (idle prefetch)
- kind: explainer
- logged: v0.44.0 · 2026-10-20

The command palette and find-in-page chunks are fetched 1.5 s after start in an idle callback. On first use they otherwise loaded after the shortcut, and the first letters typed went into the page. They stay out of the start budget because they are dynamic imports.

### src/ui/page-actions.ts and tools/bundlecheck · the start budget at 268 KB
- refers-to: src/ui/page-actions.ts (Analytics item); tools/bundlecheck/main.go (budget default)
- kind: decision
- logged: v0.44.0 · 2026-10-20

The interface rebuild (resizable sidebar, back and forward, preferences sync, theme profiles, custom shortcuts) put 266.0 KB gzip up front against a 262 KB budget. The page analytics dialog moved behind a dynamic import (1.8 KB back) and the budget rose to 268 KB, the same way it rose to 262 KB for formlit's icon art in v0.42.0. The next feature that needs start-up code should look at moving `page-actions` (4.6 KB) out of the first load before raising it again.

### src/engine/client.ts and types.ts · search sends the shared space and direction
- refers-to: src/engine/client.ts :: `pages.search`; src/engine/types.ts :: `SearchQuery` (teamspace, dir); src/ui/search.ts :: `runSearch`
- kind: fix
- logged: v0.44.0 · 2026-10-20

The search window first sent requests with a shared-space filter or an oldest-first sort through its own fetch, which skipped the session guard that sends a signed-out window to the sign-in page. The client now carries both parameters and every search goes through it.

### src/styles/home.css · Home fits its column
- refers-to: src/styles/home.css :: `.home`, `.home-sec`, `.home-sec__head`
- kind: fix
- logged: v0.44.0 · 2026-10-20

Grid tracks sized to content let the template chip strip (a flex row that scrolls sideways) widen the whole Home column past the window. `minmax(0, 1fr)` columns on `.home` and `.home-sec` and `min-inline-size: 0` on the section head keep it inside; measured in Chromium at 1440 px, nothing outside the strip's own scroller passes the column edge.

### Independent verification fixes (v0.44.0)
- refers-to: src/engine/pages.ts :: `put`; src/engine/router.ts :: `routePath`; src/engine/index.ts :: `autoLand`; public/sw.js :: `APP_ROUTES`; index.html (Home link); src/ui/home-view.ts :: `chosenName`, `categoryName`, `matches`; src/styles/home.css :: `.home-chips`, `.home-grid--row`; src/ui/keyboard.ts :: `palette.open` (key hold); src/ui/command-palette.ts :: `show(typed)`; src/engine/commands.ts :: `Command.hidden`; src/extensions/account/index.ts :: `account.signOut`; src/ui/shortcuts-editor.ts; src/ui/shell-extras.ts :: resize keys; src/ui/theme.ts :: `still`; src/styles/base.css :: `[data-switching]`; src/styles/search.css :: `.srch__filters > *`; src/styles/shell.css (phone collapse button, touch sizes); src/ui/tree.ts :: `pageCount`; src/ui/page-actions.ts (Rename)
- kind: fix
- logged: v0.44.0 · 2026-10-20

An independent check under 4x CPU and slow network found these; each was re-run after the fix. The page store cached each parent's sorted child list as page objects and only cleared it on a move, so a title typed into a new sub-page reverted to Untitled in the tree on the next re-render of its parent (it predates v0.44.0; `put` now clears the cache on every change). Home has its own address, `/home`: `/` still opens where you left off (the server redirects it to the last page), `/home` stays on Home through a reload and keeps the back history, and the desktop window starts at `/home?start=1` so the client can honour On startup either way. Home's chips compared a category id with the starter's category name and showed nothing; they compare names now, search matches category names, and the chips wrap instead of hiding three of them past an invisible scrollbar (they still scroll sideways on phones). Extra Recently visited cards no longer show as thin bordered strips under the first row. Keys typed in the moment the palette's code loads are held and handed to its input. Commands can be `hidden`; Sign out is hidden in the desktop app from the palette and the shortcuts sheet. The sidebar's keyboard resize steps from the set width, not the animating one. Colour transitions are switched off for two frames when the theme or look changes, so no button lags in the old theme. On phones the search filters keep their full labels, the drawer's collapse button gives way to the workspace name, and tab close, breadcrumbs, the page adders and the tag field reach 44 px. The Pages count leaves out databases when they have their own section. The page menu gains Rename (F2).

## Phase 19 · Home showcase and gallery {#p19-home}

### src/ui/home-view.ts, index.html, src/styles/home.css · Data & charts first
- refers-to: src/ui/home-view.ts :: `paintShowcase`, `makeRich`, `paintRich`, `SHOWCASE`, `FEATURE_SHOWN`, `paintTemplates` (strip without the two showcase categories); index.html :: `home-feat-sec`, `home-ex-sec`; src/styles/home.css :: `.home-feature`, `.home-grid--big`, `.home-grid--ex`, `.hcard__desc`, `.hcard--big .tplprev__head`
- kind: explainer
- kind: decision
- logged: v0.45.0 · 2026-10-20

Owner's request of 2026-10-20: the data visualisation templates are the main thing on Home, followed by at least 13 pre-filled example projects. Home now reads greeting, "Data & charts" (a tinted panel with a heading, one line of explanation and up to six large cards, featured first, about twice the area of a template card), "Example projects" (every project, with preview, description and "{n} pages"), the drop area, Recently visited and the Templates strip, which now lists only the other categories. Large cards hide the preview's title and view tabs and shrink its padding, so the chart itself fills the 16:9 frame; the name sits under it. Both grids ship skeleton cards in index.html (six and fourteen, the planned counts) that `patchCards` replaces in place, so nothing moves when the catalogue arrives; previews still mount lazily through the same IntersectionObserver and the templates-dialog chunk, so Home stays a lazy chunk and the up-front budget is unchanged. Cards open the gallery on that template's preview; See all opens it on the category. Both sections hide for read-only members, like the strip, and hide entirely if their category is empty.

### src/ui/templates-dialog.ts, src/styles/templates.css · gallery for projects
- refers-to: src/ui/templates-dialog.ts :: `StarterSummary.featured`, `StarterSummary.pages`, `TemplatePreview.tree`, `starterMeta`, `fillInside`, `run`, `.tplgal__use`; src/styles/templates.css :: `.tplcard__flag`, `.tplgal__tree`, `.tplgal__counts`, `.tplgal__use[aria-busy]`, `.pv*`, `.tplp-dash`, `.tplp-cal*`, `.tplp-heat*`, `.tplp-map`, `.tplp-diagram`
- kind: explainer
- logged: v0.45.0 · 2026-10-20

Featured starters carry a small "Featured" pill in the card's top corner (positioned over the preview, so it never shifts the grid). A project's meta reads "{n} pages", and its preview pane lists What's inside as an indented tree of every page and database with its icon, first view and row count, under a line of page, database and sample-row counts. Use this template keeps its width while the server builds: the label changes to "Building {n} pages…" with an indeterminate bar along the button's bottom edge (a full bar under reduced motion), the status line says it takes a few seconds, errors go to the status line and the label comes back. The `.pv-*` rules style the server-drawn previews: palette indexes and option colours resolve to `--accent` and `--c-*`, heat levels mix `--heat` into `--heat-0`, so every preview follows light, dark and the theme profiles.

## Phase 19 · chart fixes from the showcase {#p19-charts-client}

### src/extensions/database · rough edges the showcase content exposed
- refers-to: props.ts :: `formatNumber`; propedit.ts (Decimal places, Whole number); views/kpi.ts :: `drawKpi`; views/chartkinds.ts :: `radial`, `gauge`, `dots`; views/chart.ts :: `chartFormat`; views/graph.ts :: `readTheme`, the ResizeObserver and MutationObserver; src/styles/charts.css (data-pal 1 and 9); src/styles/templates.css (data-p 1 and 9); src/sandbox/main.ts :: `PALETTE`, `settings`
- kind: fix
- logged: v0.45.0 · 2026-10-20

Precision -1 (which the server already accepted) means whole numbers; the editor offers Whole number. With the default precision, percents show one decimal and money its currency's standard decimals instead of up to eight. A KPI value and a gauge's centre value shrink to fit beside the change badge and inside the arc. The radial centre shows the measure's own aggregate (average, median, min, max or sum) and rings scale to the chart's target when one is set. A scatter (dots) whose values all sit well above zero starts its axis just below the smallest value. Chart labels use the number format of formula and rollup properties when one is set. The graph view read its colours while still detached from the page (as happens when it opens from a tab), so every option colour resolved to an empty string and nodes drew black; it now reads them once it is attached, drops empty colours, re-reads them when the theme profile, accent or contrast changes, and takes the label halo colour from what is actually behind the canvas. Series palette slot 1 moved from violet to blue (violet to slot 9) because the default accent is violet and the first two series looked alike; the server previews use the same order. The diagram sandbox passes the app's palette to pie slices and XY charts, which were pale grey in the neutral theme.

## Phase 19 · independent check fixes {#p19-verify-client}

### src/extensions/database and src/ui · what the throttled check found
- refers-to: props.ts :: `formatCalc`, `formatNumber`; views/table.ts (footer label and value parts); views/board.ts (column total); views/dashboard.ts (number widgets); views/chartdraw.ts (donut and gauge centre fitting, label collisions, legend wrapping, `data-fs`); views/chartkinds.ts and views/chart.ts (`chartFormat` through `formatCalc`, one tick format per axis, short date ticks); views/graph.ts (source colours, grey tones, label placement); views/timeline.ts (first scroll, `tl__bar--out`); ui/tree.ts (`formmd:expand`); ui/templates-dialog.ts and ui/home-view.ts with engine/format.ts :: `searchFold`, `searchHit`; styles/charts.css, viz.css (`.graphv`), database.css
- kind: fix
- logged: v0.45.0 · 2026-10-20

An independent run under 4x CPU and slow network over five example projects and six featured templates (196 views) found these; each was re-checked after the fix. Calcs have their own formatter, `formatCalc(n, fn, p)`: percent calcs come from the server as fractions and show as 64%, counts as whole numbers, averages and medians to at most two decimals, anything else in the property's format and precision; footers split label and value so only the label is ever shortened. Plain number cells stay ungrouped so years read 2024. Chart centre values (donut, radial, gauge) are fitted to the hole and turn compact before they would be cut; every tick on an axis shares one compact format worked out per property; bar labels that collide go compact, then the smaller of a pair is hidden; legends wrap and step down through `data-fs` (the security policy refuses inline styles); week and day ticks drop the year when it is the current one. Grey options draw as a mid slate in charts and a mid grey in graphs. Graph rows from other databases are filled with a tone per source database, chosen away from the hues in use and named in the legend; labels are placed in priority order around their node and skipped when they would collide (they show on hover); `automations.css` rules for the link graph dialog no longer squash the canvas. A timeline opens on all its dated items when they fit, otherwise on today; a bar too short for its title carries it just after the bar. A ring or bar meter with no colour of its own uses the accent. After Use this template on a project, `formmd:expand` marks the new page expanded before it opens, so its sub-pages show in the tree. Template search folds accents and matches words from their start ("map" no longer finds heatmap, "cafe" finds café). On phones the template detail keeps its preview in view when focus moves to Use this template.

## App icon in the family construction {#app-icon-family}

### public/favicon.svg and the app icon · the owner's #F edit, cleaned up
- refers-to: web/public/favicon.svg; assets/form-md_icon.png, form-md_icon_macos.png, form-md_logo.svg; src-tauri/icons/*; src-tauri/splash/icon.png; assets/icon_src/
- kind: rationale
- logged: v0.45.1 · 2026-10-20

The icon is the owner's own edited mockup (assets/icon_src/form-md_edit_source.png), not a redraw: two vector redraws of it changed the artwork and were rejected. The tile was upscaled 4x with EDSR, lightly denoised and sharpened, the soft raster pointer and tag were inpainted out and replaced with crisp vector ones at the same spots (the send-shaped pointer, and the dark ".MD" tag with a white outline the owner preferred), and the tile edge was rebuilt as a clean antialiased mask. Every size is a resize of that 1024 image; the macOS .icns uses it as an 824 px tile inside a 1024 canvas with a 100 px margin and the family drop shadow. favicon.svg and the README logo wrap a PNG of it, so they match the app icon exactly (the favicon is 48 KB, cached after the first load; at 16 px the pointer and tag fall below a pixel and the # carries it). assets/icon_src/README.txt has the steps. The owner's branch `feat/app-icon-redesign` (six commits on v0.45.0) arrived as a bundle; its files were copied in by hand rather than merged, with the same bytes.

### The icon's edge · no light rim
- refers-to: assets/icon_src/make_icons.py; every icon file above
- kind: fix
- logged: v0.45.2 · 2026-10-20

The owner saw a white outer edge once the icon sat on a dark background: the v0.45.1 cut-out mask followed the mockup's light page, so the antialiased edge carried its grey all round and the lower right kept a crescent of its drop shadow (about 10,000 light pixels in the 1024 source ring, up to 236 grey). `make_icons.py` rebuilds every file from art1024.png with a superellipse cut fitted 2 px inside the dark tile, supersampled 4x, transparent pixels filled with the tile's edge colour, and premultiplied downscaling; a ring check over every output (PNGs, each .ico and .icns entry, the favicon and README logo) finds no edge pixel lighter than 60 when shown over black. The artwork inside the tile is unchanged (wrong for the tag: see the next entry).

### The icon's tag · the approved white .MD back
- refers-to: assets/icon_src/make_icons.py :: `cut_tile`, `APPROVED`; assets/icon_src/approved1024.png
- kind: fix
- logged: v0.45.3 · 2026-10-20

v0.45.2 rebuilt the icons from art1024.png alone, which is the stage before the final touch-up and still carries the mockup's first tag (a white pill with dark ".MD"), so the owner's chosen tag (white ".MD" in a white outline on the tile) was lost. The owner sent back the approved full, macOS and logo files (byte-identical to v0.45.1); the full icon is kept as `approved1024.png` and `cut_tile` takes every pixel it holds opaque, eroded 4 px from its old edge, exactly, with art1024.png only for the outer pixels the new superellipse cut reaches. Checked: the 953,276 inside pixels of the new 1024 icon equal the approved file with no difference, the tag and pointer included, and the edge check over every file still finds no light pixel.

### Home · the Templates side panel and a left-aligned page
- refers-to: index.html :: `.home__main`, `#home-side`, `home-side-toggle`, `home-side-close`; src/ui/home-view.ts :: `setSide`, `SIDE_KEY`; src/styles/home.css :: `.home`, `.home__main`, `.home-side*`, `.home-chips`
- kind: rationale
- logged: v0.46.0 · 2026-10-21

The owner asked for Home itself (Start from your material, Recently visited, Templates) to be the first thing seen, with Data & charts moved into a templates side panel and Example projects shown below Home's templates as well as in the gallery. Home is now a two-column grid: `.home__main` on the left and the `aside.home-side` (360 px, sticky, its own scroll) on the right; under 1080 px of view width (a container query on `.view--home`) the panel drops below the main column. The page sits at the left edge of the view (`margin-inline: 0`, up to 1600 px) instead of a centred 1120 px column, so the title and lead line up with the page and not with a centred box. The panel opens by default; the head's Templates button and the panel's close button toggle `data-home-side="closed"` on the root and keep the choice in `localStorage` `formmd.homeSide`; the boot script in index.html sets the attribute before first paint so a closed panel never flashes open. The panel and its button hide with the other template sections for read-only members. All labels reuse strings already translated (Templates, Close, See all), so no locale file changed.

The template chips sat between the title and the search and wrapped to as many rows as the width allowed once the catalogue arrived, which moved the grid below (CLS 0.013 under 4x CPU and a slow network in the narrower column). They now take their own full row under the title and search, never wrap (`flex-wrap: nowrap`, horizontal scroll with the scrollbar hidden), so the 28 px row is reserved from the first paint and the shift is gone (CLS 0).

### Dropdowns · items shown without scrolling
- refers-to: src/ui/floating.ts :: `computePlacement`; src/styles/panels.css :: `.menu`; src/styles/pages.css :: `.popover`; src/styles/editor.css :: `.listbox`; src/styles/database.css :: `.opt-editor__list`; src/styles/viz.css :: `.picklist__list`; src/styles/search.css :: `.srch-pick__list`
- kind: fix
- logged: v0.46.0 · 2026-10-21

Menus, popovers and pickers had fixed caps (300 to 520 px) and scrolled long lists. On the owner's request they now grow to the window: menus, popovers and listboxes up to the viewport less 16 px, lists inside a popover up to the viewport less 56 px. `computePlacement` clamped only the cross axis, so a tall menu that fitted neither below nor above ran off the screen; it now clamps both axes, letting a very tall menu cover its anchor rather than leave the window. A list longer than the whole window still scrolls, with the scrollbar hidden.

### Scrollbars · hidden everywhere, scrolling kept
- refers-to: src/styles/base.css :: `*`, `*::-webkit-scrollbar`
- kind: rationale
- logged: v0.46.0 · 2026-10-21

The owner wants every scrollbar in the app hidden with no exceptions while wheel, trackpad, keyboard and touch scrolling keep working. The reset sets `scrollbar-width: none` on every element and hides `::-webkit-scrollbar` (WebKit in the macOS app, Chromium), both `!important` so the older per-panel `scrollbar-width: thin` and `scrollbar-color` rules no longer show a bar. Those rules are left in place; they are inert now and can be removed when their files are next touched.

### Blocks · the mirrored block's own name
- refers-to: src/extensions/blocks/catalog.ts :: the block entry; src/extensions/blocks/handle.ts :: Turn into a mirrored block, its error toast; src/extensions/blocks/synced.ts :: label, menu, notice; internal/doc/synced.go :: the published-page notice; src/i18n/*/01.json
- kind: rationale
- logged: v0.46.2 · 2026-10-23

The family IP plan approved by the owner on 2026-10-23 renamed the block from another product's feature name to Mirrored block. Labels only: the node type, the `synced` files and classes, the `s:<key>` roots and every stored document are unchanged, and the generic verbs (Copy and sync, Unsync, Unsync all) stay. The seven English keys were renamed in place in all 25 tables with new translations built on each language's word for mirrored, because the old ones followed the other product's localized name.


## v0.47.0 · response-received trigger

- logged: v0.47.0 · 2026-10-23

The automation editor (`extensions/database/automations.ts`) lists **When a response is received** as its own trigger beside **When a page is added**. It shows the condition field (the condition is judged on the submitted answers) and a checkbox, **Also when a page is added by hand**, which sets `trigger.manual`. Both labels are in all 25 locale files (`i18n/*/01.json`). Types: `AutomationTriggerKind` gains `response_received`, `AutomationTrigger` gains `manual`.

## v0.47.1 · by nodemode.ai in About

- logged: v0.47.1 · 2026-10-24

Owner decision of 2026-10-23 for the form family: an app with an About box carries "by nodemode.ai" there. form.md's is the About tab of Admin settings (`ui/admin.ts`, `aboutTab`), so the credit is a third `row__meta` line under the form.md title and its version, static and marked `translate="no"`, with no catalog key since it is the same in every language. Checked in Chromium at 4x CPU and a slow network against a fresh instance: the tab opens with the line in place, CLS 0, no page error.

## v0.47.2 · zero npm audit findings

- refers-to: package.json :: `dependencies.markdown-it`; package-lock.json :: `node_modules/dompurify` (both written by npm, not by hand)
- logged: v0.47.2 · 2026-10-25

Family rule from `FAMILY_DEV_PLAN.md` v0.4.x Phase 2b: every frontend installs with zero `npm audit` findings. This tree had two, and both reach the shipped bundle. DOMPurify 3.4.16 (critical: a SAFE_FOR_TEMPLATES bypass in shadow-root output, and IN_PLACE hooks leaving handlers armed) comes in through Mermaid 11.17.2, whose range `^3.4.12` already allows 3.4.17, so `npm update dompurify` moved the lock with no change to `package.json` and no new override. markdown-it 15.0.2 (high: quadratic-time inline HTML and multi-line link reference definitions) is pinned directly and moved to 15.0.3. Family ledger FB-001 and FB-002. After: `npm audit` 0, `npm run typecheck` clean, `vite build` clean, and a Node render of headings, emphasis, inline HTML, a reference link and a fenced block gave the same HTML as before, with the two pathological inputs rendering in 30 ms and 4 ms. Mermaid diagrams were not drawn in a browser for this change.

## src/extensions/formext · Form extensions host (API 1) {#src-extensions-formext}

- refers-to: src/extensions/formext/index.ts :: `setup`, `consent`, `openFiles`, `saveFile`, `theme`; src/extensions/formext/docops.ts :: `DOC_OPS`, `applyOps`, `readDocument`, `selectionOf`, `registerDocCommands`; src/extensions/formext/host-bridge.ts (vendored kit file, unchanged); src/extensions/blocks/editor.ts :: `onUpdate`, the `formmd-updates` plugin; src/main.ts :: `register(formext)`; index.html :: `sb-extensions`; src/styles/extensions.css; src/ui/icons.ts :: `puzzle`
- kind: feature
- logged: v0.50.0 · 2026-11-07

The window side of the Form Extension Contract. `host-bridge.ts` is the kit's `host/host-bridge.ts` copied unchanged (Apache-2.0, nodemode; NOTICES row), re-copied after the 07:47 kit update (headless idle clock, `open`, `onRequest`); everything form.md-specific wraps it. Consent is asked before any frame exists: `openPanel` awaits `ensureConsent` before it builds the tab or the dialog (the same order as the kit's `open`), and `runCommand` asks before its hidden frame. Not Now is not stored, so the row stays Needs Permission and the next Open asks again. The folder name keeps `extensions/` meaning the client's own modules: `formext` is one more built-in module registered in `main.ts`.

Document API (the contract's `document.*` and `app.*` for form.md, written up in `docs/EXTENSIONS.md`): `readDocument` snapshots the page in the editor (page, writable, mode, top-level blocks with id, type, text, heading level, code language, to-do ticks, Markdown through `MarkdownWriter`, the selection as block id plus offsets in the block's text, and the outline). Edits go through new `doc.*` commands in the catalogue (insertMarkdown, insertText, replaceBlock, setBlockText, deleteBlock, moveBlock, replaceText, markText, select, plus undo and redo), because the existing `editor.*` commands need the editor focused and an extension frame has the focus. `applyOps` checks every op first, builds all of them into one ProseMirror transaction, and dispatches once between two `undoManager.stopCapturing()` calls: the sync plugin turns one dispatch into one Yjs transaction, so the whole call is one undo step that never merges with the person's typing. Any failing op throws before dispatch, so nothing is half applied. Inserted blocks get ids up front (`withIds`) so the result can name them. A blank page (one empty paragraph) is replaced rather than appended to. Writes are refused unless the editor is in edit mode with edit rights (not suggesting, not viewing). The `doc.*` commands are hidden from Find a Command, since they need arguments, but they are in the catalogue mirrored to the server, so MCP `window_command_run` and `form-md cli run` can use them too.

`app.run` runs any catalogue command except risky ones and the `extensions.*` / `ext.*` ones (no recursion through an extension). `net.fetch` is not wired (the window has no outbound network of its own), so the bridge answers -32003. `files.open` is a file input with the `cancel` event for -32002; `files.save` is a download.

UI: the Extensions item sits in the sidebar foot in `index.html`, so it is in final layout before first paint; its menu (`menuButton`, opening upward) is built when opened from the current list. The Extensions panel is a right-side pane with the agent pane's classes (`apane xpane`) and a tab strip: the list first, then one tab per open dock panel (`Name: Panel`, retitled by `ui.setTitle`). Rows are keyed by id with a signature of the record and its consent state; a reload replaces only rows whose signature changed and reorders by moving nodes, so unchanged rows and open panels stay. An extension whose version, state, entry or panels changed has its frames disposed and tabs closed; its contributed commands (`ext.<id>.<command>`, group Extensions, label `Name: Title`) are re-registered only when its name, version or commands changed. Dialog panels use `simpleDialog`; consent uses `simpleDialog` with the kit's permission words and Not Now / Allow. Toasts carry `Name: message`.

Polling: `GET /api/extensions/stamp` every 2 s while `document.hasFocus()` (true while an extension frame has focus) and on window focus; a changed stamp fetches the list. Reload Extensions fetches it always. Theme: a `MutationObserver` on `<html>` theme attributes and style sends `ext.theme` with `--bg` from `--ground`, `--panel` from `--sheet`, `--muted` from `--text-muted` and the rest by name. Events: `editor.ts` gained `onUpdate` (a plugin view that calls listeners on every view update); `document.changed` is sent 250 ms after the last content change and on `onShown` (`reason: "opened"`), `selection.changed` 150 ms after the selection settles.

Not done: translations of the new strings (they fall back to English); per-command items in the desktop's native menu (see src-tauri/HASHOUT_LOG.md).

Integration pass: panels and dialog panels open with the kit's `open()`, which awaits consent before the frame exists (a second check after the await stops a double click making two tabs). `doc.insertText` with `at: cursor` and text without a blank line now goes inline at the selection in its text block, unmarked, replacing selected text; before, it always became a new paragraph after the cursor's block, which put an extension's inline citation on a line of its own. Text with a blank line, or any other `at`, still becomes paragraphs. `files.save` has no save dialog in a browser, so, as the contract's fallback says, it confirms the name in form.md's own dialog first (Cancel is -32002) and then downloads into the downloads folder.

## src/ui/demos.ts · the three demos inside the window {#src-ui-demos-ts}

- refers-to: src/ui/demos.ts :: `DEMOS`, `openDemo`, `mountDemos`, `insideDemo`; src/ui/shell-extras.ts :: `mountHelp`, `mountShellExtras`; src/ui/menu.ts :: `MenuEntry.command` (`data-menu-command`); index.html :: `home-demos-sec`, `home-demos-grid`; src/styles/demos.css; vite.config.ts :: `demoBundles`; ../internal/static/static.go :: `demoCSP`; ../src-tauri/src/menu.rs :: Help; src/i18n/*/29.json; tests/window/test_window.py :: `test_every_demo_opens_in_the_window_from_home_and_help`
- kind: feature
- logged: v0.51.0 · 2026-11-09

Owner rule for the Form family: every app opens all of its demos from inside the app. form.md has three: `demo/` (editor and databases), `demos/views` (database views) and `demos/publish` (writing and publishing). Each one already is the real client (`demos/publish` boots the whole window through `createEngine`; `demos/views` mounts the real `mountDatabase`; `demo/` mounts the real editor and cell painter) run against an in-browser stand-in for the Go server, seeded by the demo's own `seed`/`content` code. So the in-app demo reuses that code as it is, by opening the committed demo build itself inside the window, rather than re-creating its pages in the person's workspace: the documents of form.md live on the server and are saved as they are typed, so a demo copied into the workspace would add pages the person never asked for, and the views demo's relations, rollups, formulas and eight views and the publish demo's comment threads, page history, teammates and publish settings cannot come through the importer. Opening the build gives exactly the browser demo, and it never reads or writes the person's pages.

Build: `demoBundles` emits `demo/index.html`, `demo/assets/**`, `demos/views/...` and `demos/publish/...` from the repository into `dist/` at the same relative paths, so the links between the three demos keep working and the Go binary (and the desktop app, which runs it) embeds them; in dev the same files are served by a middleware. The committed demo builds stay the single source; nothing is copied into the tree, and only the media those builds already load ship (credited in each demo's `CREDITS.md`; the NOTICES rows say they are now in the binary). About 12.7 MB of the 23 MB `dist/`.

Isolation: the frame is `sandbox="allow-scripts allow-downloads"` (no `allow-same-origin`), and the server sends `/demo/*` and `/demos/*` with `demoCSP`, which carries the same `sandbox` directive, `connect-src` unset under `default-src 'none'`, `frame-ancestors 'self'` and `X-Frame-Options: SAMEORIGIN` instead of the global `DENY`. The demo document has an opaque origin: it cannot read the session cookie, call `/api`, or touch the window's localStorage. Its own theme and sidebar writes are already wrapped in try/catch, so they fail quietly and it opens dark. `'unsafe-inline'` for scripts is allowed only for these sandboxed documents, for the demos' theme boot script.

UI: Home's Demos section is static markup in `index.html` before Example projects, three `hcard hcard--ex` buttons with a cover `img` inside the 16:9 `.hcard__preview` (width and height set, `loading="lazy"`), so nothing moves when the pictures arrive. The server's `localize` translates its text from the catalogs like the rest of the shell. `openDemo` builds a full-window stage (`.demo-stage`, `--z-overlay`) with a bar (a Demo badge, the title, a line saying nothing reaches the person's pages, and Close demo) over the frame, registered with `openLayer` as modal, so the app behind is inert, Escape closes it while focus is outside the frame, and focus returns. One stage at a time. `mountDemos` registers `demo.editor`, `demo.views` and `demo.publish` (group Demos, not mutating) so Find a Command, the window command catalogue (MCP `window_command_run`, `form-md cli run`) and the native Help menu (`cmd:demo.*` through `__formmdRun`) all open them; the in-window Help menu lists them under a Demos heading. Menu items now carry `data-menu-command` for tests (not `data-command`, which the shell routes globally).

Inside a demo: `demos/publish` builds from `index.html` and runs `mountShellExtras`, so its rebuilt bundle carries the Demos section and Help items too. `insideDemo()` (file:// or a path under `/demo/` or `/demos/`) hides the section and registers no demo commands there, so a demo never opens a demo.

Checked: the type check, the build, the Go build, the three demo builds, and in Chromium against a fresh server every demo opened from Home and from the Help menu (screenshots compared with each demo page opened on its own) and closed again; the window smoke test gained one test that does the same.

## v0.48.0 · header alignment

- refers-to: src/ui/page-style.ts :: `OPTIONS` (header), `DEFAULTS`, `applyStyle`, `openStyleMenu`, `page.style` command; src/engine/types.ts :: `PageStyle.header`; src/styles/page-style.css (header rules)
- logged: v0.48.0 · 2026-11-03

On a database page the header used to sit in the centred document column (720 px) while the views below run the full width less `--space-10` each side, so the title looked centred over a left-anchored board. The header now breaks out exactly the way `.page-db` does (`--head-w: max(100%, calc(100cqi - 2 * var(--space-10)))` with the same start margin), so on the default, left, the icon and title line up with the first view tab. On document pages the header stays in the document column, so it keeps lining up with the text below it. Header alignment, Centred or Right, in the page style menu aligns the header's contents inside that band: grid items centred or at the end, `text-align` inherited by the title and description textareas (Chrome's form-control styles otherwise keep them at the start), the adders and tags row justified, the icon's and adders' negative optical margins moved to the matching side, and the tag input sized to its placeholder (`field-sizing: content`) so "Add a tag" is not pushed off centre by a 120 px box. `DEFAULTS` replaces the inline `sans`/`start` checks in `applyStyle` and the menu. `data-kind` and `data-style-header` are both set in the same synchronous paint in page-view.ts, before the header is visible.

## v0.52.1 · a cached page is ready only once its write flag is known {#doc-ready-write}

- refers-to: src/engine/doc/docs.ts :: `DocSession.attach` (the IndexedDB `whenSynced` branch), `markReady`; src/ui/mode-switch.ts :: `mountModeSwitch`; src/extensions/blocks/editor.ts :: `canEdit`
- kind: fix
- logged: v0.52.1 · 2026-11-09

On a reload of a page this browser had cached, `attach` called `markReady` as soon as the IndexedDB copy had content and only then read the cached `write` flag in a second lookup. In between, the session was ready but not writable, so `canEdit` was false while `canSuggest` was true: the mode button showed Viewing (92 px) and the editor was read-only, then both turned to Editing (85 px) a few milliseconds later, a visible relabel and a layout shift. Chromium caught it in 6 of 8 reloads in one browser session. `markReady` now waits for the `gen` and `write` reads, which are the same two IndexedDB gets, so the first ready already carries the cached flag; 0 of 8 reloads after. A first load with no cache is unchanged (the server's `opened` sets `write` before sync step 2 marks ready).

## v0.53.0 · the view tab strip stays inside the database {#p24-tab-overflow}

- refers-to: src/extensions/database/taboverflow.ts :: `tabOverflow`; src/extensions/database/surface.ts :: `paintTabs`, the `db__views` wrapper; src/styles/database.css :: `.db__bar`, `.db__views`, `.db__tabs[data-edge]`, `.db__tab--more`
- kind: fix
- logged: v0.53.0 · 2026-11-13

Owner request of 2026-11-13: on a database with 14 to 15 view tabs, the tabs (about 1,550 px) pushed the database wider than its column. `.db__head` is a grid and `.db__bar` was a grid item with the default `min-inline-size: auto`, so the bar's min-content width, which is the whole row of nowrap tabs, became the track's minimum and the scroll container inside it never got narrower than its content. `.db__bar` now has `min-inline-size: 0`, and the tabs sit in `.db__views` with the overflow button and the add-view button, both `flex: none`, so the add button no longer scrolls away with the tabs.

The strip scrolls with its scrollbar hidden, as every scrollbar in the window is (v0.46.0), so a tab past the edge needs another way in. There was no existing overflow pattern in the window to follow; menus are, so the button after the strip (shown only while the strip overflows, with the number of views not fully in sight and a chevron) opens a menu of exactly those views, and picking one switches to it. The active tab is scrolled into sight whenever it changes and after every resize. A soft edge (a `mask-image` gradient the width of `--space-6`) shows on the side or sides that have more tabs, from `data-edge`, kept current on scroll in one animation frame. Arrow keys still move between tabs and focus scrolls the strip.

Zero flash: the overflow test runs synchronously after `paintTabs` and in a `ResizeObserver`, whose callbacks run after layout and before paint, so the button is shown or hidden in the frame the tabs first appear. The test hides the button, measures `scrollWidth` against `clientWidth`, then shows it, so it never flips because of its own width.

## v0.53.0 · date range on database views {#p24-date-range}

- refers-to: src/extensions/database/daterange.ts :: `dateProps`, `readRange`, `writeRange`, `rangeLabel`, `openRangeMenu`; src/extensions/database/surface.ts :: `ViewHost.dateRange`, `makeHost`, the Date range tool; src/engine/collections.ts :: `SessionOptions.dateRange`; views/chart.ts :: `chartClicks`; views/dashboard.ts, heatmap.ts, board.ts, graph.ts (the chart and query calls); views/table.ts and list.ts (the boot window); public/sw.js :: `SHAPED`; props.ts :: `WITHIN`
- kind: feature
- logged: v0.53.0 · 2026-11-13

Owner request of 2026-11-13. A Date range tool (calendar icon) sits between Sort and Search for any view but a form, when the database has a date, created time or edited time property. Its menu: All dates, Today, Last 7 days, Last 30 days, Custom range (a panel with a start and an end date input and Apply, disabled while the start is after the end; Enter submits), and, once a range is set and the database has more than one date property, the property to read. The default property is the first date property, else the first created or edited time. The label shows the choice and the tool is coloured like an active Filter.

The choice is per viewer and per view, kept in `localStorage` under `formmd.daterange.<view id>` and read synchronously before the view's renderer is built, so the first query already carries it. A stored choice is dropped when its property is gone or its values no longer validate. It never touches the saved view: viewers and editors alike only narrow what they see.

Every request a view makes for its rows or aggregates carries it: the session's query body gets `date_range`, and the chart, dashboard (both widget and sparkline), heatmap, board column totals, chart and heatmap picks and the graph's row pages pass `host.dateRange()`. Each `ViewHost` captures the range it was made with, so a renderer being replaced never fetches with the next choice. Changing the range remounts the view through `mountView`'s normal swap, which keeps the old stage until the new one is ready (at most 450 ms), so the rows never blank. The table's and list's server-rendered first window (`takeBootQuery`) is unfiltered, so it is skipped while a range is set; otherwise the full rows would paint for a frame.

The service worker treats `date_range` like the other shaped keys: such an answer is cached under its exact body only and never read from or written to the per-view fallback, so offline a ranged view never shows the whole view's rows.

The filter panel's Is within list gains Today, Last 7 days and Last 30 days, the same three options the server adds.

## Unreleased · AMOLED Black, a true-black dark theme for OLED screens {#amoled}

- refers-to: src/engine/prefs.ts :: `DARK_THEMES`, `OLED_THEMES`; src/ui/theme.ts :: `paintLook`; src/ui/preferences.ts :: `DARK_LABEL`; index.html (the theme boot script); src/ui/theme/tokens.css :: `[data-dark-theme="amoled"]`, `:root[data-theme="dark"][data-oled]`; src/styles/shell.css :: `.sidebar`; src/styles/editor.css :: `.code`; src/styles/home.css :: `.home-feature`
- kind: feature
- logged: v0.54.0 · 2026-11-19

The owner's request of 2026-11-18, the family's AMOLED Black (FormTxt's is the reference), in form.md's own token names, as a dark theme profile: `amoled`, labelled AMOLED Black, after Terminal and before High contrast. A black pixel is off on an OLED screen, so `--ground` and `--sheet` (page and panels) are `#000000` and panels are told apart by their borders. `--surface` is `#141414`, because inputs, menus, cards and selected fills use it as their only fill and would vanish at black; `--surface-2` is `#1f1f1f`, one step above it, as formcut's hover step. `--border` `#262626`, `--border-strong` `#3a3a3a`, text `#ededed`, `#a6a6a6`, `#858585` (17.9, 8.6 and 5.7 to 1 on black). The accent is form.md's own, unchanged, and the accent picker still applies.

The flag: `OLED_THEMES` in prefs.ts; `paintLook` sets `data-oled` on the root when the dark profile is one of them and removes it otherwise, through `setAttr`, which writes only on a change. The boot script in index.html sets `data-oled` beside `data-dark-theme` from its own one-row table and the theme-color meta to black, so a reload never paints another profile first. The attribute follows the chosen dark profile even while the light theme shows; every rule that uses it also requires `data-theme="dark"`, so the light theme is untouched. `--hover` and `--active` go to 10% and 16% white under `data-oled`, because 5% and 8.5% are too close to black to read.

True-black exceptions hang on `data-oled`, never on the theme id. Found by listing every element over 12,000 px2 with a non-black fill on a page with a code block and on Home: the sidebar and the code block (both `--surface`) and Home's template panel (`--surface` under the accent wash) now take `--sheet`. Cards on Home and template previews keep `#141414`, as fields do. The document follows the other dark themes: the editor has no fill of its own and sits on the page.

Checked with the engine from source and the Vite dev server, headless Chrome 1440 by 900, 4x CPU, 150 ms and 1.6 Mbit/s, cache off, on a page with a code block: cold load 89 frames and hard reload 86 frames in the 12 s after the request, 30 samples per frame (corners and centre of the window, sidebar, main area, editor, code block and its text area), all `#000000`. Live switch from Dark to AMOLED Black and back through the stored look: 1,020 elements, none removed, none moved, `data-oled` on and off. Translations of the label fall back to English.

## Unreleased · the editor's live sync connects through the dev server {#dev-sync-origin}

- refers-to: vite.config.ts :: `server.proxy["/sync"]`
- kind: fix
- logged: v0.54.0 · 2026-11-18

Through the Vite dev server the editor's `/sync` socket was refused (403 from the engine) on every try, so a page opened in development never went live. The entry rewrote `Origin` to the backend address but left `Host` as the dev server's, and the engine's same-origin check on `/sync` compares the two. `changeOrigin: true` makes `Host` the backend's too, as the `/api/terminal` entry already does. Development only: the desktop window and a served build do not go through this proxy.

Checked with headless Chrome against the engine from source and the dev server (a scratch config outside the repo that imports this file and moves only the ports): before, five `/sync` attempts from an opened page, each 403 in the engine log; after, the editor's socket upgraded (101) and stayed open. The terminal still attaches and echoes through the dev server and from the engine's own origin.

## v0.55.0 · the terminal panel is the family's shared one {#family-dock}

- refers-to: src/dock-adapter.ts :: `mountDock`; src/dock/ (module 2.1.0, FormVis 8bbdf61b, never edited here); src/styles/dock-tokens.css; index.html :: second inline script; src/extensions/harness/index.ts
- kind: change
- logged: v0.55.0 · 2026-11-19

form.md's own panel (`src/ui/agent-dock.ts`, 655 lines, and `src/styles/dock.css`, 356 lines, both whole in `git show f08bb56:web/src/ui/agent-dock.ts` and `git show f08bb56:web/src/styles/dock.css`) is replaced by the family module in `src/dock`. Everything form.md needs that the module does not know is in the adapter.

Why each choice:

- **A row or column of its own.** The old panel was `position: fixed; inset-inline: 0; inset-block-end: 0` over the page, and `:root[data-dock] .wcount { visibility: hidden; }` hid the word count it covered. Now `.app` has a second row (`--ft-dock-size`) or a third column (`--ft-dock-wsize`), so nothing is covered and that rule is gone. At the bottom the panel spans the sidebar too, as before. At the right the Agent, comments and extensions panes move in by the panel's width.
- **Reserved before first paint.** The second inline script reads `formmd.dock` and the boot block's `dock` flag and sets `data-ft-dock`, the side and the two sizes. It always writes `data-ft-dock`, open or closed, because the module reads that attribute before its stored state; a caller the engine refuses the panel never gets a reserved track. The script stays a bare `<script>` so the server's hash of it is computed, not typed.
- **Storage.** New key `formmd.dock` (JSON). The old key `formmd.dock.h` held a bare number, which the module's own legacy reader would have dropped, so the adapter gives a reader that turns it into `{ h }`; the old key is removed once.
- **The chord stays the keymap's.** `isDockChord` answers false, so the module's own listener never acts; `dock.toggle` (Mod+J unless rebound), `agent.claude` and `agent.chat` are still keymap bindings. The module's root carries `data-own-keys="dock.toggle"`, which before was only on the body of the old panel: with focus anywhere in the panel, tabs and ask line included, the keymap runs that one command and nothing else.
- **xterm under `style-src 'self'`.** The module calls `term.open` itself, so the adapter watches the module's root for `<style>` elements under a `.ft-term`, detaches each and copies its rules into a constructed sheet scoped to that terminal (`data-fm-term`), dropped when the terminal's element leaves. Same method as the removed `TermView.adoptStyle` and `syncSheet`.
- **Terminal stream.** `terminal.channel` wraps the attach socket: bytes in binary frames, `{"type":"exit"}` in a text frame, input and resize queued while the socket connects, and an empty delivery on open so a silent but connected terminal is not taken for an engine that did not answer. The engine ends the socket at exit; the module attaches again after Restart.
- **Chat** is the module's pane fed from `GET /api/claude/chat/events` (snapshot, then each event), which the old panel never used. Seen: a message sent from the ask line, its reply, a tool chip and the footer all arrive through it. Not tried: a turn started in a second window, and a reload in the middle of a turn. Replies are still Markdown reconciled in place (`renderText`), the meter and the footer are the module's `meter` and `result.meta`, the page note is `user.note`. There are no permission modes, so no select.
- **From Claude Code** has no place in the module's Chat bar. It is the command `agent.adopt` now (command palette, and `window_command_run`), with the same menu.
- **Availability.** `GET /api/dock` is asked when the panel is first wanted; with no kinds the old sentence is shown as a toast and nothing is mounted. The dock chunk and xterm still load on first use only.
- **Wording.** The module's sentences pass through `t` by their English text, so those form.md already had in its catalogs stay translated and the rest show in English; no catalog was touched. Sentences that were untrue here (helper panel, this computer, Outside agents) are overridden in the adapter.

Lost for now, each because the module has no place for it: double-click on a tab to restart it; the tooltip layer (`data-tip`) on the panel's buttons, which have native titles; "[process ended: restart or close this tab]" printed in the terminal (the tab is struck through with a tooltip instead); a rebound chord shows in the Hide tooltip only after a reload.

## v0.56.0 · the shared panel at module 2.2.0, and Antigravity as the fourth agent tab {#family-dock-2-2}

- refers-to: web/src/dock (all 16 entries, copied); web/src/dock-adapter.ts (`Fourth`, `KINDS`, `record`, `programs`, `adapter`); internal/server/dock_files_test.go (`dockModule`); internal/server/agents_manifest_test.go (`dock`); agents/manifest.json
- kind: feat
- logged: v0.56.0 · 2026-11-19

`web/src/dock` is FormVis's `frontend/src/dock` at commit ddc893ae, byte for byte: 15 files and MANIFEST.json, module 2.2.0 (`agents.ts` is new). Nothing in that folder is edited here; `TestDockFolder` holds each file to the manifest's hash and the module to 2.2.0.

The adapter is typed `DockAdapter<"antigravity">`. `antigravity` is in `KINDS`, so it is in `tabs().builtin` when the engine's `GET /api/dock` lists it; `record` keeps the kind of an Antigravity tab; `programs` reads the fourth key from `GET /api/dock/agents`. A program that is not running gives the engine's own sentence (`said`) as `note`, so a row says where the engine looked or why the program does not start. `terminal.open` already passed the kind through to `POST /api/terminal`.

agents/manifest.json, written by `./form-md agents manifest`: the dock's tabs list `antigravity`.

Checked: `tsc --noEmit -p web/tsconfig.json` is clean with the copied folder and the adapter change; `TestDockFolder` and `TestAgentManifest` pass. Not looked at in a browser, so the fourth button, its row in the More agents menu and the guide line are not seen here; the engine side (status, tab, banner, the folder file) is in internal/HASHOUT_LOG.md #p28-agent-finder.

## v0.59.0 · every FormVis token name resolves in form.md {#family-names}

### src/ui/theme/family-names.css · the FormVis names, defined from form.md's tokens
- refers-to: src/ui/theme/family-names.css :: `:root, .theme-swatch`, `:root[data-theme="light"], .theme-swatch[data-light]`, `:root[data-theme="dark"][data-oled]`; src/styles/main.css and src/site/site.css (imported after z-layers.css)
- kind: feat
- logged: v0.59.0 · 2026-11-20

The family's design alignment, names only: form.md keeps its own palette, themes and values, and every one of FormVis's 154 token names now resolves here. 22 of them form.md already had (`--text-muted`, `--space-1` to `-6` and `-8`, `--radius-xs`, `-sm`, `--radius`, `--radius-lg`, `--font-mono`, `--surface-2`, `--accent-wash`, `--danger`, `--z-base`, `--z-raised`, `--z-chrome`, `--z-overlay`, `--z-toast`, `--z-debug`); they keep form.md's values and are not redeclared. The other 132 are in this one file, loaded right after tokens.css and z-layers.css wherever those are loaded. Where form.md has a token that means the same thing, the name points at it: `--bg-primary` the ground, `--bg-secondary` the surface, `--bg-tertiary` surface-2 (the same mapping the Studio profile uses), `--bg-node` the sheet, `--border-color` and `--border-light` the two borders, `--text-primary` and `--text-secondary` text and text-muted, `--accent-color` and its hover the accent, `--font-ui` the sans stack, `--fs-14` and `--fs-16` the 14 and 16 px steps, `--ctl-md` the control height, the motion tokens the duration and ease, the shadows the sheet and pop shadows, `--z-menu`, `--z-modal` and `--z-context` the dropdown, overlay and popover layers, `--cv-titlebar-h` and `--cv-tabs-h` the top bar and tab bar. FormVis's derived tokens keep FormVis's formulas over those names, so they follow every form.md theme, and its light and OLED overrides are mirrored on form.md's light and OLED selectors. Where nothing corresponds, the value is FormVis Studio Dark's. `--shadow-sm` is `none`: charts.css already read it as `var(--shadow-sm, none)`, so `none` is form.md's own value and defining it as FormVis's shadow would have drawn one. The selectors include `.theme-swatch` so a Preferences swatch resolves the names from its own palette.

Checked on the offline demo, which loads this same main.css: the resolved value of all 315 custom properties at the root, before and after, in the default dark, the default light, Ocean and Paper: 0 of form.md's values changed, 132 names added. Screenshots at 1280 by 800 in the same four themes, twice each, with one raster thread: byte-identical before and after. With Chromium's default threaded raster two runs of the same build already differ by up to 3 levels in a few corner pixels, so the comparison is made with raster threading off.

## v0.61.1 · the first password {#first-password}

### src/ui/account.ts, index.html, src/styles/auth.css · Profile says when there is no password, and the sign-in page says where to set it
- refers-to: src/ui/account.ts :: `profileTab` (`paintPassword`); src/engine/types.ts :: `Me.has_password`; index.html (`auth__alt--desktop`); src/styles/auth.css (`.auth__alt--desktop`)
- kind: fix
- logged: v0.61.1 · 2026-11-22
- issue: nodemode-dev/form.md #21; the server side is in internal/HASHOUT_LOG.md #p33-first-password

When `me.has_password` is `false`, `paintPassword` disables the Current password box in the Password section and gives it the placeholder "No password set yet", names the button Set password (a string the catalogues already have), and in the Email section disables the password box (placeholder "Set a password below first") and the Change email button. After the first password is saved the tab reads `/api/me` again and repaints the same nodes. `has_password` is optional in the type: a cached `me` from before this version has none and is treated as having a password, which is the earlier behaviour.

No flash, no shift: the boxes are disabled in place, never hidden or added, so nothing in the tab moves when the state changes; only the placeholder text, the `disabled` flags and the button's label are written. The sign-in page's sentence is static markup shown by `:root[data-desktop-server="true"]`, set by the server before the first frame.

Two new strings ("No password set yet", "Set a password below first") and the sign-in sentence are English in every language until the catalogues gain them.

Checked: `npm run build` (typecheck and bundle) clean, start-up bundle 267.4 KB of 268 KB. Not looked at in a browser, so not verified under throttling.

## v0.62.0 · several files, zips and error details {#files-batch}

### src/extensions/database/editors.ts, src/ui/pickers.ts, src/engine/client.ts · Files and media takes many files, drops and zips
- refers-to: src/extensions/database/editors.ts :: `filesEditor` (`addFiles`, `enqueue`, drag and drop on the panel); src/ui/pickers.ts :: `pickFiles`, `uploadPicture`; src/engine/client.ts :: `files.unzip`
- kind: feat
- logged: v0.62.0 · 2026-11-29

The Upload button opens the OS dialog with multiple selection (`pickFiles(accept, multiple = true)`, beside the unchanged `pickFile`), and the panel accepts dropped files: `dragover` and `drop` call `preventDefault` only when `dataTransfer.types` has `Files`, so text and link drags are left alone. A name ending in `.zip` (any case) or a type of `application/zip` or `application/x-zip-compressed` goes to `files.unzip` (`POST /api/files/unzip`, same form as `upload`: purpose `attachment`, workspace_id, page_id, then the file) and every image it returns is added; everything else goes to the plain upload.

Files are sent one after another, never in parallel, and chained on a promise so a second pick or drop while a batch runs waits its turn instead of racing it. One toast with the id `upload-<row id>` carries the whole batch: the existing node is rewritten in place ("Uploading 2 of 5: name.png"), so nothing is added, rebuilt or moved while it runs. The stored files are collected and the property is written once, `[...current(), ...added]` as `{id, name, mime}`, then the list is painted once. A failure of one file is recorded and the loop goes on. The end toast is "Added name.png" or "Added 5 files" when nothing failed and no zip entry was skipped; a warning "Added 3 of 5 files" when some failed (the count is of selected files, so a zip counts as one); a warning "Added 4 files, 2 skipped" when only zip entries were skipped; and the old danger toast with the one-line message when a single file was picked and it failed. The `no_images` answer's `error.data.skipped` is listed as skipped entries of that zip. The gallery card cover (`cardCover` in cells.ts) is untouched: it already shows the first image of the property.

`uploadPicture` (covers, icons, avatars) gets the same "?" on its failure toast.

### src/ui/toast.ts, src/ui/errors.ts, src/ui/error-dialog.ts, src/styles/overlays.css, src/styles/panels.css · the "?" on a toast and the What went wrong dialog
- refers-to: src/ui/toast.ts :: `ToastOptions.details`, `syncDetails`; src/ui/errors.ts :: `DetailRow`, `detailsOpener`; src/ui/error-dialog.ts :: `errorDetails`, `detailsText`, `openErrorDetails`; src/styles/overlays.css (`.toast__inner`, `.toast__details`); src/styles/panels.css (`.errd`)
- kind: feat
- logged: v0.62.0 · 2026-11-29

`ToastOptions.details` is an optional `() => void`. When given, a button with the same box as the close button (`icon-btn`, 50% radius, `iconNode("help")`, aria-label "Show details") is inserted just before the close button, on a new toast and on an in-place update with the same id; an update without `details` removes it again, so the progress toast of a batch never keeps a stale "?". Toasts with details stay 8 seconds instead of 5, like toasts with an action. Toasts without `details` build exactly the nodes they built before. `.toast__inner` changed from four explicit columns to two explicit ones plus `grid-auto-flow: column` with auto columns, which lays out the same four children identically and lets a fifth sit in the same row; the toast keeps its height.

The "What went wrong" dialog is `simpleDialog` (the repo's dialog primitive and its layer), size md, with plain-text rows in groups (one group per error or per skipped zip), and a Copy button: `copyText` (navigator.clipboard.writeText) and, if that is refused, the rows' text is selected for copying by hand. A group for an `ApiError` has the message, the server's own message when it differs, the code, the HTTP status, `error.data.request_id`, `error.data.detail` (the desktop server's cause), the file name when known, and for a status of 500 or more a line that the server keeps warnings and errors in form-md.log in its data folder (~/form.md/form-md.log for the desktop app).

`errorDetails` lives in error-dialog.ts rather than errors.ts, and callers reach it through `detailsOpener((m) => rows)`, which imports the dialog chunk only when "?" is clicked. The start-up bundle was 268.2 KB against the 268 KB budget with `errorDetails` in errors.ts; moved out, it is 267.9 KB.

New strings, English until the catalogues gain them: "Uploading {index} of {total}: {name}", "Added {name}", "Added {count} file" and "Added {count} files", "Added {done} of {total} files", "Added {count} files, {skipped} skipped", "Show details", "What went wrong", "Message", "Server message", "Code", "HTTP status", "Request id", "Cause", "File", "Skipped", "Log", the log-file sentence, "Copy", "Copied", "Press Ctrl+C to copy the selected text".

Ran: `npm run typecheck` (clean); `npm run build` (typecheck and bundle, clean); `go run ./tools/bundlecheck` (267.9 KB of 268 KB).

Not run: nothing in a browser, so the picker, the drop, the toast in place, the "?" and the dialog are not seen, and no zip or large batch was sent to the server; the server route `/api/files/unzip` is written separately and was not exercised from here.

## v0.63.0 · long menus stop at three quarters of the window and show a more-below hint {#menu-cap-hint}

### src/ui/menu.ts, src/ui/shell-extras.ts, src/extensions/blocks/popover.ts, src/styles/panels.css · the cap, the floor and the hint
- refers-to: src/ui/menu.ts :: `menuCap`, `menuFloor`, `moreHint`, `showMore`, `openMenu` (`fit`); src/ui/shell-extras.ts :: `mountCrumbSiblings` (`rows`, `show`); src/extensions/blocks/popover.ts :: `ListPopover` (`list`, `fit`, `set`, `paintSelection`, `teardown`); src/styles/panels.css :: `.menu--card`, `.menu__list`, `.menu__more`, `@property --menu-more`
- kind: feat
- logged: v0.63.0 · 2026-11-30

FORM-MENU-OVERLAP-FIX guide 1.2.0, group D: form.md has no in-window menu bar, so only section 3b applies, with the window's top as the floor. The menus it covers: every `openMenu` (toolbar and top bar buttons, the sidebar's right-click and keyboard page and team menus, block, database and comment menus), the breadcrumb's "Pages at this level" hover menu (up to 40 rows), and `ListPopover` (the slash menu and @ mentions, opened at the caret). Before, each grew to `calc(100dvh - var(--space-4))` from CSS, so a long one in a 1280 by 800 window could stand 784 px tall from 8 px under the window top.

- Cap: `menuCap(top)` is `min(75% of innerHeight, innerHeight - top - 8)`. The 8 is the edge padding `computePlacement` keeps, so a capped menu is never clamped back up over its anchor. It is written as an inline `max-height` before the panel is appended and measured, and again on `resize` (openMenu and ListPopover), with no row rebuilt; the crumb menu closes on `resize` instead.
- Floor: `menuFloor(anchor, side)` is the anchor's bottom edge plus the 4 px offset when the menu opens downward from an element inside `[role="toolbar"]` or `.topbar` that sits in the top half of the window, so it hangs under its toolbar and never flips over it; otherwise the window top (`MENU_PAD`, 4 px), and the placement is the old one, flip included. Right-click and caret menus keep their placement.
- Hint (guide 3a): the card (`.menu--card`, flex column, `overflow: hidden`) now holds `.menu__list` (the rows, the scroller, the mask) and `.menu__more` (the pill, `--glass-bg`, `--glass-border`, `--text-secondary`). The chevron is a CSS mask of the guide's path on `::before`, not an inline SVG, to keep the start bundle small. `showMore(card, list, true)` runs synchronously after placement, before the first paint, so a long menu opens with the hint already on; ListPopover runs it after every `set()`, since rows land after it opens. The `.menu` rule itself is unchanged, because `editors.ts` (colour list) and `search.ts` (`srch-pick`) build plain `.menu` boxes that keep their old layout.
- Moved from the card to the list: the rows (`openMenu` `list.append`, crumb `rows.replaceChildren`, ListPopover `insertBefore` and both `:scope > [data-key]` queries). Nothing outside these files reads the card's children or `scrollTop`.

Removed lines, for the record:

```ts
const menu = h("div", { class: "menu", attrs: { role: "menu", "aria-label": options.label ?? "" } });
const menu = h("div", { class: "menu crumbmenu", attrs: { role: "menu", "aria-label": t("Pages at this level") } });
this.el = h("div", { class: "popover listbox", attrs: { role: "listbox", "aria-label": opts.label, id: this.id } });
this.el.append(this.emptyEl);
```

Not covered on purpose: the tag suggestions (`page-view.ts`, at most 8 rows), the database colour list (fixed and short), pickers, prompts and comment popovers (dialogs, not menus). The family's terminal dock menu (`src/dock`) is copied whole and never edited here.

### tools/bundlecheck · budget 268 to 269 KB
- refers-to: tools/bundlecheck/main.go :: `budget` flag default
- kind: rationale
- logged: v0.63.0 · 2026-11-30

The start bundle was 267.9 KB at v0.62.0. The menu and popover chunks are both loaded up front, and the cap and hint bring it to 268.4 KB, so `make web` and `make release` failed at 268. The budget is raised by 1 KB for this feature; the owner may prefer to make room elsewhere instead.

## v0.64.0 · a compacted page reopens, and Mermaid opens as a canvas {#diagram-canvas}

### src/engine/doc/docs.ts, src/engine/doc/sync.ts · the reset after compaction {#doc-reset}
- refers-to: src/engine/doc/docs.ts :: `opened`, `control`; src/engine/doc/sync.ts :: `reopen`
- kind: fix
- logged: v0.64.0 · 2026-12-10

The server compacts a page that has grown from rewrites (internal/HASHOUT_LOG.md #doc-compact) and sends `{"t":"reset"}`. `control` marks the page not live, drops the write gate and calls `sync.reopen`, which sends `open` again on the live socket. `opened` then sees a generation that differs from the one in memory (or in IndexedDB) and resets the local copy, so the old items are never merged back; the editor rebinds on the session's existing `reset` event.

### src/sandbox/main.ts · large diagrams draw
- refers-to: src/sandbox/main.ts :: `MAX_CODE`, `settings`, `csvCells`, `sankeySize`
- kind: fix
- logged: v0.64.0 · 2026-12-10

Before, a diagram over 50,000 characters was dropped without a word, so a 60,862-character sankey showed an empty preview. The limit is now `MAX_CODE` (1,000,000), passed to Mermaid as `maxTextSize`, with `maxEdges` 20,000; a larger source answers with an error the block shows. A sankey is sized from its own rows: columns by longest path, width `max(900, columns × 300)`, height `max(420, busiest column × 34 + 80)`, with values shown, gradient links and justified nodes, so labels no longer sit on top of each other.

### src/extensions/blocks/diagram-view.ts, src/extensions/blocks/nodeviews.ts, src/styles/editor.css · the canvas
- refers-to: src/extensions/blocks/diagram-view.ts :: `DiagramCanvas`, `SortTable`, `sankeyFlows`, `topFlows`, `Renderer`; src/extensions/blocks/nodeviews.ts :: `CodeView`; src/styles/editor.css :: `.diagram`, `.dview*`
- kind: feat
- logged: v0.64.0 · 2026-12-10

A Mermaid block opens as its preview unless the page asked for code or split; the preview is stored as no view, so older pages open as previews too, and the HTML and Markdown exports say `preview` when a drawing is stored. The drawing sits on a canvas: drag to pan, Ctrl or Cmd with the wheel or a pinch to zoom (any wheel in full screen), double-click to fit, the keys + - 0 and arrows, buttons for out, in and 1:1, and full screen (Escape leaves). A sankey also gets the tabs Diagram, Flows (sortable, filterable, with bars) and Nodes (in, out, continued), and Show: the 25, 50 or 100 largest flows or all, Top 50 by default above 80 flows, with a note saying what share of the total is drawn. `diagram-view.ts` is loaded only when a page has a diagram and receives the renderer from `CodeView`, so the start bundle grows by the import alone.

## v0.65.0 · the FormAI suite {#suite-0-65}

### src/dock · the shared terminal panel at module 2.3.0 {#family-dock-2-3}
- refers-to: src/dock/* (all files, MANIFEST.json and CONTRACT.md included); internal/server/dock_files_test.go :: `dockModule`; internal/server/agents_manifest_test.go :: `dock`; agents/manifest.json :: `dock.tabs`
- kind: feat
- logged: v0.65.0 · 2026-12-11

The folder is the family's module 2.3.0, copied whole and never edited here (`TestDockFolder` checks every file against `MANIFEST.json`, now at 2.3.0). What 2.3.0 adds, per its CONTRACT.md "Module 2.3.0": Grok as a listed program after Antigravity, an Install button for any program that is missing when the adapter offers `install`, and Claude Code as the tab the dock opens on when nothing else was open. The recorded dock tabs in agents/manifest.json list `grok`. The adapter, the engine and the translations follow in the next commits.

### src/dock-adapter.ts, src/extensions/harness/index.ts · Grok and the Install buttons in the adapter
- refers-to: src/dock-adapter.ts :: `KINDS`, `Fourth`, `record`, `programs`, `adapter.install`, `AgentDock.install`, `strings.programMissing`; src/extensions/harness/index.ts :: `PROGRAMS`, `dock.install.*`; src/i18n/*/31.json
- kind: feat
- logged: v0.65.0 · 2026-12-11

The adapter offers `grok` like the other agent kinds and gives `install(kind, {cols, rows})`, which calls `POST /api/agents/install` and returns the tab's record, so module 2.3.0 shows an Install button for each missing program in More agents and in Claude Code's not-installed note. The command list has one Install command per program, which opens the panel and runs the same install. form.md's own `programMissing` sentence now names the one-click install. The module's new install sentences and that sentence are in all 25 tables (31.json).

### src/ui/desktop-entry.ts, src/ui/preferences.ts, src/main.ts · the applications menu notice and setting
- refers-to: src/ui/desktop-entry.ts :: `entryStatus`, `entryKnown`, `setEntry`, `noticeEntry`; src/ui/preferences.ts :: `desktopGroup`; src/main.ts :: `start`
- kind: feat
- logged: v0.65.0 · 2026-12-11

In the desktop app the window asks `desktop_entry_status` once after start (the module is loaded on demand, so the start bundle does not grow). When the outcome is `added` it shows one toast through the app's own toast, "form.md was added to your applications menu. You can remove it now or turn this off at any time in Settings.", with Remove, which calls `desktop_entry_set(false)` and says how it went. Settings, Preferences, Desktop app has the switch "Add to the applications menu (AppImage)", shown only when running from an AppImage; a failed change puts the switch back and says so. The five sentences are in all 25 tables.

### src/ui/ui-scale.ts, src/main.ts, index.html · the interface size engine
- refers-to: src/ui/ui-scale.ts (family module); src/main.ts (`bootScale`, `syncScale` first); index.html (inline boot script)
- kind: feat
- logged: v0.65.0 · 2026-12-11

`ui-scale.ts` is the family module, copied as it is: in the desktop app it asks the shell (page zoom), in a browser it sets CSS `zoom` on the root, and it keeps the value in `formai.uiScale`. The inline boot script applies a saved browser value before the first paint (it skips the desktop app, whose shell already zoomed the page), and `main.ts` calls `bootScale()` and `syncScale()` before anything else. Settings, the menu and the keys come in the next change.

### src/ui/preferences.ts, src/extensions/shell/index.ts, src-tauri/src/menu.rs · Interface size in Settings, the menu and the keys
- refers-to: src/ui/preferences.ts :: `scaleControl`, `appearanceGroup`; src/styles/prefs.css :: `.prefs-scale*`; src/extensions/shell/index.ts :: `view.zoomIn`, `view.zoomOut`, `view.zoomReset`, `zoomKeys`; src-tauri/src/menu.rs :: View menu items
- kind: feat
- logged: v0.65.0 · 2026-12-11

Settings, Preferences, Appearance has Interface size: 75, 90, 100, 110, 125 and 150 % as a segmented choice and a Custom number from 50 to 200 %. Changing the size from anywhere (Settings, a command, the keys, the Mac menu) raises the module's event, and only the checked button and the number are written. The command list has Zoom in, Zoom out and Actual size; Ctrl or Cmd with `=` or `+`, `-` and `0` run them through `scaleChord` (no canvas or editor in form.md uses those chords; the diagram canvas zooms on the bare keys, which stay its own). The Mac menu bar's View items used to keep a separate page zoom that was lost at quit; they now run the same commands, so every way changes and saves one value. The five new sentences are in all 25 tables.

### src/engine/prefs.ts, src/ui/theme.ts, src/ui/theme/tokens.css, index.html · 26 themes, FORM-DARK and the coral accent for new users {#family-themes}
- refers-to: src/engine/prefs.ts :: `DARK_THEMES`, `LIGHT_THEMES`, `OLED_THEMES`, `ACCENTS`, `NEW_LOOK`, `freshLook`, `readLook`, `accentInk`, `accentInks`; src/ui/theme.ts :: `firstVisit`, `paintLook`, `mountTheme`; src/ui/theme/tokens.css (formdark, amoled, dusk, fjord, aurora, blossom, `--accent-ink-*`); src/ui/preferences.ts :: `DARK_LABEL`, `LIGHT_LABEL`, `ACCENT_LABEL`; index.html (inline boot script)
- kind: feat
- logged: v0.65.0 · 2026-12-11

form.md picks a dark theme and a light theme separately, so the 26 are 19 dark and 7 light. Its own themes all stay: Dark, Night (the family's NodeMode Dark colours), Graphite (the family's GitHub Dark colours), and the family's Studio, Midnight, Forest, Ember, Violet, Slate, Mono, Ocean, Rose, Terminal, AMOLED Black and High contrast (dark); Light, Paper, Sand, Sage, Mist and High contrast (light). Added from the family set, with its colours mapped onto form.md's ground, sheet, surface and text tokens: FORM-DARK (`formdark`, FormPortal's AMOLED copy, the values AMOLED Black had here), Dusk, Fjord and Aurora (dark) and Blossom (light), so 7 light themes. Cocoa and the family's Graphite were left out (the end of the family's dark list, and a name form.md already uses). Ids have no hyphen because the server's appearance rule and the boot script take `[a-z]{2,12}`.

AMOLED Black is now true black on every surface (ground, sheet, surface and surface-2 `#000000`), its borders and the OLED hover and active tints keeping things apart; FORM-DARK is marked `data-oled` too.

New users: a browser with neither `formmd.look` nor `formmd.theme` saved starts in dark mode with FORM-DARK and the accent `#ff7a59` (Form.md's coral, offered first in the accent row as Coral), and that look is written so it stays. Anyone with a saved look, or with a saved mode and no look (they had the old defaults), keeps exactly what they had: Dark, the violet default accent, their mode; the storage format is unchanged, and the account's saved appearance still wins when it is newer. The inline boot script follows the same rule, so nothing flashes.

Text on the accent: `--on-accent` (used by every element drawn on the accent) now comes from `accentInk()` (the family's contrast rule, black or white) applied to the shade actually shown: the pick lightened 18 % for dark themes (`--accent-ink-dark`), darkened 16 % for light themes (`--accent-ink-light`) and 38 % for light-toned picks on light themes (`--accent-ink-deep`), set by `paintLook` and the boot script. With no accent picked the old fixed inks stay.

### index.html, src/styles/home.css, src/ui/admin.ts · the Home side panel opens with the form.md mark, name and "by nodemode.ai"
- refers-to: index.html (`.home-side__brand`); src/styles/home.css :: `.home-side__brand`, `.home-side__mark`, `.home-side__by`; src/ui/admin.ts :: `aboutTab`
- kind: feat
- logged: v0.65.0 · 2026-12-11

Home's side panel (the Templates panel on the right) starts with FormDeck's side panel header: the form.md mark (the `logo` icon, in the accent), "form.md" and "by nodemode.ai" in muted small text, both marked `translate="no"`. It is in the page's own markup, so it is there from the first paint and moves nothing. About (Admin settings) already showed the version from the server's health answer; its form.md row now also says "by nodemode.ai".

### src/styles/prefs.css · the custom interface size shows its whole number
- refers-to: src/styles/prefs.css :: `.prefs-scale__custom`
- kind: fix
- logged: v0.65.0 · 2026-12-11

Found in the 75 % and 150 % check: at 6ch the number box clipped 100 and 150 to "10" and "15" once its padding and spin buttons were counted. It is 10ch wide.

## v0.67.0 · Cloud sync in Admin settings {#cloud-sync-0-67}

### src/ui/admin-sync.ts, src/ui/admin.ts, src/engine/client.ts, src/engine/types.ts, src/ui/icons.ts · the Cloud sync tab
- refers-to: src/ui/admin-sync.ts :: `cloudSyncTab`, `paint`, `buildPlaces`, `enable`; src/ui/admin.ts :: `mountAdmin`; src/engine/client.ts :: `admin.cloudSync`, `cloudSyncOn`, `cloudSyncNow`, `cloudSyncResolve`, `cloudSyncOff`; src/engine/types.ts :: `CloudSyncStatus`, `CloudSyncMark`; src/ui/icons.ts :: `cloud`; src/i18n/*/32.json
- kind: feature
- logged: v0.67.0 · 2026-12-14

The server side and its reasoning are in internal/HASHOUT_LOG.md #cloud-sync-0-67. The tab sits between AI and About and is visible only to the owner, matching the routes. Every node is built once in `render`: the setup section, the "folder already holds a workspace" section and the status section start hidden and `paint` only toggles `hidden` and sets text, so a refresh never rebuilds the panel. The folder choices are built once, on the first answer, because the detected folders come from the server; until then only the intro shows, and the rest appears below it in one step without moving it. Devices go through `reconcile`, keyed by name. While the tab is open and sync is on, it re-reads the status every 30 s; the interval stops itself once the panel leaves the document.

Turning on sends `folder`, `passphrase` and `device_name`; a 409 `sync_choose` carries the other computer's head in `data.cloud`, and the tab swaps the setup section for the two choices ("Use the workspace in the folder", or "Replace it with this computer's workspace" behind a confirm). Turning on and Sync now can take a while (scrypt and a full snapshot), so those requests have a 180 s timeout. "Quit and reopen form.md" is shown in the desktop app (`__TAURI_INTERNALS__`, the check dom.ts already uses) and "Restart the server" elsewhere. `cloud` is the `offline` outline with an up and a down arrow, stroke-only like its neighbours. 57 strings in 32.json for all 25 languages.

Checked under 4x CPU and a 150 ms, 200 KB/s network in Chromium: the tab opens to the intro, the setup fills in under it once, and turning on swaps setup for status in one change with no flash. No console errors.

## v0.67.1 · covers, file pickers in the Linux app, and a sweep for the same kind of bug {#covers-0-67-1}

### src/styles/pages.css, src/styles/database.css, src/site/site.css, src/extensions/database/cells.ts, src/extensions/database/views/board.ts · gradient covers
- refers-to: src/styles/pages.css :: `.cover`; src/styles/database.css :: `.card__cover`; src/site/site.css :: `.site-card__cover`; src/styles/covers.css; src/styles/main.css (import order); src/extensions/database/cells.ts :: `cardGradient`, `cardCover`; src/extensions/database/views/board.ts :: `paintCard`
- kind: fix
- logged: v0.67.1 · 2026-12-14

- report: issue #40, picking a gradient or uploading a picture left the cover band flat grey in the Linux app

The gradients are `[data-cover="name"] { background: linear-gradient(...) }` in covers.css, which main.css imports before pages.css (since 0.7.0, when the gradients moved out for the site build). `.cover { background: var(--surface-2) }` has the same specificity and comes later, so its shorthand reset the gradient image to none on every platform, not only Linux. The band, `.card__cover` and `.site-card__cover` now set `background-color` only, the way `.site-cover` already did, so the gradient's image survives and the grey shows only where there is none. Keep it that way for anything that can carry `data-cover`: a later `background` shorthand on the same element wipes the gradient. Board and gallery cards drew only pictures (`cardCover` returns a URL); `cardGradient` gives the gradient name for the Page cover and Page content sources when the row has no picture, and `paintCard` sets `data-cover` and hides the empty img. The published side is in internal/HASHOUT_LOG.md #covers-0-67-1.

### src/ui/form.ts, src/ui/pickers.ts, src/extensions/blocks/media.ts, src/ui/home-view.ts, src/extensions/formext/index.ts, src/ui/page-style.ts, src/ui/account.ts · file pickers and downloads in WebKitGTK
- refers-to: src/ui/form.ts :: `chooseFiles`; src/ui/pickers.ts :: `pickFile`, `pickFiles`, `uploadPicture`; src/extensions/blocks/media.ts :: `pickFiles`; src/ui/home-view.ts :: `pickImports`; src/extensions/formext/index.ts :: `openFiles`, the save link; src/ui/page-style.ts :: `uploadFont`; src/ui/account.ts :: the recovery codes download
- kind: fix
- logged: v0.67.1 · 2026-12-14

The second half of #40: after choosing a file in the system dialog nothing happened, no "Uploading" toast. `pickFile` created an input, clicked it and kept it only in a closure; WebKitGTK may collect such an input while its dialog is open and never deliver `change`. `chooseFiles` appends the input (hidden, class `file-choose`) to body, removes it on `change` or `cancel`, and removes any left from an earlier pick whose `cancel` never came. Every picker goes through it: cover, icon, board picture, CSV import (`pickFile`), file property (`pickFiles`), the image, video, audio and file blocks, Home's Choose files, the extension host's open dialog and the font upload. It lives in form.ts, which is already in the start bundle; a module of its own added a 26th up-front chunk and broke the 271 KB budget. The two downloads that clicked a detached link (recovery codes, an extension's saved file) append it first, like the others. The file dialog's filter itself is the web view's; formvis found WebKitGTK filtering by media type, so a picker whose `accept` lists only extensions may still show fewer files on Linux. None of form.md's pickers depend on an extension without a media type.

### src/ui/form.ts, src/ui/keyboard.ts, src/extensions/blocks/index.ts, src/extensions/database/surface.ts, src/styles/base.css · copying
- refers-to: src/ui/form.ts :: `copyText`; src/ui/keyboard.ts :: `page.copyLink`; src/extensions/blocks/index.ts :: `page.copyMarkdown`; src/extensions/database/surface.ts :: Copy link to view; src/styles/base.css :: `.copy-buffer`
- kind: fix
- logged: v0.67.1 · 2026-12-14

`navigator.clipboard` is missing on a page served over plain http (a server on the LAN) and can refuse in a web view. Copy link threw before its catch, Copy page as Markdown sent the refusal to `reportError` ("Something went wrong") and Copy link to view had no catch at all. All three use `copyText`, which on failure copies through a hidden fixed text area and `execCommand("copy")`, puts focus back, and returns whether it worked; a failure says "Could not copy".

### src/extensions/blocks/editor.ts, src/extensions/blocks/synced.ts · no node selected on open
- refers-to: src/extensions/blocks/editor.ts :: `EditorState.create` in the session load; src/extensions/blocks/synced.ts :: the mirrored block's state
- kind: fix
- logged: v0.67.1 · 2026-12-14

Without a `selection`, ProseMirror starts at `Selection.atStart`, a NodeSelection when the first block has no text (table of contents, picture, divider, embed); `.ProseMirror-selectednode.toc` then drew the accent outline on a page nobody had touched (Quarterly report, Project portfolio, Formula playground, API reference, fresh from a template). The state starts in the first text block (`Selection.findFrom(..., true)`), and at the old start only when the page has no text block.

### src/ui/tree.ts · note card pictures
- refers-to: src/ui/tree.ts :: the note card paint (`note-card__thumb`)
- kind: fix
- logged: v0.67.1 · 2026-12-14

The sidebar's note cards set `src` to `p.thumb` as stored, `f:<id>`, which the content security policy blocked with a console error on every repaint once any page had a picture. It is turned into `/files/<id>` (`fileUrl`) as `cardCover` does; a thumb that is already a path is kept.

### How the sweep ran
A probe walked every style rule whose selector is only attribute selectors and compared each element it matches with what the rule sets (computed values, normalised through a scratch element); it found the cover and nothing else in the 90 templates. All 90 templates were created and opened, 63 window commands run through POST /api/commands/run, the 45 slash menu entries inserted on fresh pages (files answered with a picture), rows opened in board, gallery, list, calendar, timeline and table views, and the share dialog, search, comments and icon picker opened, collecting console errors, failed requests and screenshots. That found the table of contents outline, the copy paths and the note card picture. Not run: the Linux app itself (no WebKitGTK here) and WebKit in Playwright.

## v0.68.0 · titlebar and menu row, the dock's new programs, Android {#android-suite-0-68}

### web/src/ui/titlebar.ts, web/index.html, styles/shell.css · one titlebar, one command list
- refers-to: web/src/ui/titlebar.ts :: `menus`, `entries`, `mountTitlebar`, `useDesktopTitlebar`; web/index.html :: `.titlebar`, the inline script setting `data-titlebar`; web/src/styles/shell.css :: `.titlebar*`; web/src/ui/theme/z-layers.css :: `--z-window-edge`
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C4 and discussion #43. The titlebar markup is static in index.html and hidden until an inline script, which runs before the first paint, sets `data-titlebar` from the shell's `window.__FORMMD_TITLEBAR` (`own` or `desktop`, Linux and Windows only) or from `window.__FORM_PLATFORM__` on Android (`menus`, with `data-form`). The row has a fixed height, and `.app` takes the rest of the window, so nothing moves when the menus are filled in. macOS never gets the attribute, so no menu row exists there. Each menu names command ids; `entries` takes the label and shortcut from the registry when it opens and leaves out what is missing, hidden or disabled, so a menu can never run something the palette would not. Window buttons and edge resizing call Tauri's window plugin through `__TAURI_INTERNALS__` (no `@tauri-apps/api` dependency); the edges sit on their own z-index step above tooltips. Turning Use the desktop's titlebar on or off updates `data-titlebar` from the shell's answer.

### web/src/dock (shared module), dock-adapter.ts, dock-tabs.ts, android.ts · seven programs, Providers, Termux
- refers-to: web/src/dock/{agents,dock,icons,strings}.ts, dock.css, MANIFEST.json; web/src/dock-adapter.ts :: `PROGRAMS`, `ownTabs`; web/src/dock-tabs.ts; web/src/android.ts
- kind: feature
- logged: v0.68.0 · 2026-12-15

The dock folder takes the family's revision byte for byte as FormPDF carries it (OpenCode, Grok Build, Ollama, the Not found group); MANIFEST.json records the new hashes so `TestDockFolder` keeps checking every file. The Providers tab is always present (desktop and Android). On Android the server runs with the terminal off, so the adapter offers no built-in tabs and adds Termux agents; its rows exist from the start and only their visibility changes, so a check never rebuilds the list. `android.ts` turns each bridge call into a promise keyed by a token the shell answers through `__formmdAndroidDone`, and `__formmdDrain` turns files handed over by other apps into File objects for Import. The shell pushes them one at a time onto `window.__formmdQ` (each item tagged with its batch, then an end marker), so no single message carries every file and nothing is lost or reordered if the page's script is not yet there; the drain opens Import once per batch.

### web/src/dock-tabs.ts · Ollama by its address on Android
- refers-to: web/src/dock-tabs.ts :: `ollamaTab`, `toBase`, `shown`; web/src/dock-adapter.ts :: `ownTabs`; web/src/styles/dock-tokens.css :: `.dock-own__address`
- kind: feature
- logged: v0.68.0 · 2026-12-15

Contract C3: on Android Ollama is a server reached by address, as the other Form apps offer it. The tab is a server address field, then that server's models. It goes through the instance's own Ollama provider row (`/api/admin/ai`): the first address makes the row, a new address updates it, and the server fetches `/v1/models` itself, because the WebView may only reach loopback over plain HTTP and the server already keeps the row's models. `toBase` accepts `host:port` or a full address and stores it with `/v1`; the field shows it without. Use enables the model and makes it the default for the AI tools. Model rows are keyed by name: a refresh adds and removes rows and changes only the button's text and state.

### web/src/i18n/*/33.json · the 0.68.0 window strings in 25 languages
- kind: i18n
- logged: v0.68.0 · 2026-12-15

Every string the 0.68.0 window passes to `t` or `plural` (the titlebar's menus and window buttons, the desktop titlebar setting, the Providers, Termux agents and Ollama tabs, FormSlot status), 38 keys, in each of the 25 languages besides English.

## after v0.68.0 · Vite 8.3.8, no version change {#vite-8-3-8}

- refers-to: package.json :: `devDependencies.vite`; package-lock.json; ../NOTICES.md (all three written by npm and `go run ./tools/notices`, not by hand)
- kind: fix
- logged: after v0.68.0 · 2026-12-17

GHSA-p4f5-76q4-ffq7 (critical): Vite 8.3.0 to 8.3.6 lets a dev server exposed to the network run code sent to it, and `npm audit` failed CI on 8.3.3. Vite moves to 8.3.8, now an exact pin (`npm install --save-exact vite@8.3.8`) in place of `^8.3.3`; 8.3.8 is the newest 8.3 release, so the window stays on the minor it was built and checked with. The dev server was never exposed (`server.host` is false). Vite's runtime helpers are in the client bundle, so NOTICES.md was regenerated by `make build` (`go run ./tools/notices`): the Vite row and section name 8.3.8, and the bundled-dependency licence list of the 8.3.8 package no longer carries `@vercel/detect-agent`. The lockfile also moves rolldown 1.2.12 to 1.2.19 and @rolldown/pluginutils 1.0.1 to 1.1.2. Checked: `npm ci`, `npm audit --audit-level=low` (0 vulnerabilities), `make check`, `make build`, the cross-compile, the smoke, `go run ./tools/notices --check`.

## v0.69.0 · everything on a page that looks editable is editable {#pages-editing-0-69}

The owner's request of 2026-12-17: anything in a board, tab or page that a person can edit must actually be editable. Every item of the page header, the row page's properties block, every block type, the block menu and slash commands, the sidebar, the tab strip, the breadcrumbs, Templates, the Library and the settings fields was tried with mouse and keyboard in headless Chrome against a real server. The header (title, icon, cover, description, comments), the properties block (every value type, property names through Edit property, Add a property), text blocks, lists, to-dos, toggles, quotes, callouts (icon and colour), code (language), tables, columns, page links and the settings fields worked. The entries below are the ones that did not.

### src/extensions/blocks/handle.ts · the block handle on images, files, dividers, link cards and embeds
- refers-to: src/extensions/blocks/handle.ts :: `track`, `menu`, the `follow` listeners; src/styles/editor.css :: `.doc-body hr::after`
- kind: fix
- logged: v0.69.0 · 2026-12-17

`track` found the block under the pointer by resolving the position after `hit.inside` and asking `blockAt` for its block. For a leaf block at the top level (image, video, audio, file, divider, link card, embed, table of contents, equation) that position is in the document itself, so `blockAt` returned nothing and the handle never appeared: the Caption entry the menu has for media, Delete, Duplicate and Move were out of reach by mouse. A block atom under the pointer is now the block. Turn into is left out of the menu of an atom, which has no text to turn: its entries move the caret to the nearest text and would act on a neighbouring block. An embed is an iframe, whose pointer moves the page never sees, so the handle also follows the pointer in the 72 px to the left of the text column; a divider is 1 px tall, so `hr::after` widens its hit area into its own margins without changing the layout.

### src/extensions/blocks/blockedit.ts · Replace, Rename and Edit link in the block menu
- refers-to: src/extensions/blocks/blockedit.ts :: `replaceMedia`, `renameFile`, `editUrl`, `relink`; src/extensions/blocks/handle.ts :: `menu`; src/extensions/blocks/media.ts :: `upload`, `dims`, `nodeFor` (now exported); src/extensions/blocks/links.ts :: `refetchBookmark`; src/styles/editor.css :: `.media[aria-busy]`, `.file[aria-busy]`
- kind: fix
- logged: v0.69.0 · 2026-12-17

A picture, video, audio clip or file could only be deleted and added again, a file's shown name could not be changed, and a link card or embed kept its address forever. The block menu now has Replace (picks one file, uploads it, swaps the node in one transaction that keeps the block id and the caption, so links to the block and comments stay), Rename for a file, and Edit link for link cards and embeds (a link card is reset and fetched again; an address with an embed provider becomes an embed, and an embed address that cannot be framed becomes a link card, as when it was first added). Each is one undo step. The module is loaded when the entry is picked and gets the editor's helpers passed in rather than importing them, because importing media.ts or links.ts from a lazy chunk made rolldown split the editor's start chunk into three.

### src/extensions/blocks/linkedit.ts, formatbar.ts, index.ts · changing a link's address
- refers-to: src/extensions/blocks/linkedit.ts :: `editLink`; src/extensions/blocks/formatbar.ts :: `editLink`; src/extensions/blocks/index.ts :: `editor.link`
- kind: fix
- logged: v0.69.0 · 2026-12-17

The link button and Ctrl or Cmd plus K on text that already had a link removed it at once, so the only way to change an address was to remove the link and make it again, and with the caret inside a link Ctrl plus K opened Search. Now the prompt opens with the current address: Save changes it, an empty field removes it, in one undo step. With no selection, the caret inside a link selects the whole link first. The command's `enabled` accepts a caret inside a link. The prompt code loads on first use.

### src/extensions/blocks/triggers.ts · slash commands that ask for an address
- refers-to: src/extensions/blocks/triggers.ts :: `pick`
- kind: fix
- logged: v0.69.0 · 2026-12-17

Picking Link card, Embed or Media from a link in the slash list opened its address prompt and then gave the focus straight back to the page, so the address was typed into the page and the prompt waited unseen. The editor takes the focus back only when the entry did not move it.

### src/ui/page-view.ts, src/extensions/database/rowprops.ts · Viewing and Suggesting are read-only all the way up
- refers-to: src/ui/page-view.ts :: `viewing`, `writable`, `paint`; src/extensions/database/rowprops.ts :: `lock`, `RowPropsHandle`
- kind: fix
- logged: v0.69.0 · 2026-12-17

Viewing says "Read without changing anything", but only the blocks stopped: the title, description, icon, cover, tags and every value in a row page's properties block stayed editable. While a person who can edit has picked Viewing or Suggesting, the header is read-only and the properties block is locked (no editors open, Add a property is hidden), with the read-only look the page already has for readers. Switching back unlocks both in place. The cover no longer carries `aria-hidden` while it holds the Change cover and Remove buttons.

### src/ui/page-actions.ts, tree.ts, topbar.ts, library-view.ts, pickers.ts · icons from the sidebar, the Library and the page menu
- refers-to: src/ui/page-actions.ts :: `PageMenuHandlers.icon`, `choosePageIcon`, `setTemplate`; src/ui/pickers.ts :: `pickPageIcon`, `pickTeamIcon`, `IconPickerOptions.upload`; src/ui/tree.ts :: `menuFor`, `teamMenu`; src/ui/topbar.ts :: the page menu; src/ui/library-view.ts :: `rowMenu`
- kind: fix
- logged: v0.69.0 · 2026-12-17

A page's icon could only be changed from its own header, and a shared space's icon, which the sidebar shows, could not be changed anywhere. The page menu (sidebar, the more button) has Add icon or Change icon, opening the picker at the row; a shared space's menu has the same for its managers, through `PATCH /api/teamspaces/{id}` and without Upload picture, since the server takes only icon names there (`upload: null` hides it). Library rows had no menu at all: a right click, the Menu key or Shift plus F10 opens the page menu there, with Rename, Move to trash and its Undo. The header's own icon button goes through the same `choosePageIcon`, whose picker code is in the lazy pickers chunk.

### src/ui/tab-drag.ts, topbar.ts · reordering tabs
- refers-to: src/ui/tab-drag.ts :: `mountTabDrag`; src/ui/topbar.ts :: `paintTabs`; src/engine/index.ts :: `moveTab` (unchanged); src/styles/pages.css :: `.tab.is-dragging`
- kind: fix
- logged: v0.69.0 · 2026-12-17

The engine has had `moveTab` since tabs came in, but nothing called it. Dragging a tab past the middle of its neighbour moves it (the nodes are moved by `paintTabs`, not rebuilt), and Ctrl or Cmd plus Shift plus Left or Right moves the focused tab; the order is kept like the tabs themselves. A drag never opens the tab it drops. The module loads the first time the strip is shown.

### src/ui/topbar.ts · the breadcrumb's ellipsis
- refers-to: src/ui/topbar.ts :: crumbs `click`, `paintCrumbs`; src/styles/shell.css :: `.crumbs__item[data-kind="gap"]`
- kind: fix
- logged: v0.69.0 · 2026-12-17

Below three levels the path shows the first page, an ellipsis and the last two; the ellipsis was a button that did nothing, so the pages it stands for could not be reached from the path. It opens a menu of those pages now, is labelled for screen readers and has a pointer.

### src/ui/templates-dialog.ts · editing a workspace template
- refers-to: src/ui/templates-dialog.ts :: `openDetail`, `editBtn`, `stopBtn`; src/ui/page-actions.ts :: `setTemplate` (returns whether it worked)
- kind: fix
- logged: v0.69.0 · 2026-12-17

A page saved as a template leaves the sidebar, and the toast sends the person to Templates, where the gallery offered only Use this template: there was no way back to the page to change it. A workspace template's detail now has Edit template, which opens the page with its template banner, and Stop using as a template, which makes it a normal page again and takes its card out of the gallery in place. Both show only when the server says the person can edit it (`can_edit`).

### src/i18n/*/34-pages.json · the new strings in 25 languages
- kind: i18n
- logged: v0.69.0 · 2026-12-17

File name, Edit link, Pages above this one and Edit template, in each of the 25 languages besides English. The other labels these changes use (Replace, Rename, Save, Change icon, Add icon, Paste a link, Stop using as a template, the trash toast) were already in every catalog. The file is named `34-pages.json` rather than `34.json` so it cannot collide with another branch of the same release; the catalogs merge in name order.

## v0.69.0 · what looks editable in a database view is editable {#views-editing-0-69}

The owner's ask: anything in a board, tab or page that a person can edit must actually be editable. This part covers every database view (table, board, list, gallery, calendar, timeline, chart, dashboard, heatmap, graph, map, feed, form). Tags (their colours, names, custom colours and hiding No tag) and the page itself were other parts of the sprint and are not touched here.

### src/engine/collections.ts · a view change is saved before the view asks again
- refers-to: src/engine/collections.ts :: `CollectionStore.updateView`, `viewSaved`, `viewWaiters`, `apply`, `patchSessions`; `QuerySession.load`
- kind: fix
- logged: v0.69.0 · 2026-12-17

`updateView` applied the change locally, which made the open view call `session.load()` at once, and sent the PATCH a tick later (or after its debounce). The query reached the server first and was answered with the old settings, so a sort, filter or group change could come back in the old order and only correct itself on a later refresh; a dragged board column jumped back. The view's pending edit is now recorded before the local change is applied, and `QuerySession.load` waits on `viewSaved(viewId)`, which resolves when the last PATCH of that view has answered (or at once when none is pending, which is also the case for people who change a view only for themselves). Every waiter is released together, so a load never hangs on a PATCH whose timer a newer edit replaced.

The page's first query (`firstPages`, used for 15 seconds after the page opens) is dropped on any collection event or local row write: switching to a view a few seconds after editing a row in another view used to paint that view from the stale first page.

### src/extensions/database/editors.ts, surface.ts, board.ts · Escape cancels, closing saves
- refers-to: src/extensions/database/editors.ts :: `textEditor`, `editOption`; src/extensions/database/surface.ts :: `viewMenu` Rename; src/extensions/database/views/board.ts :: Set a limit
- kind: fix
- logged: v0.69.0 · 2026-12-17

The window's Escape binding runs in the capture phase and closes the top layer before the field sees the key, so a cell editor's `cancelled` flag was never set and Escape committed what had been typed. The text field carries `data-own-keys=""`, which tells the keymap to leave every key to it; Escape now cancels and Enter or a click elsewhere commits. The view rename and the group limit saved only on Enter and dropped the text on a click elsewhere; both save when their panel closes, and Escape puts the old value back first.

`editOption` saved each change against the property as it was when the panel opened, so renaming an option and then picking a colour put the old name back. It now keeps the changes made in the panel and applies them to the latest copy of the property each time.

### src/extensions/database/cells.ts · cells follow a renamed or recoloured option
- refers-to: src/extensions/database/cells.ts :: `sigOf`
- kind: fix
- logged: v0.69.0 · 2026-12-17

A cell repaints only when its signature changes, and the signature held the number of options, not their names or colours, so after a rename every select, status and multi-select cell kept the old chip until the page was reopened. The signature now carries the name and colour of each chosen option.

### src/ui/page-view.ts · Copy link to view opens that view
- refers-to: src/ui/page-view.ts :: `prepareDb`
- kind: fix
- logged: v0.69.0 · 2026-12-17

Copy link to view writes `/p/<database>?v=<view>`, but a full-page database ignored `v` and opened the last view used on that device. `prepareDb` passes it as `viewId`. A one-line change in a file the page part of the sprint also owns.

### src/extensions/database/views/board.ts · board columns renamed, recoloured, added and reordered
- refers-to: src/extensions/database/views/board.ts :: `newGroup`, `dragColumn`, `groupSig`, `optionGroups`, the column menu; src/styles/database.css :: `.board__addgroup`, `.board__coldrop`, `.board[data-design]`
- kind: feature
- logged: v0.69.0 · 2026-12-17

A column of a select, status or multi-select board is an option, but its menu offered only collapse, hide and limit. It now starts with Rename or recolour, which opens the same option editor as the cell's. Add a group, after the last column, adds an option with the next colour (a status option goes under To do). Dragging a column's header (designers only, grab cursor) moves it and saves the view's group as `sort: "manual"` with `order`, which the server already honoured but nothing in the window ever wrote; the Manual choice in the Group panel now has an order to follow. The column moves in place on drop and the indicator is a fixed line in the overlay, so nothing shifts while dragging. Grouping by status group (To do, In progress, Complete) has no options to edit and shows none of this.

A schema change reached the board only as a repaint, so a new or renamed option did not show as a column until the page was reopened. Table, board, list and gallery compare `groupSig` (the group and sub-group properties' id, type, name and options) and reload their rows when it changes.

### src/extensions/database/views/board.ts, list.ts · edit on the card in every card view
- refers-to: src/extensions/database/views/board.ts :: `cardEditor`, `editButton`, `paintCard`; src/extensions/database/views/list.ts :: `item`, `paintItem`, the click, keydown and pointerdown handlers; src/styles/viz.css, database.css :: `[data-editing]`, `[data-empty]::before`, `[data-readonly]`
- kind: feature
- logged: v0.69.0 · 2026-12-17

Board cards had Edit on the card, but a card shows only the properties that have a value, so an empty one could not be filled from the card. While a card is being edited it shows every property the view shows on cards, the empty ones as their name in faint text, and read-only ones without the hover. The editing logic moved into `cardEditor`, which the board, the list and the gallery share, so list rows and gallery cards get the same pencil, the same in-place editors and the same Escape and click-away behaviour. Turning edit mode on or off repaints only that card.

List rows and gallery cards can be dragged to reorder (rows move through `moveRow` with `before_id` or `after_id`; with a sort on the view only the group changes). In a grouped list or gallery a row dropped in another group takes that group's value, as on the board. The drop mark is a fixed line in the overlay and the row moves in place on drop.

### src/extensions/database/views/table.ts · group headers and read-only columns
- refers-to: src/extensions/database/views/table.ts :: `.tbl__gedit`, `.tbl__hlock`, `data-readonly`; src/styles/database.css :: `.tbl__gedit`, `.tbl__hlock`, `.tbl__cell[data-readonly]`
- kind: feature
- logged: v0.69.0 · 2026-12-17

A grouped table's group header has a more button (on hover, always on touch) that renames or recolours the option. Formula, rollup, created and edited time and by, and ID cells looked exactly like the cells around them and did nothing when clicked; they now have a default cursor, muted text, a thin grey outline in place of the accent when selected, and a lock in the column header whose tooltip says the value is calculated. Button cells keep their button.

### src/extensions/database/views/calendar.ts, timeline.ts, map.ts · keys, undated items and the map card
- refers-to: src/extensions/database/views/calendar.ts :: grid keydown; src/extensions/database/views/timeline.ts :: el keydown, `placeUndated`, `pinUndated`; src/extensions/database/views/map.ts :: `fillCard`; src/styles/charts.css :: `.mapv__cardprop`
- kind: fix
- logged: v0.69.0 · 2026-12-17

Calendar and timeline bars take focus but Enter did nothing; it opens the page, as a click does. A timeline item without a date is drawn at the left edge, but its position was taken before the timeline scrolled to today, so it sat off screen; it now follows the horizontal scroll. Dragging it sideways gives it a start date at the drop point. The map's page card listed properties as text; each one that can be edited opens its editor when clicked (the place too, so a pin can be moved by typing new coordinates).

### src/i18n/*/34-views.json · the new strings
- kind: i18n
- logged: v0.69.0 · 2026-12-17

Rename or recolour, Add a group, and the read-only tooltip, by hand in each of the 25 languages. The file is named 34-views.json rather than 34.json so it cannot collide with another part of the same release; the build merges every JSON file in a language folder in name order.

### How it was checked
A real database with every property type (text, number, select, multi-select, status, date, checkbox, URL, email, phone, person, relation, formula, rollup, created time, files, place, ID) and one view of each of the 13 types, driven in headless Chrome through Python Playwright with mouse and keyboard: cell edits of each type, Escape and Enter, renaming a view by clicking away, column rename and recolour, Add a group, column drag, card edit with an empty property, a card dragged between columns and read back in the table, list and gallery edit and drag with the order read back in the other view, calendar Enter, an undated timeline item placed, a map card edit, a table group renamed with the cells following. The option renames, colours, the new option and the column order were read back after a server restart. A sort change and the table group rename ran with the CPU throttled 4x while a mutation observer counted removed rows, cards, groups and columns (0, rows and columns are moved in place), with a layout shift of 0; the column drag was read right after the drop and again after the reload, and holds the new order without the old one coming back.

## v0.69.0 · tags: colours that stay, rename, custom colours, the empty group {#tags-0-69}

### src/engine/pages.ts, src/ui/tree.ts, src/ui/page-view.ts · a tag colour that stays
- refers-to: src/engine/pages.ts :: `previewTagColor`, `setTagColor`, `cleanTag`; src/ui/tree.ts :: `tagColorFor`, `paintTag`, `tagChipMenu`, the `.tag-cloud` contextmenu branch; src/ui/page-view.ts :: `tagMenu`, `paintTags`
- kind: fix (tester, Discord: "I can't seem to edit the tag's color")
- logged: v0.69.0 · 2026-12-18

The window was right and the server forgot. Picking a colour set it in the store at once (the chip turned), the PUT stored it, and the server's `tags` event made every window reload the colour list; that list was built from the page tree, which leaves out database rows, so a tag carried only by rows (the tester's #Character-Design on "Boxhead Artwork", a Task Database row) came back with no colour and the chip and the sidebar fell back to the automatic one. The fix is on the server (internal/HASHOUT_LOG.md #tags-0-69); the window keeps its optimistic paint. `setTagColor` now goes through `previewTagColor`, the one place that changes the colour map and emits `tags`, and takes the colour to restore on failure, so a picker drag that previewed colours restores the colour from before the drag, not the last preview. `cleanTag` is on the store too, so lazy chunks normalise names without importing page-view.

### src/ui/tag-menu.ts · one tag menu, rename, merge, commands
- refers-to: src/ui/tag-menu.ts :: `openTagMenu`, `tagColourEntries`, `customTagColour`, `renameTag`, `askRenameTag`, `registerTagCommands`; src/ui/shell-extras.ts :: `mountShellExtras`
- kind: feature (tester: "edit the tag's name"; owner: everything that looks editable is editable)
- logged: v0.69.0 · 2026-12-18

The page chip's menu and the sidebar's Tags list (right-click, or the context-menu key) open the same menu, loaded on first use so it stays out of the start bundle: Show pages tagged (Clear filter when it is the sidebar's active filter), Colour (Automatic, the ten presets, Custom), Rename tag, and on a page Remove tag. Rename asks for the name with the same cleaning as a new tag (`cleanTag`; the hint shows the cleaned name), asks before merging into a tag that already exists (the server's `tag_exists` answer also leads to the question, for a tag only rows carry), then applies the server's answer to the pages it names and moves the colour before the call, so the live page events that follow already paint the new name in its colour. The sidebar's active filter follows the rename. A rename that skips pages the person cannot edit says how many. `tags.rename` and `tags.color` join the command catalogue from the lazy shell-extras chunk (as `nav.back` does), hidden from the palette, so `form-md cli run tags.rename tag=A to=B` and `window_command_run` reach them. There is no window undo for page header edits; agents get one undo step through `undo_run`. With the page part of this release, the chip menu offers Colour, Rename tag and Remove tag only while the page is writable, which Viewing and Suggesting now turn off (#pages-editing-0-69).

### src/ui/colour/ (maths, views, store, picker, swatch, index), styles/colour-picker.css · the colour picker from FormVis
- refers-to: src/ui/colour/picker.ts :: `Picker`, `openColourPicker`, `colourPickerOpen`, `closeColourPicker`, `PickerOptions.restore`, `PickerOptions.onCancel`; src/ui/colour/swatch.ts :: `colourSwatch`; src/ui/colour/store.ts :: `KEY` (`formmd.colourPicker`)
- kind: feature (tester: "complete customization in colors")
- logged: v0.69.0 · 2026-12-18

Ported from FormMorpheus 0.89.0 (frontend/src/ui/colour, its HASHOUT `0.89.0 · the colour picker from FormVis`), which took it from FormVis; same author, Apache-2.0, credited in NOTICES.md through tools/notices. Kept: the wheel (hue ring and turning triangle), the field with its strip along any of nine components, the HSB, RGB, Lab and Gray slider sets, hex, alpha (off unless asked for), recent and saved colours, the header drag, the card built once and patched in place with canvases painted at most once a frame. Changed for form.md: the DOM helpers are local (`el`, `q`, `setVar`) with form.md's `setAttr`, `setText` and `byId`; every word goes through `t`; the tokens are form.md's (`--surface-2`, `--shadow-pop`, `--radius`, `--border`, `--accent-wash`, `--focus`), the checkerboard is mixed from `--text`, and the card sits at `--z-popover` in `#overlay-root`, opened as a non-modal layer (`openLayer`) so a press outside closes only the picker and a menu or panel under it stays; `data-own-keys=""` keeps the keymap out while focus is in the card, whose own Escape puts the opening colour back. Dropped: the canvas eyedropper fallback (form.md has no pictures to sample), so the eyedropper button shows only where the browser has `EyeDropper`. `restore` lets a host say which value Escape gives back when it is not a hex (a preset name); `onCancel` lets a host undo by itself. `colourSwatch` is there for the other areas to use; nothing uses it yet.

### src/ui/dom.ts, styles/pages.css, styles/database.css · custom colours, readable in both themes
- refers-to: src/ui/dom.ts :: `isCustomColour`, `paintTint`; styles/database.css :: `[data-color="custom"]`, `.opt[data-color="custom"]`, `.opt-swatch[data-color="custom"|"any"]`; styles/pages.css :: `.tag-chip[data-color="custom"]`, `.tag-dot[data-color="custom"|"any"]`
- kind: feature
- logged: v0.69.0 · 2026-12-18

A colour is either a preset name, painted as before through `data-color`, or `#rrggbb`. `paintTint` sets `data-color="custom"` with `--custom` and `--custom-ink` on the node and changes nothing when the colour is the same, so a repaint never touches the DOM. The generic `[data-color="custom"]` rule feeds `--oc` and `--tint`, so every place that already mixed an option or tag colour (board columns, option chips, the form choices) takes a custom one with no change. A custom chip is the solid colour with ink picked by contrast: luminance through a 2.2 gamma against 0.179 (the point where black and white give the same contrast), dark ink above it, white below. Old files keep their preset names; nothing is migrated. paintTint lives in dom.ts because dom.ts is already in a chunk the start page shares with the lazy views; a module of its own became a 26th start file.

### src/extensions/database/{cells,editors,propedit,formrender,toolbar}.ts, views/board.ts · options and the empty group
- refers-to: cells.ts :: `optionChip`; editors.ts :: `editOption` (Custom); propedit.ts :: `optionsEditor` (Custom in the colour select, the swatch opens the picker); formrender.ts :: the choice labels; toolbar.ts :: `openGroupPanel` (the hide-the-empty-group switch); views/board.ts :: the column menu entry and `paintTint` on columns; engine/types.ts :: `Grouping.hide_none`
- kind: feature (tester: "completely hide the 'No tag' in views")
- logged: v0.69.0 · 2026-12-18

Select, multi-select and status options take Custom under the presets where their colour is chosen (the option editor and the property's option list). The option editor is the one the views part opens from a board column and a table group header (#views-editing-0-69), so Custom is there too, and a custom colour picked after a rename in the same panel keeps the new name, because `editOption` keeps the panel's changes. The group panel of a table, board, list or gallery has a switch to leave out the group for rows with no value, saved in the view's grouping as `hide_none`; on a board, the empty column's menu has the same entry, after Hide group. Found while checking it: a view change saved its config and ran the query at the same moment, so the query could reach the server before the PATCH and come back with the old groups (Hide group only looked right because a later reload happened to query again). The views part fixed the same race: `QuerySession.load` waits on `viewSaved` until the view's last PATCH has answered. The tags branch had its own fix (a refresh of the view's sessions once the PATCH landed); in the 0.69.0 merge it was dropped in favour of the views one, so there is one mechanism and a config change queries once, not twice.

### src/i18n/*/34.json · the 0.69.0 window strings in 25 languages
- kind: i18n
- logged: v0.69.0 · 2026-12-18

37 keys, written by hand in each of the 25 languages besides English: the picker's words (views, components, slider names, hex, recent and saved colours, their hints), Rename tag and its dialog, the merge question, the message for pages that keep the old name, the hide-the-empty-group switch and Tag colour. The empty group's switch reads "the group without {name}" in each language, because the board's own label for that group ("No" and the property) comes from the server in English.

## v0.69.0 · the three editing parts together {#editing-0-69-0}

### src/extensions/database/editors.ts · the option editor shows its colours
- refers-to: src/extensions/database/editors.ts :: `editOption` (the `colors` list); src/styles/panels.css :: `.menu`, `.menu__list`
- kind: fix
- logged: v0.69.0 · 2026-12-18

Found while checking the merged branch in headless Chrome. `editOption` put its colour entries in a `div.menu`, and `.menu` is the floating menu: `position: fixed` and `opacity: 0` until a menu opens it with `is-visible`. Inside the option panel nothing does, so the list sat invisible at the panel's corner and the panel showed only the name, Delete option and an empty Colour heading. Scripted clicks still reached the entries (a browser driver counts an element with opacity 0 as visible), which is why the views and tags checks passed. This was already so in 0.68.0 for the Edit button on an option in a select cell; in 0.69.0 the same panel is Rename or recolour on a board column and a table group header, and holds Custom, so the list is now a `div.menu__list`, the in-flow list every menu already uses, and the ten colours and Custom show under Colour. The panel scrolls when the window is short, as before.

### src/engine/collections.ts · one wait for a view's saved config
- refers-to: src/engine/collections.ts :: `CollectionStore.updateView`, `viewSaved`; `QuerySession.load`
- kind: decision
- logged: v0.69.0 · 2026-12-18

The views part and the tags part each fixed the race in which a view's query reached the server before its PATCH: views by making `QuerySession.load` wait on `viewSaved` (#views-editing-0-69), tags by refreshing the view's sessions once the PATCH answered (#tags-0-69). Kept: the views one, because it stops the stale query from being sent at all, covers every caller of `load`, and releases every waiter together. The tags refresh is not in the release; with both, every config change would have queried the server twice. Hiding the empty group goes through `saveConfig` and `updateView` like any other view change, so it is covered.

## v0.70.0 · the 0.69.0 follow-ups {#editing-followups-0-70}

The known follow-ups that BUILD_NOTES.md listed for 0.69.0, fixed in one release.

### src/engine/collections.ts · undo and redo for database edits
- refers-to: src/engine/collections.ts :: `CollectionStore.record`, `undo`, `canUndo`, `forget`, `recordSchema`, `position`, `restoreRows`, `refreshCol`; `setValue`, `updateView`, `schema`, `moveRow`, `createRow`, `deleteRows`; src/extensions/database/index.ts :: `db.undo`, `db.redo`; src/ui/titlebar.ts :: the Edit menu; src/extensions/database/views/board.ts :: the card drop passes `prior`
- kind: feature (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

Nothing on the server could be reused. `undo_run` reverts an agent run from inverse records the MCP tools write as they go (internal/agentrun); the window's writes go through REST and record nothing, and a run is a task, not a gesture. The window already knows the state before each write, so the history lives in `CollectionStore`, where every database write passes: each write records a step with a function that puts the old state back and one that applies the new one again. A cell keeps its old value, a view setting the old name, type or config, a row create is undone by trashing the row and redone by restoring it (`POST /api/pages/{id}/restore`), a row delete the other way round, a row move by moving it back next to its old neighbour in its group (the board computes that position before it moves the card on screen and passes it in), and a schema change by its inverse operations in reverse order. A deleted property comes back under its own id with `restore: true` on the add (internal/HASHOUT_LOG.md #editing-followups-0-70), so its values, which stay in the rows, come back with it. Changes that lose data on the server cannot be put back that way: a type change converts values, removing an option clears it from cells, and a two-way relation's pair is dropped; those clear the history of that database instead of leaving a step that would restore only half.

One step per gesture: a step with the same target (a cell, a view, the same properties) recorded within a second of the last one is merged into it, keeping the first undo and the last redo, so a date picked in several clicks or a column dragged wider is one step. A step that writes nothing new (the same value again) is not recorded. While a step is undone or redone nothing is recorded, steps run one after another, and a failed one reports its error and is dropped. 100 steps are kept; the history ends with the window.

`db.undo` (Mod+Z) and `db.redo` (Shift+Mod+Z, Mod+Y) are bound in the view scope without `whileTyping`, so they act when the focus is in a database view or a row's properties and not in a text field, whose own undo works as before; in the page editor `editor.undo` ranks higher and wins, so undo follows the focus as page edits already do. They are enabled while a database is on screen and there is a step to undo, and the Edit menu lists them after the page's Undo and Redo, which it shows only while the editor can take them. Database edits made by agents still undo through their run.

### src/engine/collections.ts, client.ts · group labels in the window's language
- refers-to: src/engine/collections.ts :: `groupLabels`, `QuerySession.apply`; src/engine/client.ts :: `collections.chart`; src/engine/types.ts :: `GroupLabel`
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

The server's labels for the empty group, checkbox groups and status groups now come with `label_key` (and the property name in `label_arg` for the empty group). `groupLabels` replaces the label with the translated one wherever results arrive, a query (including lanes and their groups) and a chart, so every view, the board's hidden-group list, chart axes and legends follow without a change of their own. The English `label` is still sent for agents and older windows. Date, number and true or false group labels are still English (not in the follow-up list).

### src/extensions/database/views/shared.ts, table.ts, list.ts, board.ts · collapsed groups saved with the view
- refers-to: src/extensions/database/views/shared.ts :: `folded`, `toggleFold`; table.ts, list.ts :: `collapsed`; board.ts :: `collapsedLanes`
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

Collapsed table and list (and gallery) groups were a Set in the renderer and collapsed board lanes another, so both were gone when the view was opened again. They are read from the view's layout, `collapsed_groups` and `collapsed_lanes`, and toggled through `saveConfig`, as the board's folded columns already were (`layout.collapsed`). People who cannot change the view keep the collapse for the session only, as with every other view setting. Layout is not part of `configKey`, so a toggle repaints the group in place and queries nothing.

### src/extensions/database/propedit.ts · a property name saves on click elsewhere
- refers-to: src/extensions/database/propedit.ts :: `openPropertyEditor` (`onClose`, the name field's Escape)
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

Closing the property editor without Done dropped a new name. When it closes, a changed name or description is saved against the latest copy of the property. Only those two text fields: a changed type or option list can convert or clear values, so it still waits for Done. The name field carries `data-own-keys=""` so its Escape reaches it first: it puts the old name and description back, then closes. Done still saves everything and does not save twice.

### src/engine/pages.ts · the sidebar's Tags list from the server
- refers-to: src/engine/pages.ts :: `tagList`, `retag`, `seedTags`, `tagCounts`, `put`, `drop`, `apply`
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

`tagCounts` counted tags on the pages the window had loaded, which leaves out database rows, so a tag only rows carried was missing from the list. The server's tag list (boot and `GET /api/workspaces/{id}/tags`), which counts rows since 0.69.0, is kept with the colours and is the list; a tag on a loaded page that the server list does not have yet is added from the pages, so a new tag shows at once. The list is fetched again 600 ms after a loaded page's tags change, a tagged page leaves, or a row page that is not loaded changes. Show pages tagged still lists only loaded pages, so a tag carried only by rows lists no pages there.

### src/extensions/database/views/chartdraw.ts, graph.ts, src/ui/dom.ts · custom colours in charts and the graph
- refers-to: chartdraw.ts :: `paintSwatch`; graph.ts :: the node fill, `paintLegend`, `assignExt`; src/ui/dom.ts :: `paintTint` (takes SVG elements)
- kind: fix (BUILD_NOTES 0.69.0 follow-up)
- logged: v0.70.0 · 2026-12-18

Charts set `data-color` to the option's colour and the graph looked it up among the preset names, so `#rrggbb` matched no rule and drew the default colour. Chart marks with a custom colour go through `paintTint` (`data-color="custom"` and `--custom`, the rule from 0.69.0) and drop the palette index; a mark that changes back to a preset clears it. Graph nodes fill with the hex itself, the legend dot uses `paintTint`, and a custom colour's hue counts as taken when linked databases are given their tones.

### src/main.ts, src/ui/tree.ts · room in the start bundle
- refers-to: src/main.ts :: `loadTrash`; src/ui/tree.ts :: `openTeamspaceDialog`
- kind: perf
- logged: v0.70.0 · 2026-12-18

The start bundle was 271.9 KB of 272 KB. The Trash view now loads like the Library: on the trash route, or when the window is idle 4 s after start; the shared space dialog loads when it is opened. With everything in this release the start bundle is 271.5 KB in 25 files (format.ts is now its own small start file, shared with the Trash chunk), so the budget stays at 272 KB.

### src/i18n/*/35.json · strings
- kind: i18n
- logged: v0.70.0 · 2026-12-18

No {name}, Undo database edit and Redo database edit, and the six messages of the files cell editor that 0.62.0 added without catalog entries (uploading, skipped, added one, added some of, added with skipped, and the plural of added), by hand in each of the 25 languages. Checked, Unchecked, To do, In progress and Complete were already in every catalog.

### How it was checked
A server from this tree with a fresh data folder, driven in headless Chrome (Python Playwright, de-DE): the server's keys on checkbox and select groups; the table's German group labels; a collapsed table group and a collapsed board lane read back after a reload; Mod+Z and Shift+Mod+Z on a view setting, a cleared cell, a new row and its restore, a property rename and a deleted property with its values, each read back from the API; the rename saved by a click elsewhere and dropped by Escape; a chart bar, a graph legend dot and a published board column in a custom colour with the page's CSP intact; a tag carried only by a row in the sidebar; the Trash view from its lazy chunk. The cell undo ran with the CPU throttled 4x while a mutation observer counted removed rows and groups: 0.

## v0.71.0 · the family's window {#family-window-0-71}

### src/ui/settings-dialog.ts, wired.ts, styles/panels.css · Settings as two joined panels
- refers-to: src/ui/settings-dialog.ts :: `tabbedDialog`, `overlayDialog`; src/ui/wired.ts :: `wireRail`; src/ui/dialog.ts :: `shell`, `controller`; src/styles/panels.css :: `.dialog--lg`, `.dialog__rail`, `.dialog__wire`, `.dialog__port`
- kind: feature
- logged: v0.71.0 · 2026-12-21

Account, workspace and instance settings share one window, so all three got the family's look: the tabs float in a panel of their own to the left, and a line runs from the chosen tab to a port under the window's head. The rail, wire and port are children of the window, so moving it moves them without a redraw. The path is measured with `offsetTop` and friends, not client rects, so the interface size (page zoom) does not shift it, and it is written only when it changed. Tabs still switch pages, where FormShot scrolls one long page: several admin pages ask the server when they open, and drawing them all at once would ask for everything. The window's place is in `formmd.dialogSpots`, the folded rail in `formmd.prefsRailCollapsed`. Under 900 px the rail shows icons; under 768 px the tabs are the row they were. `tabbedDialog` and `overlayDialog` moved out of `dialog.ts`, which is in the start bundle, into the settings chunk: 270.9 of 272 KB, with this release in it.

### src/ui/menubar-keys.ts, titlebar.ts · the own menubar by keyboard
- refers-to: src/ui/menubar-keys.ts :: `bindMenubar`; src/ui/titlebar.ts :: `fillMenus`; src/styles/shell.css :: `[data-mnemonics]`
- kind: feature
- logged: v0.71.0 · 2026-12-21

FormVis's rules: Alt alone goes to the bar, Alt and a letter or F10 opens a menu, Left and Right walk the menus, letters jump to a row, and with one menu open the pointer opens its neighbour. Alt used with the mouse or another key does nothing. The keys Alt+N and Alt+Up and Down stay form.md's own: no menu begins with N. Not on a Mac, where the menus are the system's.

### src/ui/shell-extras.ts, index.html, styles/shell.css · the sidebar's seam
- refers-to: src/ui/shell-extras.ts :: `mountResize`; index.html `sb-seam`; src/styles/shell.css :: `.sidebar__seam`
- kind: feature
- logged: v0.71.0 · 2026-12-21

The sidebar could be dragged and reset; it now also folds when dragged under 120 px (keeping its width for next time), has the family's arrow on its edge, and takes Home, End, Enter and Shift with the arrows. Limits stay 220 to 480 px: the row of buttons in its head does not fit in the family's 180. The arrow is in index.html so it is there at the first paint.

### src/dock-tour.ts, dock-adapter.ts, extensions/harness/index.ts · the tour once
- refers-to: src/dock-tour.ts; src/dock-adapter.ts :: `firstRun`, `tour`; src/extensions/harness/index.ts `dock.tour`; src/ui/preferences.ts :: `dockGroup`
- kind: fix
- logged: v0.71.0 · 2026-12-21

The dock module marks its tour as seen only when it ends, so a window closed in the middle showed it again. `formmd.dockTour` is set when the tour starts. Whoever finished the tour before keeps the module's own mark and does not see it again. Preferences, Agent dock, shows it again on request.

### src/engine/prefs.ts, ui/theme/tokens.css, ui/preferences.ts · the family's 26 themes
- refers-to: src/engine/prefs.ts :: `DARK_THEMES`, `LIGHT_THEMES`; src/ui/theme/tokens.css `coal`, `cocoa`, `daylight`; src/ui/preferences.ts :: `DARK_LABEL`, `LIGHT_LABEL`
- kind: feature
- logged: v0.71.0 · 2026-12-21

Three were missing. `graphite` and `light` were taken here by other colours, and a saved id must not change what it means, so the family's Graphite is `coal`, its Light is `daylight` and Cocoa is `cocoa`. The names follow the colours: the old `graphite` is GitHub Dark, `night` is NodeMode Dark, and form.md's own `light` reads Warm light. The family's come first in its order, form.md's own Dark, Warm light and light High contrast after them.

### src/i18n/*/36.json · strings
- kind: i18n
- logged: v0.71.0 · 2026-12-21

Nine strings in each of the 25 languages, by hand.

## v0.71.1 · right-click and recordings {#right-click-0-71-1}

### src/ui/browser-menu.ts, main.ts · no browser menu on right-click
- refers-to: src/ui/browser-menu.ts :: `hideBrowserMenu`, `keepsBrowserMenu` (family module, never edited here); src/main.ts
- kind: fix
- logged: v0.71.1 · 2026-12-23

The window is a web page, so a right-click opened the web view's own menu (Back, Refresh, Save as, Print). One listener on the document hides it, in the bubble phase, so form.md's own menus run first and are not affected. It stays only where text is typed: `closest("input")` alone would also keep it on sliders, checkboxes and colour swatches, so those types are listed out. The page's text is contenteditable and keeps it, with spelling. The terminal keeps it because xterm moves its text box under the pointer, so the menu there is Cut, Copy and Paste. Android is skipped: a long press selects text there and no browser menu exists.

A public form (`/form/...`) is drawn by the same `main.ts` but belongs to the visitor, so it is left out, as are published pages (`src/site/`) and the demos on the web. Frames are pages of their own. The diagram renderer is never on screen; extension panels, demos and web embeds are sandboxed or on another address, out of the page's reach. In the desktop app the shell runs the same rule inside them (src-tauri/HASHOUT_LOG.md #right-click-0-71-1); in a browser they keep what the browser gives them. The frame of a PDF file is the web view's own and keeps its menu.

### src/ui/reload-guard.ts, ui/close-guard.ts, extensions/blocks/meeting.ts, main.ts · a meeting recording is not ended unasked
- refers-to: src/ui/reload-guard.ts :: `holdPageWhile`, `isReloadOrBack` (family module, never edited here); src/extensions/blocks/meeting.ts :: `recordingUnsaved`, `process`; src/ui/close-guard.ts :: `guardClose`; src/main.ts
- kind: fix
- logged: v0.71.1 · 2026-12-23

A recording lives in memory (`jobs`) until its transcript is in the page, so a refresh or a closed window lost it. `recordingUnsaved` reads that map and keeps no flag of its own: a job counts while it records, while it is stopped and transcribed, and while it still holds its sound after a failed transcription (Retry and Reset); a finished or reset one is deleted. While one counts, F5, Ctrl+R, Ctrl+Shift+R and Alt+Left (Cmd+R, Cmd+Shift+R and Cmd+[ on a Mac) do nothing to the page, nor does a mouse's Back button (held at `mouseup`: in Chromium, so in WebView2 too, only that event stops it), and leaving it asks. The guard calls `preventDefault` only, so form.md's own Back on Mod+[ still runs: it changes the page inside the window and the recording goes on. `process` clears `busy` when a take came back without sound; before, the job stayed busy, which hid the block's Reset button and would have held the page for good.

Closing the desktop window does not run `beforeunload`, so the shell holds the close (src-tauri/HASHOUT_LOG.md #right-click-0-71-1) and `guardClose` answers. With nothing unsaved it answers `close` at once. Otherwise it sends `ask`, on which the shell brings the window forward (a question in a minimised window is seen by nobody), shows the confirm dialog, and answers `stay` or `close`. It is a chunk of its own, loaded only in the desktop app. `main.ts` hands it `recordingUnsaved`: importing the block from that chunk would split it out of the start bundle's `blocks` chunk, which is near its budget.

### src/i18n/*/37.json · strings
- kind: i18n
- logged: v0.71.1 · 2026-12-23

The two sentences of that dialog in each of the 25 languages, by hand. Close and Cancel were there.

## v0.71.1 · es-toolkit 1.53.2, no version change {#es-toolkit-1-53-2}

- refers-to: package-lock.json :: `node_modules/es-toolkit`; ../NOTICES.md (written by `go run ./tools/notices`, not by hand)
- kind: fix
- logged: v0.71.1, before its release · 2026-12-23

GHSA-mc5p-3gj7-h877 (high) covers `template` in the `compat` part of es-toolkit 1.26.0 to 1.53.0, and `npm audit` failed CI on 1.52.0. es-toolkit comes with Mermaid, which asks for `^1.45.1`, so only the lock file moves. 1.53.2 is the newest release of the first fixed minor. Mermaid takes `memoize`, `merge`, `isEmpty` and `clone` from it and not `template`, so the window was not affected. Its licence text is the same. Checked: `npm ci`, `npm audit --audit-level=low` (0 vulnerabilities), `make check`, `make build` (271.4 KB up front, within 272), the cross-compile, the smoke, `go run ./tools/notices --check`.


## v0.71.2 · work that is kept, and messages that wait for the server {#kept-work-0-71-2}

### src/engine/collections.ts, pages.ts · cells and titles while the server is away
- refers-to: src/engine/collections.ts :: `flushRow`, `sendRow`, `replay`, `settle`, `retryLater`; src/engine/pages.ts :: `flush`, `send`, `setOwner`, `remember`, `release`
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

A lost connection (status 0) and an error of 500 and above mean "later": what was typed meanwhile goes over what was being sent, stays in localStorage and is tried again with a growing wait, up to a minute. A 4xx means "no" for that value only: on a 400 with several values each is sent by itself, so one refused value does not take its neighbours with it. A row with something waiting sends through the outbox, or an older value could arrive after a newer one; `settle` removes only what was really sent. Page edits are kept under `formmd.pageEdits:<user>`.

### src/engine/doc/docs.ts, sync.ts, src/ui/offline-copy.ts · text written offline when the server compacted the page
- refers-to: src/engine/doc/docs.ts :: `mark`, `confirmLater`, `opened`, `keepCopy`; src/engine/doc/sync.ts :: `settled`; src/ui/offline-copy.ts; src/ui/history-dialog.ts :: `docText`
- kind: fix
- kind: warning-context
- logged: v0.71.2 · 2026-12-25

After a compaction the device's copy belongs to an older generation and must be cleared. The device therefore remembers in IndexedDB (`unsent`) whether it holds edits the server never confirmed. Confirmed means that a ping sent after the edit was answered: messages keep their order, so the edit was handled before it. With something unsent the copy goes to the server as a version first and is cleared only when that has worked; when it cannot be stored yet, the page keeps it and opens again five seconds later. `turn` drops answers that belong to an earlier opening. While the copy is stored the page takes no typing, and `write` is emitted so that the mode button follows.

### src/ui/page-actions.ts, topbar.ts · Make private waits for the answer
- refers-to: src/ui/page-actions.ts :: `setVisibility`, `canRehome`; src/ui/topbar.ts `visBtn`
- kind: fix
- logged: v0.71.2 · 2026-12-25

The message came before the server had agreed and did not know what else was open. The request is now sent directly rather than through the page's edit queue, and `still_open` in the answer picks the sentence. Nothing is turned off for the person: a site or a link may be meant to stay. The entries that need full access are hidden for others; the server decides in any case.

### src/ui/auth.ts, session.ts · the way back after sign-in, the week cookie
- refers-to: src/ui/auth.ts :: `nextPath`, `rememberWeek`, `bindSignup`; src/ui/session.ts :: `mountSession`
- kind: fix
- logged: v0.71.2 · 2026-12-25

Browsers drop tabs and line ends inside an address, so `nextPath` refuses control characters and backslashes, as `safeNext` does on the server. `formmd_week` holds the first day of the week the window shows, 0 to 6; the server uses it only when no day is chosen in the settings.

### src/main.ts · room in the start bundle
- refers-to: src/main.ts (`./ui/inbox-view`, `./ui/push`); tools/bundlecheck
- kind: perf
- logged: v0.71.2 · 2026-12-25

The kept edits put the start bundle at 273.6 KB of 272 KB. The inbox view and the answer to a clicked push message are now imported right after the start, not at idle: the inbox view also shows the message of a notification that arrives, so it must be there within moments. The start bundle is 271.7 KB in 25 files. Measure it with the Go version in go.mod: the gzip of Go 1.27 makes the same files about 8 KB larger, and the check then fails although nothing grew.

### src/i18n/*/38.json, 38-private.json, 39-export.json, 39-offline.json, 39-unsaved.json, 40-private-pages.json · strings
- kind: i18n
- logged: v0.71.2 · 2026-12-25

Eight strings in each of the 25 languages, by hand.

## v0.72.0 · citations from FormCite {#formcite}

### src/extensions/blocks/cite.ts, cite-panel.ts · citation and bibliography
- refers-to: src/engine/doc/schema.ts :: `citation`, `bibliography`, `richSpec`, `readList`; src/extensions/blocks/cite.ts :: `CitationView`, `BibliographyView`, `citeKeys`; src/extensions/blocks/cite-panel.ts :: `format`, `connection`, `missingBox`, `citationDialog`, `bibliographyDialog`; src/extensions/blocks/catalog.ts; src/extensions/blocks/index.ts :: `editor.citation`, `editor.updateCitations`, `editor.bibliography`
- kind: feature
- logged: v0.72.0 · 2026-12-25

`format` is the only writer. It sends every citation of the page, with the new or changed one in its place, and writes the answer in one transaction, so one undo takes all of it back. The page can change while FormCite works: if the citations are not the same ones in the same order when the answer comes, it asks again with the new ones, and gives up after six rounds. Positions are read again after the answer, never kept across it. A new citation goes in at the end of the selection, so selected text is never replaced.

The page has one style. There is no page setting for it: the dialogs start from the first bibliography, then the first citation, and each formatting writes the style and language into all of them.

Without FormCite the dialog opens the same way and says why sources cannot be added. An existing citation can still be changed: locators, sources, and its text by hand. It is then marked `stale`, shown by a dotted line, until the next update formats it. "Format only this one" marks it the same way, because its number was made without the others.

A mirrored block is a document of its own with its own editor, so its citations are formatted by themselves.

The start bundle has the nodes and one small view that draws them with the schema's `toDOM`. Three chunks come later: `cite-view.ts` (the tooltip and the words shown for an empty one) with the first citation on a page, `cite-commands.ts` 1.2 s after the start, and the panel when it is opened. `cite.ts` hands the panel `insertBlock` and the commands their two functions: importing them there would split the start bundle's `blocks` chunk.

### vite.config.ts · the `kit` chunk
- refers-to: vite.config.ts :: `codeSplitting`; tools/bundlecheck
- kind: perf
- logged: v0.72.0 · 2026-12-26

The small parts every view uses (dom, icons, form, menu, dialog, i18n and the like) were a file each, split again whenever a new lazy part shared some of them. They are one file now: 17 files up front where there were 25, and each compresses better. `includeDependenciesRecursively` is off, or the chunk would take in what those parts import. The published pages load none of them. Checked: 270.5 KB with Go 1.26.9, the version go.mod names, where 0.71.1 is 271.4. Go 1.27 compresses less and gives 278.6 and 279.5 for the same files, so compare with the version CI uses.

### src/engine/doc/sync.ts · the schema a window has
- refers-to: src/engine/doc/sync.ts :: `SCHEMA_VERSION`; ../internal/doc/conn.go :: `open`
- kind: feature
- logged: v0.72.0 · 2026-12-25

Raise it, and the server's test beside it, whenever a node or mark is added that an older window does not have. Why is in internal/HASHOUT_LOG.md #formcite.

### src/i18n/*/38-citations.json · strings
- kind: i18n
- logged: v0.72.0 · 2026-12-25

46 strings in each of the 25 languages, by hand. "Line" was taken by the chart, so the locator is "Line number".

## v0.72.0 · translation {#translation}

The window's half of contract C4 (`/api/translation`): jobs, segments, memory, terms, files and the worker's state. The server's half is `internal/translation`.

### src/extensions/translation · what loads when
- refers-to: src/ui/shell-extras.ts :: `mountShellExtras`; src/extensions/translation/index.ts :: `mountTranslation`, `translatePage`; src/engine/router.ts :: `parseRoute`; src/engine/index.ts :: `EngineState.translation`; index.html :: `view-translations`, `sb-translations`; ../internal/server/server.go :: `renderDocument`
- kind: feature
- logged: v0.72.0 · 2026-12-26

The start bundle is at its budget, so only four things run at start: the route, the crumb and title, one menu entry, and an import that waits 1.2 s or goes at once on `/translations`. Everything else, the stylesheet included, is a chunk of its own. The route is one string (`at`): empty for the list, `memory`, `terms`, or `<job>/<language>` for the editor. The server sets `data-route="translations"`, or the first paint of a reload would be Home. A `translation` event from the server lands in `EngineState.translation` as a new object each time, so watching that key is the subscription; the engine needs no event bus for one feature.

### src/extensions/translation/vlist.ts · 10,000 segments
- refers-to: src/extensions/translation/vlist.ts :: `VList`
- kind: decision
- logged: v0.72.0 · 2026-12-26

Rows differ in height and 10,000 of them in the page would be over 100,000 nodes. The list keeps only the rows near the window, moves them with `transform`, and keeps the heights in a binary indexed tree, so finding the first row for a scroll position and changing one height are both a few steps however long the list is. Heights start as an estimate from the text length and become exact when a row is first shown; a row above the window whose height turns out different moves the scroll position by the difference, so the text being read stays still (`overflow-anchor` is off, or the browser would correct a second time). Rows that leave are kept and filled again. The active row is pinned: it is never taken out while it is active, so the caret, the undo history and an open input method survive scrolling away and back.

### src/extensions/translation/editor.ts · one text box
- refers-to: src/extensions/translation/editor.ts :: `mountEditor`, `flush`, `activate`; src/extensions/translation/row.ts :: `paintRow`, `markMissing`
- kind: decision
- logged: v0.72.0 · 2026-12-26

There is one textarea, moved into the active row, not one per row. Target text goes in through `execCommand("insertText")` when a suggestion, a placeholder or a term is inserted, because only that keeps the browser's undo. Missing placeholders are marked on the source's own chips, so nothing under the caret changes size while someone types.

A change is applied to the row at once and sent after; per segment one request flies at a time and later changes wait and are merged. The request carries `updated_at`; when the server answers `segment_changed` the text stays in the row, marked Not saved, and Use my text sends it again without the stamp. `ownSave` ignores the server's own announcement of a change this window made; other people's changes refetch the segments and patch only the rows whose `updated_at` moved. The row being typed in keeps its text and its old `updated_at`, so the save that follows is refused and not written over the other person's text; a box that has the focus and was not typed in takes the new text, or leaving it would send the old one back. When the server answers `"page": "kept"`, somebody typed into the translated page: Use my text sends the segment again with `replace`.

A segment confirmed without one of its placeholders is accepted with a warning, not refused: dropping a bold pair is often right, and Check lists it.

### src/extensions/translation/api.ts · term positions
- refers-to: src/extensions/translation/api.ts :: `placeTerms`
- kind: gotcha
- logged: v0.72.0 · 2026-12-26

The server counts term positions in characters of the text with its white space collapsed; the window needs UTF-16 positions in the text as it is. `placeTerms` maps one to the other.

### src/extensions/translation/links.ts · a page and its translations
- refers-to: src/extensions/translation/links.ts :: `mountLinks`
- kind: feature
- logged: v0.72.0 · 2026-12-26

The link comes from `GET jobs?page_id=`, after the page is on screen, so it must not push the text down: the button sits in the top bar, which grows to the left, and the list is the last section of the page, under Linked from.

### src/extensions/translation/shared.ts · CSV out
- refers-to: src/extensions/translation/shared.ts :: `saveTermsCSV`
- kind: decision
- logged: v0.72.0 · 2026-12-26

The server reads terms from CSV and writes TBX only, so the CSV export is made here from the terms list, with the column names the import knows plus the two languages. It starts with a byte order mark, or spreadsheet programs read accents wrongly.

### src/i18n/*/38-translation.json · strings
- kind: i18n
- logged: v0.72.0 · 2026-12-26

159 strings in each of the 25 languages. Slavic plurals use the "Noun: {count}" form for the second half, because `plural` knows only one and other.

## v0.73.0 · translation reuse {#translation-reuse}

### src/extensions/translation/editor.ts, row.ts · filled segments
- refers-to: src/extensions/translation/editor.ts :: `showFilled`, `step`, `advance`, `countSame`; src/extensions/translation/row.ts :: `paintRow`
- kind: feature
- logged: v0.73.0 · 2026-12-28

The server decides what is filled and answers with it; the window paints those rows and offers Undo. Rows with an unsent change of their own are left as they are. Confirm moves past empty segments with the same source, since they are about to be filled and would change under the caret. A filled row is marked with an icon beside the state, not with a line of text under it: the line would make the row taller when the answer arrives and move every row below.

### src/extensions/translation/lookup.ts · Look up
- refers-to: src/extensions/translation/lookup.ts :: `mountLookup`; src/extensions/blocks/cite-panel.ts :: `connectDialog`
- kind: feature
- logged: v0.73.0 · 2026-12-28

It is the last section of the side panel and paints earlier translations before the PDFs, so nothing already on screen moves when an answer arrives. The PDF part is hidden when FormCite can never answer (a server elsewhere) or is neither running nor connected; it says what to do when it was connected before.

### src/extensions/translation/analysis.ts · Word count
- refers-to: src/extensions/translation/analysis.ts :: `openAnalysis`; src/extensions/translation/shared.ts :: `saveCSV`
- kind: feature
- logged: v0.73.0 · 2026-12-28

The table is there from the start and only its numbers are written, also when the switch changes. `saveCSV` puts an apostrophe before a cell that starts like a formula, because page titles are other people's text and a spreadsheet would run it.

### src/extensions/blocks/cite-panel.ts, cite.ts · the language of citations
- refers-to: src/extensions/blocks/cite-panel.ts :: `pageLanguage`, `nearLocale`, `stylePickers`; src/extensions/blocks/cite.ts :: `CiteView`
- kind: fix
- logged: v0.73.0 · 2026-12-28

A citation is copied into a translated page as it was formatted in the source, with the source's locale, and that locale was offered again. When the page is the target of a job and its citations are still in the job's source language, the dialogs now start at the target language; a language somebody chose there stays. FormCite's list is alphabetical, so taking the first locale of a language gave de-AT, es-CL and fr-CA, and simplified Chinese for zh-Hant; `Intl.Locale.maximize` names the usual region.

### src/i18n/*/41-translation-reuse.json · strings
- kind: i18n
- logged: v0.73.0 · 2026-12-28

26 strings in each of the 25 languages.

## v0.74.0 · meetings {#meetings}

### src/extensions/blocks/meeting-record.ts, meeting-tap.ts · recording
- refers-to: src/extensions/blocks/meeting-record.ts :: `Recording`, `Outbox`; src/extensions/blocks/meeting-tap.ts
- kind: decision
- logged: v0.74.0 · 2026-12-29

The worklet turns the sound into 16 kHz pieces and hands over silence for the time the browser delivered nothing, so the place of a word stays right after a tab was asleep. `Outbox` keeps pieces until the server has them and sends them in order. Echo cancellation and noise suppression are on only when a call is shared: in a room they make quiet people sound like somebody else.

### src/extensions/blocks/meeting-panel.ts · the transcript
- refers-to: src/extensions/blocks/meeting-panel.ts; src/extensions/blocks/meeting.ts; src/styles/meeting.css
- kind: feature
- logged: v0.74.0 · 2026-12-29

The panel is its own part, loaded when a page with a meeting block opens, so the start bundle stays where it was. The list keeps its height while lines arrive and changes only the lines the server names. It is below the notes, so what is typed there does not move.

### src/i18n/*/42-meetings.json · strings
- kind: i18n
- logged: v0.74.0 · 2026-12-29

59 strings in each of the 25 languages.

## v0.75.0 · recordings and services {#meeting-services}

### src/extensions/blocks/meeting-files.ts · files and services
- refers-to: src/extensions/blocks/meeting-files.ts :: `pickFiles`, `servicesDialog`
- kind: feature
- logged: v0.75.0 · 2026-12-29

Recordings are decoded in the window and sent as the same small pieces as a live meeting, so the server needs no media tools. Several files become one channel each, named after the file: Zoom's are called audio, the name without spaces and a number. They are taken to start together, which is how Zoom writes them.

The service opens in a window of its own, made in the click itself, because a window opened after an answer is blocked.

### src/i18n/*/43-meeting-services.json · strings
- kind: i18n
- logged: v0.75.0 · 2026-12-29

22 strings in each of the 25 languages.

## v0.76.0 · problems, acceptance, earlier versions {#quality}

### src/extensions/translation/quality.ts, editor.ts · problems
- refers-to: src/extensions/translation/quality.ts; src/extensions/translation/editor.ts :: `recheck`, `refused`, `troubled`
- kind: feature
- logged: v0.76.0 · 2026-12-29

Accepted problems stay in the list, greyed, with the reason and Take back; only open ones are counted. An approval the server refuses opens the Problems filter, so the way to go on is on screen.

### src/extensions/translation/api.ts, labels.ts · what a problem is about
- refers-to: src/extensions/translation/labels.ts :: `findingText`
- kind: fix
- logged: v0.76.0 · 2026-12-29

The window read `args`, the server has always sent `values`. Every message that names the number, tag or term was therefore shown in its general form.

### src/i18n/*/44-translation-quality.json · strings
- kind: i18n
- logged: v0.76.0 · 2026-12-29

15 strings in each of the 25 languages.

## v0.77.0 · saving a translated file {#translation-files}

### src/extensions/translation/deliver.ts · Save the translated file
- refers-to: src/extensions/translation/deliver.ts :: `openDelivery`
- kind: feature
- logged: v0.77.0 · 2026-12-29

The file's own format is first and chosen. The dialog asks the server what would be wrong with the file before it is saved, and keeps room for the answer so the buttons do not move. PDF is offered for a page only, and not for languages the built-in PDF fonts have no letters for.

### src/i18n/*/45-translation-files.json · strings
- kind: i18n
- logged: v0.77.0 · 2026-12-29

10 strings in each of the 25 languages.

## v0.78.0 · projects, parts, programs and call sound {#projects}

### src/extensions/translation/projects.ts, split.ts, parts.ts, people.ts · a team on one translation
- refers-to: src/extensions/translation/projects.ts :: `projectsPanel`, `openProject`; split.ts :: `openSplit`; parts.ts :: `mountParts`; people.ts; editor.ts; view.ts; newjob.ts
- kind: feature
- logged: v0.78.0 · 2026-12-29

`projects.ts` and `split.ts` load when they are opened, the rest is in the translation chunk; the start bundle does not grow by them. The parts strip has its height from the start of the editor, and a part's tick has its place before there is one, so handing in moves nothing. A segment in someone else's part is read-only in the editor; the server refuses it in any case.

In New translation, Translator and Reviewer read As in the project when the chosen project has people, because Nobody would say the opposite of what happens. A project's languages are taken as they are, so they do not replace the languages remembered for the next job.

### src/extensions/translation/programs.ts · one row for each program
- refers-to: src/extensions/translation/programs.ts :: `programRow`; settings.ts; newjob.ts; deliver.ts
- kind: feature
- logged: v0.78.0 · 2026-12-29

The same row with its size, Install, progress and Remove stands in Settings and appears where a missing program would stop the work: New translation for a PDF or .doc, and Save the translated file. New translation asks for the state when it opens, so the row is there at once when a file needs it. People without the right to install read whom to ask.

### src/extensions/blocks/meeting-native.ts, meeting-record.ts · the sound the server hears
- refers-to: src/extensions/blocks/meeting-native.ts :: `NativeSound`; meeting-record.ts; meeting-panel.ts; ../internal/meeting/sound.go
- kind: feature
- logged: v0.78.0 · 2026-12-29

Where the server says it can hear (`Status.sound`), the window reads the samples from it instead of from `getDisplayMedia`, and in the Linux app the microphone too. Stopping cancels the request, which ends the recording on the other side. Some seconds of nothing but zeros show one line on what to check, since a Mac without the permission sends silence and no error.

### src/i18n/*/46-translation-projects.json · strings
- kind: i18n
- logged: v0.78.0 · 2026-12-29

63 strings in each of the 25 languages.
