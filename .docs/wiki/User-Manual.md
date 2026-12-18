# User Manual

This is the form.md user manual: how to write pages, run databases, share and publish, and work with AI agents in your workspace, written for the person using form.md rather than for someone running a server. Every label here is checked against the menus and commands in the code for v0.68.0. The setup and server pages ([[Install]], [[Self-hosting]], [[Operations]]) are for whoever runs the instance.

On a Mac, read **Mod** as Cmd; on Windows, Linux and Android, as Ctrl.

## The menus

form.md has one command list, and the menus, the keys and the command palette all run it.

| Menu | What is in it |
| --- | --- |
| File | New page, New from a template, Import, Search, Copy link to page, Copy page as Markdown, Preferences |
| Edit | Undo, Redo, Find in page |
| View | Show or hide the sidebar, Switch between light and dark, Go back, Go forward, Home, Library, Zoom in, Zoom out, Actual size |
| Extensions | Extension Commands, Extensions Panel, Reload Extensions, Manage in FormPortal |
| Window | Show or hide the terminal, Chat with Claude Code, Claude Code in a terminal, FormSlot status, and on Windows and Linux Minimize and Maximize |
| Help | Find a command, Keyboard shortcuts, and the three demos (Editor and databases, Database views, Writing and publishing) |

Where the menus are:

- **Windows and Linux desktop app:** in form.md's own titlebar, with the window buttons. Linux can use the desktop's titlebar instead ([[Manual-Settings]]).
- **macOS desktop app:** in the Mac's menu bar, which the app builds itself: a form.md menu (About, Settings..., Hide, Quit), File (New Page, New from Template..., Import..., Search..., Copy Page Link, Close Window), Edit (the system's Undo to Select All, Find and Replace...), View (Toggle Sidebar, Toggle Dark Mode, Back, Forward, Home, Library, the zoom items, Reload, Full Screen), Extensions, Window (the system's Minimize, Zoom, Bring All to Front) and Help (Find a Command..., Keyboard Shortcuts, Demo: Editor and Databases, Demo: Database Views, Demo: Writing and Publishing, Third-Party Notices). The terminal and agent items of the in-window Window menu are not in the Mac menu bar; use their keys or the command palette.
- **A browser:** no menu bar; everything is in the sidebar, the page's **...** menu, the command palette (Shift+Mod+P) and the keys.
- **Android:** one menu row at the top on every screen size.

A command that does not apply where you are is left out of the in-window menus.

## Pages of this manual

- [[Manual-Workspace]]: the sidebar, Home, Library, Inbox, Trash, search, tabs, the command palette, themes and size
- [[Manual-Pages-and-Editor]]: writing, the slash menu, blocks, formatting, comments, page history, page styles
- [[Data-views]]: databases and their views (an existing page, written for users)
- [[Manual-Sharing-and-Publishing]]: sharing a page, links, guests, publishing to the web
- [[Manual-Import-and-Export]]: importing files, exporting a page or the workspace, templates
- [[Manual-Settings]]: Preferences, Account settings, Workspace settings, Admin settings
- [[Manual-Agents-and-AI]]: AI in the editor, the agent pane, the terminal panel, Claude Code and other agents, providers
- [[Manual-Desktop-and-Offline]]: the desktop app, offline use, cloud sync
- [[Manual-Android-and-Touch]]: the Android app
- [[Manual-Keyboard-Shortcuts]]: every shortcut, and how to change them

## Common tasks

**Start a page and fill it**
1. New page (Mod+N, or Alt+N anywhere).
2. Type a title, press Enter, then type a slash (/) for the block menu: headings, lists, to-dos, callouts, code, diagrams, images, databases and more.
3. Select text for the formatting toolbar; Mod+B, Mod+I and Mod+U work as usual.

**Share a page with one person**
1. Open the page's **...** menu, **Share**.
2. Type their email, a person or a group under **Who to share with**, pick **Can view**, **Can comment**, **Can edit content**, **Can edit** or **Full access**, then **Invite**.

**Publish a page to the web**
1. **...** menu, **Publish to the web**, then **Publish**. Choose a **Web address**, a **Theme**, a **Font**, and whether to **Require a password** or **Let search engines list it**.

**Ask AI about a page**
1. In the editor, select text and press Mod+J (or **Ask AI** in the toolbar), or open the agent pane with Shift+Mod+J.

**Bring in notes from another app**
1. File > Import, drop the files on the dialog or **Choose files**, then **Import**. Markdown, HTML, CSV and more come in as pages and databases ([[Manual-Import-and-Export]]).
