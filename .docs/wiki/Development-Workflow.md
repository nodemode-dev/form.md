# Development Workflow

How changes to form.md are made, checked and merged. The repository layout and the dev loop are on [[Development]]; the branch model is in `BRANCHING.md` at the repository root and in `.docs/BRANCHING.md`; releases are on [[Releasing]].

## Conventions

- **Read first.** `CLAUDE.md` (or `AGENTS.md`), `BUILD_NOTES.md`, and the HASHOUT log of the area you touch: `internal/HASHOUT_LOG.md`, `web/HASHOUT_LOG.md`, `src-tauri/HASHOUT_LOG.md`, `android/HASHOUT_LOG.md`.
- **No comments in code.** The reasons go in the HASHOUT logs ([[Development]], "No code comments").
- **Surgical edits.** Hand-made, one region at a time; no scripted rewriting.
- **Shared copies.** Never edit `web/src/dock/` (the family dock) or the Android shared files (`Termux.kt`, `EngineProvider.kt`) beyond their package line.
- **Versions with dots:** `v0.68.0`.
- **Commits:** Conventional Commits, no attribution trailer, no emoji, no em dash. nodemode-ai's own work has one author and committer, `nodemode-ai <mackin@nodemode.ai>`. A contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email; nobody re-authors, re-signs, squashes or rebases another person's commits. The release commit is `chore(release): X.Y.Z`.
- **Tests:** written only when the owner asks; otherwise a change that needs testing comes with a test plan ([[Development]]). The tree does hold tests the owner asked for: 37 Go `_test.go` files (the terminal engine, the agent finder, `where` and others) and the Playwright window smoke in `web/tests/window`, and CI runs them.
- **Licences:** every Go module, npm production package and Rust crate that ships is listed with its licence text in `NOTICES.md` (and `src-tauri/NOTICES.md` for the desktop app); `go run ./tools/notices --check` fails otherwise.
- **The wiki follows the code.** `go run ./tools/wikicheck` (part of `make check`) checks that every `FORMMD_` variable, command and route a page names exists, and that every link has a page.

## What CI checks

`.github/workflows/ci.yml` runs on every push to `main` or a `compile_v*` branch and on every pull request.

| Job | What it runs |
| --- | --- |
| `build` | `npm ci`, `npm audit --audit-level=low`, `make check` (gofmt, go vet, the wiki check, the skill check, the client type check), `make build VERSION=v0.0.0-ci` (with the bundle size check), a cross-compile for linux/arm64, darwin/arm64 and windows/amd64, and a smoke run: the binary starts, the health route answers, `form-md backup` and `form-md doctor` run against it |
| `test` | `go test -count=1 ./...` and `go run ./tools/notices --check` |
| `window` | Builds the window and the server, then the Playwright window smoke in `web/tests/window` |

`.github/workflows/wiki.yml` publishes `.docs/wiki/` to the GitHub wiki after a merge to main.

## Local checks before a pull request

```sh
make check
make build
go test -count=1 ./...
go run ./tools/notices --check
```

After changing an MCP tool or a skill, run `./form-md agents manifest` and commit `agents/manifest.json` (`./form-md agents manifest --check` says whether it is current).

## Pull requests

Branch from `main` (`feat/[slug]`, `fix/[slug]`, `docs/[slug]`, `chore/[slug]`), keep it short-lived, and open a pull request into `main` that CI has built. The owner merges it with a **merge commit** through `fpush`, never squashed, so each commit and its signature stay.

## Related

[[Development]] · [[Releasing]] · [[Troubleshooting]]
