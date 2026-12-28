# Cloud sync

Cloud sync keeps one workspace the same on several computers through a folder that a cloud drive already syncs: Google Drive, iCloud Drive, or any other sync app (Dropbox, OneDrive, Syncthing, a network share). form.md never talks to a cloud service and needs no account or sign-in. It writes encrypted snapshots of the data directory into the folder, and the drive's own app carries them between computers.

The database itself stays on a local disk. A live SQLite database in a synced folder is not safe: the drive copies `form-md.db`, `form-md.db-wal` and `form-md.db-shm` at different moments, so another computer can open a half-written database, and iCloud can evict a file to free space while the server has it open. form.md warns at startup, and in the Cloud sync tab, when the data directory is inside a known synced folder.

## Layout

| Path | What lives there |
|---|---|
| `internal/cloudsync/providers.go` | Finding Google Drive and iCloud Drive on macOS, Windows and Linux; the synced-folder warning; downloading iCloud placeholders |
| `internal/cloudsync/remote.go` | The folder format: passphrase check, device heads, sealed snapshots, pruning |
| `internal/cloudsync/digest.go` | The content digest that tells a real change from a restart |
| `internal/cloudsync/engine.go` | Turning sync on and off, the check loop, conflicts, the snapshot taken at shutdown, the switch at startup |
| `internal/cloudsync/module.go` | The owner-only HTTP routes |
| `cmd/form-md/sync.go` | `form-md sync` |
| `web/src/ui/admin-sync.ts` | Admin settings, Cloud sync |

## Turning it on

In the desktop app or the browser, the instance owner opens Admin settings, Cloud sync. The tab lists the Google Drive and iCloud Drive folders it found on this computer, plus **Another folder** for any path. Choose one, type a passphrase twice (at least 8 characters, the same on every computer) and, optionally, a device name; the computer's host name is used otherwise. form.md makes a `form.md sync` folder in the drive and sends the first snapshot.

On the second computer, do the same with the same folder and passphrase. The folder already holds a workspace, so the tab asks which one to keep:

- **Use the workspace in the folder**: this computer switches to it at its next start (quit and reopen the desktop app, or restart the server). Its own data directory is kept aside, and the tab shows where.
- **Replace it with this computer's workspace**: this computer's workspace is sent now, and the other computers switch to it at their next start, each keeping its previous copy aside.

A wrong passphrase is refused before any snapshot is read or written.

On a server or a computer without a browser, use the command line with the server stopped:

```sh
FORMMD_SYNC_PASSPHRASE='correct horse battery staple' form-md sync on "/home/me/Google Drive/form.md sync" --name office
form-md sync on "/home/me/Google Drive/form.md sync" --keep cloud
form-md sync status
form-md sync now
form-md sync keep this
form-md sync off
```

Without `FORMMD_SYNC_PASSPHRASE` the passphrase is read from standard input. `--keep cloud` and `--keep this` answer the question above. `form-md sync status` works while the server runs; the other subcommands need the server stopped, since the running server does the same work from the Cloud sync tab.

## How it works

Each computer has a random device id. The sync folder holds:

| Entry | What it is |
|---|---|
| `form-md-sync.json` | Format, a random salt and a check value of the key derived from the passphrase (scrypt). The passphrase is never stored |
| `heads/<device>.json` | One file per computer, written only by that computer: its newest snapshot, generation, parent, recent lineage, size and SHA-256 |
| `snapshots/<id>.fmsync` | A backup archive, the same one `form-md backup` writes, sealed with the passphrase key (AES-256-GCM in chunks) |

Every file is written under a temporary name, synced to disk and renamed, so a drive never uploads a half-written snapshot. Each computer only deletes its own older snapshots that no head points at, keeping the newest three, so two computers never delete each other's files.

Every 5 minutes, and once about 20 seconds after start, the server saves open documents and computes a digest of the workspace: every table row except sessions, page views, the activity log, search indexes and other bookkeeping that changes on its own, plus the list of uploaded files and their sizes. Then:

- Nothing changed and no other computer sent anything: nothing happens.
- This computer changed and nobody else did: a new snapshot is sent.
- Another computer sent a newer snapshot and this computer has not changed: the tab says a newer copy is waiting. It is applied at the next start, never under a running server.
- Both changed since they last matched: the tab shows a conflict with **Keep this computer's copy** and **Keep the other copy**. Nothing is merged and nothing is lost: the copy not kept stays in a folder on its computer.

When the server stops, it sends one last snapshot if anything changed, so closing the desktop app on one computer and opening it on another carries the latest work. The desktop app gives its server up to 115 seconds to stop; a snapshot that cannot finish in that time leaves nothing half-written in the folder and is sent at the next start instead.

At startup, before the database opens, a computer that has not changed since it last matched switches to the newest snapshot: it checks the SHA-256, decrypts, verifies the database with an integrity check and swaps the data directory the same way `form-md restore` does. Files that belong to the computer and not to the workspace (the desktop log, the engine claim, the sync settings and `tmp/`) are carried over. If the newest snapshot is still downloading, or iCloud has only a placeholder, the computer starts with its own copy and tries again next time. A snapshot written by a newer version of form.md is not applied by an older one; the tab says to update.

## Encryption and keys

The snapshots are always encrypted with the passphrase key, so the cloud provider only sees ciphertext and sizes. With at-rest encryption on (see [[Encryption]]), the database inside each snapshot is also encrypted with the instance key, and every computer needs the same `FORMMD_KEY_FILE`. The sync settings in the data directory (`cloud-sync.json`, mode 0600) hold the derived key, never the passphrase, and are sealed with the instance key when encryption is on.

`secret.key` travels with the workspace, so saved provider keys and SSO secrets work on every computer.

## Routes

All of them answer only the instance owner in a signed-in browser session, and changes are recorded in the activity log.

| Route | What it does |
|---|---|
| `GET /api/admin/sync` | State, folder, devices, last sent and received, the folders found on this computer |
| `POST /api/admin/sync` | Turns sync on: `folder`, `passphrase`, `device_name`, and `choice` (`cloud` or `this`) when the folder already holds a workspace |
| `POST /api/admin/sync/now` | Checks and sends at once |
| `POST /api/admin/sync/resolve` | Settles a conflict: `keep` is `this` or `cloud` |
| `DELETE /api/admin/sync` | Turns sync off on this computer; the folder and the other computers are left as they are |

## Limits

- One workspace moves as a whole. Two people editing at the same time on two computers get a conflict to settle, not a merge; for live collaboration, run one server and reach it from every computer (see [[Self-hosting]] and [[Tunnel]]).
- Changes reach another computer at its next start, not live.
- A snapshot is the full data directory, compressed. Large uploads make every snapshot large; the drive's own upload speed sets how fast it travels.
- A forgotten passphrase cannot be recovered. Turn sync off on every computer, empty the folder, and turn it on again with a new one.
