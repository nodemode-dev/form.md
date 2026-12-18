# Getting Started

The quickest ways to a running form.md, and the commands to run it in development and build it on macOS, Linux and Windows. Servers for other people are on [[Install]] and [[Self-hosting]].

## The desktop app

Each release carries the desktop app, built by formcompiler: `form.md_X.Y.Z_aarch64.dmg` and `_x64.dmg` for macOS 12 or newer, a `.deb`, `.rpm` and `.AppImage` for Linux on x64 and arm64, and an `.msi` and setup `.exe` for Windows 10 or newer. Download it from formai.tools or the release page the README's Download section links. It runs the server on this computer, signs you in as the owner and keeps the workspace in `~/form.md` ([[Manual-Desktop-and-Offline]]). Updates come through FormPortal and the app's update check.

A macOS build is unsigned unless formcompiler signed it; allow it once under System Settings, Privacy and Security, Open Anyway.

## The Android APK

`form.md-X.Y.Z-android-arm64.apk`, for Android 14 or later on arm64, comes from formcompiler's experimental Android build when the release carries one. It is in testing and not yet run on a device by the maintainers ([[Android]], [[Manual-Android-and-Touch]]).

## Development

**Requires:** Go 1.26 or newer and Node.js 22 or newer. Rust through rustup only for the desktop app.

### macOS and Linux

```sh
./form-md_oc_install     # go mod download, then npm ci in web/
./form-md                # backend on :8750 and Vite on :5750
```

Open `http://127.0.0.1:5750`: Vite serves the client with hot reload and proxies the API, the MCP endpoint and the sync socket to the backend on 8750. The data folder is data in the repository unless `FORMMD_DATA` says otherwise. `./form-md help` lists the launcher's other commands (`claude`, `mcp`, `agents install`, `agents manifest`, and the binary's own).

### Windows

```bat
form-md_oc_install.bat
form-md.bat
```

The same two steps for a Windows terminal.

## Build

| What | macOS and Linux | Windows |
| --- | --- | --- |
| The checks | `make check` (gofmt, go vet, the wiki check, the skill check, the client type check) | run the parts by hand, or in Git Bash |
| The server with the client embedded | `make build`, into the bin folder | the same in Git Bash |
| Every server target with checksums | `make release` | |
| The desktop app | `./build_app` | `build_app.bat` |
| The APK | `setup/build_android [VERSION]` | |

`./build_app` and `build_app.bat` put the packages under src-tauri/target/release/bundle.

## First run of a server by hand

```sh
FORMMD_DATA=./data ./bin/form-md
```

Open `http://127.0.0.1:8750`; the set-up screen creates the owner account, and everyone else joins by invitation unless sign-up is opened. The rest of a server setup (the installer, systemd, Docker, HTTPS, mail) is on [[Install]].

## Related

[[Install]] · [[Development]] · [[Development-Workflow]] · [[Architecture]]
