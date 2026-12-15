---
name: formmd-menus
description: "form.md's menus, titlebar and agent dock programs on each platform: the in-window titlebar on Linux and Windows, the Linux desktop-titlebar setting, the macOS global menu bar, the Android menu row, and the seven agent programs. Use when changing src-tauri, web/src/ui/titlebar.ts, the command list or the dock."
---

# Menus, titlebar and agents

## Platforms

| Platform | What the window shows |
| --- | --- |
| Linux, Windows | `decorations: false`. One titlebar row: icon, File, Edit, View, Extensions, Window, Help, the centred title, minimise, maximise or restore, close. Empty titlebar space drags; double-click maximises; Linux resizes from every edge (`.titlebar-edge`). |
| Linux, setting on | Preferences, Desktop app, Use the desktop's titlebar: `titlebar_set` writes `titlebar.json` in the app's config folder and turns the frame on; the menus stay in a row of their own. |
| macOS | Native global menu bar only (`src-tauri/src/menu.rs`, `cmd:` ids run through `window.__formmdRun`). No menu bar is ever drawn inside a window. |
| Android | No titlebar; the menu row shows on every form factor. |

`web/src/ui/titlebar.ts` builds each menu from command ids; a command that is missing, hidden or disabled is left out, and each item shows its shortcut from the keymap. Add an action to the command list first, then name its id in `menus()` and in `menu.rs`.

## Agent programs

`internal/agentlookup` finds Claude Code (`claude`), Codex (`codex`), OpenCode (`opencode`), Grok Build (`grok`), Cursor (`cursor-agent`, `agent` or `cursor`), Antigravity (`agy` or `antigravity`) and Ollama (`ollama`). Missing ones show under Not found in More agents with their install line. OpenCode tabs get an `opencode.json` in their own folder with the tab's token; Ollama opens with the first model its server lists. Grok Bot never appears.
