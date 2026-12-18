# Troubleshooting

Real failure modes, from the CHANGELOG, [[Releases]], the HASHOUT logs and the code, each with its fix. Running an instance has its own pages: [[Operations]] (health, logs, `form-md doctor`, memory), [[Backup-and-restore]], [[Encryption]], [[TLS-and-ACME]], [[Tunnel]] and [[Mail]].

## The desktop app

| Symptom | Cause | Fix |
| --- | --- | --- |
| A request answers "Internal error." | Something failed on the server | Press the **?** on the toast for the request id and the cause, and look for that id in `form-md.log` in the data folder (since v0.62.0) |
| Every upload in the Windows app answered "Internal error." | Fixed in v0.62.0 | Update |
| Upload image and other file pickers did nothing in the Linux app; gradient covers stayed grey | Fixed in v0.67.1 (issue #40) | Update |
| The Linux AppImage stops at start on Wayland ("Could not create default EGL display") | Bundled Wayland libraries older than the system's EGL driver | Fixed: the system's libraries are used; `FORMMD_BUNDLED_WAYLAND=1` keeps the bundled ones |
| The Windows installer stopped on a file in use | A running server held its file | Fixed: the installer stops the server first |
| A console window opened from the Windows app | Fixed in v0.60.0 | `FORMMD_ENGINE_WINDOWED=0` opens one on purpose, for one start, to see the server's output |
| A browser at `http://127.0.0.1:8750` asks for a password the app's owner never set | The app's owner has no password | Account settings, Profile, Password sets the first one without a current one (since v0.61.1); then sign in as `owner@localhost` ([[Install]]). Before v0.61.1: `form-md admin reset-owner` with `FORMMD_DATA` pointed at the app's folder |
| macOS refuses to open the app | The build is not signed | System Settings, Privacy and Security, Open Anyway |

## The window and the menus

| Symptom | Cause | Fix |
| --- | --- | --- |
| A key does nothing | It was rebound, or clashes with another command | Keyboard shortcuts (Mod+/), check the clash, or **Reset all** |
| The terminal and agent items are missing from the Mac menu bar | The macOS menu bar is built by `src-tauri/src/menu.rs` and has no terminal items | Use Mod+J, Mod+Alt+J, Mod+Alt+K or the command palette |
| The terminal panel is missing on a server | It is off on a server unless `FORMMD_TERMINAL=on` | Set it only if you trust everyone who can sign in as owner ([[Terminal-and-Claude-Code]]) |
| A Windows terminal tab does not open | ConPTY needs Windows 10 version 1809 or newer | Update Windows |
| AI says "AI is turned off here" | No provider, or the workspace has AI off | Admin settings, AI, add a provider; Workspace settings, AI |

## Android

| Symptom | Cause | Fix |
| --- | --- | --- |
| form.md does not start and names a key error | The Keystore key cannot unwrap the workspace key | Nothing makes a new key over existing data; clearing the app's storage starts over and loses the workspace on the device |
| Saving a chart picture, an extension's file or the recovery codes does nothing | `blob:` downloads do not reach the save sheet in v0.68.0 ([[Android]]) | Copy where offered, or use the desktop app |
| Termux agents are not listed | Termux lacks the permission or `allow-external-apps=true` | Android settings, Apps, form.md, Permissions, Run commands in Termux environment; set the property in Termux and restart it |

## Builds and CI

| Symptom | Cause | Fix |
| --- | --- | --- |
| `make check` fails in the wiki check | A page names a `FORMMD_` variable, a command or a route that does not exist, or a link without a page | Fix the page; the check is `go run ./tools/wikicheck` |
| `make build` fails on the bundle size | The JavaScript the first page loads passed 260 KB gzipped | Load the new code lazily; `tools/bundlecheck` reports the size |
| CI fails the notices check | A shipped dependency has no entry in `NOTICES.md` | `go run ./tools/notices` (and `go run ./tools/notices desktop`) and commit the result |
| `npm audit` fails in CI | A dependency has a published advisory (for example Vite 8.3.3, GHSA-p4f5-76q4-ffq7) | Move the dependency to a fixed release with `npm install --save-exact` in `web/`, then regenerate the notices |
| `setup/build_android` stops | No Android SDK, no Rust target, or no FormSlot checkout | Set `ANDROID_SDK_ROOT`, `rustup target add aarch64-linux-android`, set `FORMSLOT_SRC` |

## Related

[[Operations]] · [[Development-Workflow]] · [[Android]] · [[Install]]
