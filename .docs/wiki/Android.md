# Android

form.md for Android (v0.68.0, contract C5, group C) is the same Go server and the same window as the desktop app. The server is cross-compiled for android/arm64 and shipped in the APK as a native program; a Kotlin shell starts it on the device, hands it the workspace's encryption key, and shows the window in a WebView signed in once. FormSlot rides along as its own program. Android 14 (API 34) or later, arm64 only. **In testing:** built in formcompiler's experimental Android job, not yet run on a device by the maintainers.

## Layout

| Path | What lives there |
| --- | --- |
| `setup/build_android` | The build: the window, the server (`GOOS=android GOARCH=arm64 CGO_ENABLED=0`), FormSlot for `aarch64-linux-android` from its own checkout, notices, `./gradlew assembleRelease` |
| `android/app/build.gradle.kts` | `minSdk 34`, `targetSdk 35`, arm64-v8a, version from the `Makefile` or `-PformmdVersion`, signing from `FORMAI_ANDROID_*` (then `FORMPDF_ANDROID_*`), else the debug key. No Chaquopy |
| `android/app/src/main/java/ai/nodemode/formmd/Engine.kt` | Starts `libformmd_server.so serve` on 127.0.0.1 at a free port, writes the key on stdin, reads the window key and address |
| `android/app/src/main/java/ai/nodemode/formmd/DataKey.kt` | The workspace's 32-byte encryption key, made once, wrapped by an Android Keystore key in the no-backup folder |
| `android/app/src/main/java/ai/nodemode/formmd/MainActivity.kt` | The WebView signed in once through the server's desktop sign-in route, `window.__FORM_PLATFORM__`, files in, the save sheet, the Termux bridge |
| `android/app/src/main/java/ai/nodemode/formmd/Files.kt` | Handed-over files in, downloads out |
| `android/app/src/main/java/ai/nodemode/formmd/Termux.kt`, `EngineProvider.kt` | The family's shared files, unchanged but for the package line |
| `cmd/form-md/dns_android.go` | Name resolution without cgo on Android |
| `internal/formslot/` | FormSlot over MCP on stdio |
| `web/src/android.ts` | The page's side: form factor, Termux calls, incoming files |
| `android/README.md`, `android/HASHOUT_LOG.md` | The short how-to and the reasons |

## How the APK is built

```sh
setup/build_android [VERSION]    # VERSION defaults to the Makefile's
```

It writes form.md-VERSION-android-arm64.apk into the release-dist folder. It needs Java 17, the Android SDK (`ANDROID_SDK_ROOT` or `ANDROID_HOME`), Go, Node 22, Rust with the `aarch64-linux-android` target, and a FormSlot checkout (`FORMSLOT_SRC`, by default a formslot folder beside this repository, cloned when missing); the NDK 28.2 is installed unless `NDK_HOME` names one. In a release, formcompiler's experimental `android` extra runs `setup/build_android "$FORMCOMPILER_VERSION"` and attaches the APK; a failed experimental extra does not block the release ([[Releasing]]).

## What works and what does not

| Works | Not on Android |
| --- | --- |
| The editor, databases and views, sharing, publishing on the device, search, Inbox, AI with a provider | The shell and desktop agent terminals, Chat with Claude Code, Cursor, Antigravity |
| Files from other apps and Share into Import (Markdown, text, HTML, CSV, TSV, OPML, ENEX, JSON, ZIP, PDF, Word, Excel; 20 files, 100 MB at a time) | Automatic HTTPS and the tunnel |
| Providers, Ollama by address, Claude Code, Codex, OpenCode and Grok Build in Termux | Being reached by other people: the server listens on the device's loopback |
| FormSlot (`libformslot.so`, GPL-3.0, its own program) | |
| Desktop, tablet and phone layouts; the menu row on every form factor | |

## Saving through ACTION_CREATE_DOCUMENT

A download from the server's own address reaches the WebView's `setDownloadListener`; `MainActivity` accepts only `http` addresses on the server's own host and port, asks where to save with `ACTION_CREATE_DOCUMENT`, and `Files.download` copies the response into the chosen document. Page and workspace exports and backups go this way.

**Known gap (v0.68.0):** files the page builds itself as `blob:` addresses do not pass that check, so they never reach the save sheet: a chart saved as a picture from a chart view (`web/src/extensions/database/views/chartdraw.ts`), a file an extension saves through the host (`web/src/extensions/formext/index.ts`), and the two-factor recovery codes' Download (`web/src/ui/account.ts`). Nothing happens on Android for these. A fix would hand such files to a save bridge (as FormSocial's `saveText` does) or serve them from the server.

## Keys

The workspace is encrypted at rest with the server's own encryption (encryption.json in the app's files/form.md folder). `DataKey` unwraps its key at each start and writes it to the server's stdin, never to a file or the environment. If it cannot be unwrapped, form.md does not start and says why; it never makes a new key over existing data. Provider keys stay in the instance's sealed store.

## The contract

1. Never edit `Termux.kt` or `EngineProvider.kt` beyond the package line.
2. Every save to a user-visible place goes through `ACTION_CREATE_DOCUMENT`.
3. The key reaches the server only on stdin.
4. FormSlot stays its own program, reached over MCP on stdio, never linked (its licence is GPL-3.0; form.md's is Apache-2.0).

## Related

[[Manual-Android-and-Touch]] · [[Architecture]] · [[Releasing]] · [[Troubleshooting]]
