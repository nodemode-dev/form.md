# form.md for Android

form.md on Android tablets, Samsung DeX, Chromebooks and other large-screen Android devices, and on phones. It is the same server and the same window as the desktop app.

## How it works

| Part | What it is |
| --- | --- |
| Server | `cmd/form-md` built with `GOOS=android GOARCH=arm64 CGO_ENABLED=0` and shipped as `lib/arm64-v8a/libformmd_server.so`. `Engine` starts it as its own process with `serve` on 127.0.0.1 at a free port and reads the window key and the address from its standard output. |
| Window | The server's own page in an Android WebView, signed in once through `/desktop/enter`. |
| FormSlot | `lib/arm64-v8a/libformslot.so`, GPL-3.0, its own program that the server talks to over MCP on stdio. |
| Shell | `app/src/main/java/ai/nodemode/formmd/`: `MainActivity` (the WebView, files in and out, the Termux bridge), `Engine`, `Files`, and the family's shared `Termux.kt` and `EngineProvider.kt`. |

The workspace lives in the app's private storage (`files/form.md`) and is encrypted at rest with the server's own encryption (`encryption.json`). Its 32-byte key is made once on first start, kept in `no_backup/form.md.key.wrapped` wrapped with AES-GCM by a key that never leaves the Android Keystore, unwrapped by `DataKey` at each start and written to the server's standard input, never to a file or an environment. If it cannot be unwrapped, form.md does not start and says why; it never makes a new key over existing data.

## What Android adds

- Open Markdown, text, HTML, CSV, TSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel files from Files, Drive, a mail attachment or Share: they open in Import.
- Downloads go through Android's save sheet.
- `window.__FORM_PLATFORM__ = {os: "android", form}` is set before the page's first script: `desktop` (at least 1024 dp wide with a mouse or touchpad), `tablet` (at least 600 dp) or `phone`. The menu row shows on every form factor.
- The terminal panel opens with Providers and Termux agents. Claude Code, Codex, OpenCode and Grok Build run inside Termux once form.md holds Run commands in Termux environment and `allow-external-apps=true` is set in `~/.termux/termux.properties`; only the agents Termux reports are listed.
- Other Form apps signed with the same key read the running server's address, key and MCP path from `content://ai.nodemode.formmd.engine/engine`.

## What stays on the desktop

The shell and desktop agent terminals, Chat with Claude Code, Cursor, Antigravity and the desktop's automatic HTTPS and tunnel need programs Android does not have.

## Build

```bash
setup/build_android 0.68.0
```

It needs Java 17, the Android SDK (`ANDROID_SDK_ROOT`), Go, Node 22, Rust with the `aarch64-linux-android` target and a FormSlot checkout (`FORMSLOT_SRC`, default `../formslot`); it installs NDK 28.2 unless `NDK_HOME` names one. The result is `release-dist/form.md-<version>-android-arm64.apk`, signed with the family's release key when `FORMAI_ANDROID_KEYSTORE`, `FORMAI_ANDROID_KEYSTORE_PASSWORD`, `FORMAI_ANDROID_KEY_ALIAS` and `FORMAI_ANDROID_KEY_PASSWORD` are set, and with Android's debug key otherwise.

## Requirements

Android 14 (API 34) or newer, 64-bit Arm (`arm64-v8a`), and an Android System WebView that runs start-of-document scripts.
