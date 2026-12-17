# Releasing

A form.md release has two halves. This repository moves the version, writes the CHANGELOG and passes its checks. formcompiler, the family's build repository, builds, signs and drafts the release. Nothing in this repository builds or publishes a release. What each version brought is on [[Releases]].

## The version

Versions are `X.Y.Z`, written `vX.Y.Z`. formcompiler reads the version from the `Makefile` (`VERSION := vX.Y.Z`).

## The version sites

The v0.68.0 release commit (`git show --stat 0d7a894`) changed these, and every release changes the same set in one `chore(release): X.Y.Z` commit:

1. `Makefile`: `VERSION := vX.Y.Z`
2. `internal/app/version.go`: `Version`
3. `web/package.json` and `web/package-lock.json`
4. `src-tauri/Cargo.toml`, the `form-md-desktop` entry in `src-tauri/Cargo.lock`, and `src-tauri/tauri.conf.json`
5. `README.md`: the version badge and the Live status badge
6. `docs/EXTENSIONS.md`: the version it names
7. `.docs/wiki/Home.md` (Current version, What's new) and `.docs/wiki/Releases.md` (Current version and the version's row)
8. The headers of `internal/HASHOUT_LOG.md`, `web/HASHOUT_LOG.md` and `src-tauri/HASHOUT_LOG.md`
9. `CHANGELOG.md`: the version's section at the top

`BRANCHING.md` at the root also names the "latest release" row of the supported-versions table in `SECURITY.md`. The v0.68.0 commit did not change it, and on main it still reads 0.67.x; the next release should move it.

## The checks before the release commit

`make check`, `make build`, `go test -count=1 ./...`, `go run ./tools/notices --check`, and in `src-tauri/` `cargo check --locked`. CI runs the same on the pull request and on the `compile_v*` branch, and formcompiler builds only a commit whose `ci.yml` passed.

## The build, in formcompiler

1. The release pull request merges into `main` with a merge commit through the owner's `fpush`.
2. The maintainer runs `formai-build` in formcompiler. It offers each registered app at the version it finds on main; after confirmation it makes the `compile_vX.Y.Z` branch at main's commit and starts the release. (Root `BRANCHING.md` still describes pushing the compile branch by hand; `formai-build` does it now.) An assistant never creates, moves or pushes a `compile_v` branch and never starts formcompiler's release workflow.
3. formcompiler's registry entry for form.md checks that the version equals the `Makefile`'s, then builds:
   - **Desktop:** macOS (Apple silicon and Intel), Linux x64 and arm64, Windows x64, with `./build_app --yes` (`build_app.bat` on Windows).
   - **`server` extra:** `make check` and `make release`, plus `install.sh` and `deploy/form-md.service`: the five binaries and `SHA256SUMS`.
   - **`android` extra, experimental:** `setup/build_android "$FORMCOMPILER_VERSION"`, the APK ([[Android]]). A failed experimental extra does not block the release.
   - The container image and the `form.md-updates` record the update check and the installer read ([[Install]]).
4. The result is a draft release `form.md-vX.Y.Z` on formcompiler. A maintainer checks it, publishes it, and runs the installer against it on a scratch machine.

## Rules that stay

- A published release is never replaced; a fix is a new version.
- Tags `v*` up to v0.46.0 live on `main` and never move; later release tags are formcompiler's `form.md-vX.Y.Z`.
- form.md is Apache-2.0; FormSlot, GPL-3.0, ships only in the Android app as its own program.

## Related

[[Releases]] · [[Development-Workflow]] · [[Install]] · [[Android]]
