# Manual: Android and Touch

form.md for Android runs the same server and window as the desktop app, on the device, for tablets, Samsung DeX, Chromebooks and phones with Android 14 or later (64-bit Arm). It is new in v0.68.0 and **in testing**: it is built by formcompiler's experimental Android job but has not yet been run on a device by the maintainers. Your workspace stays on the device, encrypted.

## Install

Download `form.md-[version]-android-arm64.apk` from the release when it carries one (the Android build is experimental and may be missing from a release), open it on the device and allow the install. It also needs an Android System WebView recent enough to run start-of-document scripts.

## The window on Android

- A wide window (1024 dp or more) with a mouse or touchpad gets the desktop layout, a tablet (600 dp or more) touch-sized controls, and a phone one column.
- The menu row (File, Edit, View, Extensions, Window, Help) shows on every screen and scrolls sideways when narrow.
- The app opens signed in as the owner, as the desktop app does.

## Files in and out

- **Open in form.md:** Markdown, text, HTML, CSV, TSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel files from Files, Drive, a mail attachment or Share open straight in Import, up to 20 files and 100 MB at a time.
- **Saving:** a download from the server (a page or workspace export, a backup) opens Android's save sheet (`ACTION_CREATE_DOCUMENT`), so you choose the folder and the name.
- **Known gap:** files the page makes itself rather than downloading from the server do not reach the save sheet on Android in v0.68.0: a chart saved as a picture from a chart view, a file an extension saves, and the two-factor recovery codes' Download. Use Copy where it is offered (the recovery codes have it), or export from the desktop app.

## Agents and AI

- The terminal panel opens with **Providers** and Termux agents: Claude Code, Codex, OpenCode and Grok Build start in Termux once form.md may run commands there (Android settings, Apps, form.md, Permissions, Run commands in Termux environment) and `allow-external-apps=true` is set in Termux's properties file. Only the agents Termux reports are listed; otherwise the tab explains the two setup steps.
- An **Ollama** tab takes the address of an Ollama server on your network or in Termux, lists its models and sets the one the AI tools use.
- **FormSlot**, the family's codebase memory for agents, ships inside the app; Window > FormSlot status says whether this build has it.

## Not on Android

The shell and desktop agent terminals, Chat with Claude Code, Cursor, Antigravity, the automatic HTTPS and the tunnel need programs Android does not have.

## Keys

The workspace's encryption key is wrapped by a key the Android Keystore protects. If it cannot be unwrapped, form.md does not start and says why; it never makes a new key over existing data.

## Related

[[User-Manual]] · [[Android]] · [[Manual-Desktop-and-Offline]]
