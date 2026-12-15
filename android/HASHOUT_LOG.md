# android HASHOUT_LOG

Living log for the Android shell, v0.68.0. The Kotlin carries no comments; the reasons live here, anchored by file and symbol.

## Org navi map

```
settings.gradle.kts, build.gradle.kts   one app module; AGP 8.13.2, Kotlin 2.2.21, no Chaquopy (group C)
app/build.gradle.kts                    version from the Makefile or -PformmdVersion, arm64-v8a, signing, staged jniLibs and assets
app/src/main/AndroidManifest.xml        one activity, View, Send and Send multiple filters, EngineProvider, loopback-only cleartext
app/src/main/java/ai/nodemode/formmd/   FormmdApp, Engine, MainActivity, Files, Termux (shared), EngineProvider (shared)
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

Incoming files are read through the content resolver (50 MB each at most) and handed to the window as base64, which opens Import with them; nothing is written to shared storage. Downloads from the server's own address are fetched with the WebView's cookie into the place the save sheet returns.
