# Branching and releases

form.md has one owner and agents working on their behalf. The process is light: one protected branch, short work branches, every change on `main` through a pull request that CI has built, and releases built by formcompiler. `BRANCHING.md` at the repository root is the longer record, with the release history; this file states the model as it runs now.

## The branches

```
main ──●──────────●──────────●─────── protected, always builds; releases cut from it
        \        / (merge commit)        \
         feat/[slug], fix/[slug],         compile_vX.Y.Z   made by formai-build
         docs/[slug], chore/[slug]
```

| Branch | Role | Rules |
| --- | --- | --- |
| `main` | The code, always buildable | Protected. Changes only through pull requests. CI (`.github/workflows/ci.yml`) runs on every push to it and to `compile_v*` |
| `feat/[slug]`, `fix/[slug]` | Features and fixes | Branch from `main`, pull request back to `main` |
| `docs/[slug]` | README, HASHOUT, BUILD_NOTES, this wiki | Branch from `main`, pull request back to `main` |
| `chore/[slug]` | Tooling, dependencies, CI, releases | Branch from `main`, pull request back to `main` |
| compile_vX.Y.Z | The commit formcompiler builds | Made at main's head by the maintainer's `formai-build`; never by an assistant |

## Workflow

1. `git switch main && git pull`, then `git switch -c fix/[slug]`.
2. Commit with Conventional Commits, no attribution trailer, no emoji, no em dash. nodemode-ai's own work has one author and committer, `nodemode-ai <mackin@nodemode.ai>`. A contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email; nobody re-authors, re-signs, squashes or rebases another person's commits.
3. A release series ends with `chore(release): X.Y.Z`, holding every version site (the wiki's Releasing page lists them).
4. Open a pull request into `main`. The owner merges it with a **merge commit** through `fpush`. Never squash, never rebase-merge.

## Versions and tags

Semver, written with dots: `VERSION := v0.68.0` in the `Makefile`. Tags read `v` then three dot-separated integers, never underscores or hyphens. The `v*` tags up to v0.46.0 live on `main` and never move; later release tags are formcompiler's `form.md-vX.Y.Z`. A published release is never replaced.

## Wiki

The wiki is edited only in `.docs/wiki/`, never in the GitHub wiki UI; `.github/workflows/wiki.yml` publishes the folder when it changes on `main`. The GitHub wiki must have one page created by hand once before the first publish. `make check` runs `go run ./tools/wikicheck` against the pages.

## GitHub settings

- Default branch: `main`.
- `main`: require a pull request and the `ci` checks, block force pushes and deletions, allow merge commits only.
- Tag rule for `v*`: restrict creation to maintainers and block updates and deletions.
