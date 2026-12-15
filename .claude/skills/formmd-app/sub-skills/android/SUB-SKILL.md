---
name: formmd-android
description: "form.md on Android 14 and newer: the Kotlin WebView shell, the Go server shipped as libformmd_server.so and started by Engine.kt, FormSlot as libformslot.so, the Termux bridge, the shared engine provider, file hand-over and the window's form factors. Use when changing android/, setup/build_android or the Android parts of the window."
---

# Android

## How it runs

| Part | What it is |
| --- | --- |
| Server | `cmd/form-md` built with `GOOS=android GOARCH=arm64 CGO_ENABLED=0`, shipped as `jniLibs/arm64-v8a/libformmd_server.so` and started from `applicationInfo.nativeLibraryDir` with `serve`. Android runs no program from writable storage, so every program the app runs ships inside the APK. |
| Start | `Engine.kt` sets `FORMMD_DESKTOP=1`, `FORMMD_ADDR=127.0.0.1:0`, `FORMMD_DATA` (app storage), `FORMMD_TERMINAL=off` and `FORMMD_DNS` (the device's DNS servers; the server reads them in `dns_android.go` because Android has no `/etc/resolv.conf`), then reads `form-md-window-key:` and `form-md desktop ready http://127.0.0.1:[port]` from standard output. The window signs in once at `/desktop/enter?key=[key]`. The server stops when its standard input closes, which happens when the app's process ends. |
| Data key | `DataKey.kt` keeps the server's 32-byte at-rest key in `no_backup/form.md.key.wrapped`, AES-GCM wrapped by the Android Keystore key `formmd-data-key`; made once, only when no wrapped key exists and the data folder is empty. `Engine.kt` sets `FORMMD_KEY_PIPE=1` and writes the unwrapped key as the first line of the server's standard input (`crypt.TakePiped`), never into a file or an environment. A failed unwrap fails the start with a plain sentence; nothing makes a new key or rewrites the wrapped one. |
| FormSlot | `libformslot.so`, GPL-3.0, its own program; the server starts it with `formslot mcp` through `internal/formslot` (`FORMMD_FORMSLOT_BIN`). Never linked. Its licence line is in the APK's notices and in `NOTICES.md`. |
| Engine provider | `EngineProvider.kt` (the family's shared file, only the package line changed) answers `content://ai.nodemode.formmd.engine/engine` with the address, key and `/mcp` for apps signed with the same key. `Engine.kt` publishes on start and clears on failure and exit. |
| Termux | `Termux.kt` (shared file). The window's Termux agents tab lists only the agents Termux reports among `claude`, `codex`, `opencode` and `grok`, and otherwise shows the two setup steps. |
| Ollama | `ollamaTab` in `web/src/dock-tabs.ts`, Android only: a server address field, then that server's models through the instance's Ollama provider (`/api/admin/ai`), and Use sets the default model. |
| Files | `content:` addresses only (never `file:`), 50 MB each, at most 20 files and 100 MB in one hand-over. View, Send and Send multiple for Markdown, text, HTML, CSV, TSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel. `MainActivity` pushes them one at a time onto `window.__formmdQ` with an end marker, and `__formmdDrain` opens Import with the batch chosen. Downloads go through Android's save sheet. |

## Form factors

The shell sets `window.__FORM_PLATFORM__ = {os: "android", form}` at document start: `desktop` at 1024 dp or wider with a mouse or touchpad, `tablet` at 600 dp, else `phone`. The page sets `data-titlebar="menus"` and `data-form`; the menu row shows on every form factor, touch-sized on tablet and phone.

## Build

`setup/build_android [version]` builds the window, the notices, the server, FormSlot (from `FORMSLOT_SRC` or a clone) and the APK into `release-dist/form.md-[version]-android-arm64.apk`. Release key from `FORMAI_ANDROID_KEYSTORE`, `FORMAI_ANDROID_KEYSTORE_PASSWORD`, `FORMAI_ANDROID_KEY_ALIAS`, `FORMAI_ANDROID_KEY_PASSWORD`; the debug key otherwise.
