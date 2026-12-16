# android HASHOUT_LOG

Living log for the Android shell, v0.68.0. The Kotlin carries no comments; the reasons live here, anchored by file and symbol.

## Org navi map

```
settings.gradle.kts, build.gradle.kts   one app module; AGP 8.13.2, Kotlin 2.2.21, no Chaquopy (group C)
app/build.gradle.kts                    version from the Makefile or -PformmdVersion, arm64-v8a, signing, staged jniLibs and assets
app/src/main/AndroidManifest.xml        one activity, View, Send and Send multiple filters, EngineProvider, loopback-only cleartext
app/src/main/java/ai/nodemode/formmd/   FormmdApp, Engine, DataKey, MainActivity, Files, Termux (shared), EngineProvider (shared)
staged/                                 written by setup/build_android, never committed: jniLibs, assets, formslot-target
```

## 1. The server is a program, not a library · v0.68.0 (Engine.launch)

kind: feat · logged: v0.68.0 · 2026-12-15

form.md is a Go server (group C). Android runs no program from writable storage for apps targeting API 29 and newer, so the server ships as `libformmd_server.so` in `jniLibs` with `extractNativeLibs="true"` and `useLegacyPackaging = true`, and is started from `nativeLibraryDir`. It runs in desktop mode, which already prints the window key and the ready address and stops when its standard input closes; `Engine` holds the pipe, so the server ends with the app's process. Port 0 gives a free port, so another app on 8750 never collides. `FORMMD_TERMINAL=off` because there is no shell to give; `FORMMD_DNS` because Go without cgo cannot see Android's resolver.

## 2. Sign in once, then plain loads · v0.68.0 (Engine.entered; MainActivity.open)

`/desktop/enter` takes the key once and sets the session cookie. After the first page loads, a recreated activity or a second window loads `/` and rides the cookie; a stopped server resets `entered`.

## 3. The engine provider answers only for a live server · v0.68.0 (Engine.whenReady, the drain thread)

Contract C9, revised: the provider has no permission and answers only callers signed with the same key. `Engine` publishes after the ready line, clears on a failed start and when the server's output ends, and the window says the server stopped.

## 4. Files in and out · v0.68.0 (Files.incoming, Files.download)

Incoming files are read through the content resolver (50 MB each, at most 20 files and 100 MB per hand-over, the rest left out with a toast that says so) and handed to the window one at a time as base64 onto `window.__formmdQ`, then an end marker, so no message carries the whole batch; the window opens Import with them; nothing is written to shared storage. Only `content:` addresses are taken (contract C5): the View filters name no `file` scheme and `MainActivity.take` drops anything else. Downloads from the server's own address are fetched with the WebView's cookie into the place the save sheet returns.

## 5. The data key is wrapped by the Android Keystore · v0.68.0 (DataKey; Engine.launch; crypt.TakePiped)

kind: security · logged: v0.68.0 · 2026-12-15

Contract C5, key storage (c) and (f). The server's at-rest key (the one `FORMMD_KEY_FILE` names on a desktop or server install; it also seals `secret.key`, which holds the AI providers' keys) is 32 random bytes made once, when no wrapped key exists and `files/form.md` is still empty. It is sealed with AES-GCM by the Keystore key `formmd-data-key` and written to `no_backup/form.md.key.wrapped` through a temporary file and a move that refuses to replace an existing file. Each start unwraps it and writes it as one hex line to the server's standard input with `FORMMD_KEY_PIPE=1`; the server reads that line before it starts watching the pipe for the app's exit, so the key is never in a file the server reads, in the environment of any process, or in a log. The byte arrays are zeroed once written.

A missing Keystore key, a damaged or unopenable wrapped file, or a missing wrapped file beside existing data fails the start with a plain sentence in the window; nothing makes a new key or rewrites the wrapped one. A key that does not match `encryption.json` fails in the server with its own "the key does not match this data directory". `allowBackup` is false, so the wrapped key never reaches a device whose Keystore cannot open it.
