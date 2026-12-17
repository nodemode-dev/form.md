# Manual: the Desktop App and Offline Use

form.md runs three ways for a person: the desktop app on your own computer, a browser against a server someone runs, and the Android app ([[Manual-Android-and-Touch]]). This page covers the desktop app and what works without a connection.

## The desktop app

Download it for macOS, Windows or Linux from the release ([[Getting-Started]]). It is a window around the same `form-md` server:

- It starts the server on this computer when it opens and stops it when you quit, and signs you in as the owner without a password screen.
- Your workspace is in `~/form.md` (start the app with `FORMMD_DATA` set to use another folder).
- The server listens on `127.0.0.1:8750`, or another free port, and never beyond this computer. To work with other people, run a server ([[Self-hosting]]).
- On Windows and Linux the window draws its own titlebar with the menus, the title and minimise, maximise and close, and resizes from every edge. On Linux, Preferences, Desktop app, can give the frame back to the desktop with the menus in a row under it. On macOS the menus are in the menu bar.
- The Linux AppImage adds itself to your applications menu on its first start (Preferences, Desktop app, **Add to the applications menu (AppImage)** turns that off).
- Warnings and errors go to `form-md.log` in the data folder; the **?** on an error toast shows the request id and the cause.
- Updates come through FormPortal and the app's update check.

### Opening the app's workspace in a browser

The app's owner has no password at first. Set one in Account settings, Profile, Password (it does not ask for a current one), then sign in from a browser at `http://127.0.0.1:8750` with `owner@localhost` and that password ([[Install]]).

## Offline

form.md keeps recent pages and databases on this device so you can read and edit them without the server:

- **Available offline** (a page's **...** menu) keeps one page; recent pages can be kept automatically.
- Edits made offline, cell changes and new rows included, are kept and sent when the server is back, without a reload.
- Database views (board, gallery, calendar, timeline, map, graph, chart, dashboard, feed) of kept databases work offline; heatmaps show as last opened.
- In a browser, form.md can be installed as an app and start from its service worker without the server.

[[Offline]] has what works and what does not, row by row.

## Cloud sync

To keep one workspace on several of your computers, an admin can turn on cloud sync through a folder Google Drive or iCloud Drive already syncs (Admin settings, Cloud sync). Snapshots are encrypted, there is no account, and when two computers both changed it you choose which to keep. See [[Cloud-sync]].

## Related

[[User-Manual]] · [[Install]] · [[Offline]] · [[Cloud-sync]]
