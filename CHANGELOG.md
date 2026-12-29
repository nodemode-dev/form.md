# Changelog

form.md's releases from 0.68.0 on. Earlier releases are listed on the wiki's Releases page (`.docs/wiki/Releases.md`) and described in their release commits and the HASHOUT logs.

## 0.78.1

### Changed

- On Intel and AMD computers, machine translation is now the published formtranslate program, which holds none of Intel's libraries. The packages that 0.78.0 downloaded there held Intel's Math Kernel Library or OpenMP library. They are deleted when 0.78.1 starts; install the program again in Settings, Translation. Models stay.
- That program needs Windows 10, a Linux system with glibc 2.35, or macOS 14 on an Intel Mac. Installing starts it once and says so when the computer is too old.
- The download is smaller: 49 MB instead of 78 MB on Linux.

Not tried for this version: the program on Windows and on an Intel Mac inside form.md.

## 0.78.0

Nothing has to be fetched from another app any more: machine translation, PDF files, layouts and call sound all work from form.md itself, and a team can share one translation.

### New

- Machine translation installs from Settings, Translation, with one button. It runs on the computer form.md runs on.
- A translation can start from a PDF or an old Word file (.doc). File conversion is installed the first time it is needed.
- A translated FormTxt, Word, OpenDocument, RTF or HTML file can be saved in any other format with its layout, PDF included.
- The macOS and Linux apps record the sound of a call, from any program.
- Split between translators gives each person a run of paragraphs with a due date. Each hands in a part, and the last one sends the language to its reviewer.
- Projects keep files and pages of one piece of work together, on a board with languages, people, words left and what is late. What is added gets the project's people.
- Agents can read projects and parts, and keep to the parts of others.

### Changed

- Page numbers in the headers and footers of a FormTxt file are placeholders, so a translation cannot change them.
- The Docker image has the C library that speech, translation and file conversion need.

### Not there yet

- Footnotes, text boxes and drawings of an old Word file (.doc) are left out; the pictures are kept.
- A PDF that is only scanned pictures has to go through text recognition first.
- A translated PDF is laid out anew, in one column.
- A PDF in Arabic, Hebrew, Thai, Hindi or a similar script cannot be made; save a Word file instead.
- Recording a call on a Mac needs macOS 14.4 or newer.

Not tried for this version: the macOS, Windows and Android apps, the packaged apps, the Docker image, and files opened in Microsoft Word itself. The recording of call sound on a Mac has been compiled for checks only.

## 0.77.0

A file goes in, and comes back translated with its layout, FormTxt documents first of all.

### New

- A translation can start from a FormTxt document, and from Word files and templates, OpenDocument, RTF, HTML, EPUB and text files.
- Save the translated file, in Files, gives the same file back with only the words changed: styles, pictures, tables, headers, notes, charts, tracked changes and page setup stay.
- Before you save, it says how many segments still have the source text and whether something could not be placed exactly.
- Any translated page can be saved as a new FormTxt, Word, Word template, OpenDocument, RTF, HTML, Markdown, EPUB or text file, and one page as PDF.

### Changed

- A Word file now becomes a page of its paragraphs, with placeholders such as {1} for pictures and notes, so that the file can be given back as it was.

### Not there yet

- Save a PDF or an old .doc file as .ftxt in FormTxt first.
- A new file has a plain layout. For a FormTxt document's layout in another format, export the translated .ftxt from FormTxt.
- Headers and footers of RTF files are not translated, and a file translated into a right-to-left language keeps its left-to-right paragraphs.

Not tried for this version: Windows, macOS, Android and the packaged apps, and files opened in Microsoft Word itself.

## 0.76.0

Your own agents can follow a meeting you open to them, and a translation can be held to its checks.

### New

- Agents have `meeting_list` and `meeting_transcript`. With The transcript, while people speak, an agent can follow a running meeting and write notes in the page. Each read is in Who saw this.
- Check also reports the same source translated in different ways, and one translation used for different sources.
- A problem can be accepted with a reason, and taken back. When the text changes, the problem is reported again. Only people can accept one.
- Approve only without open problems, in a job's menu, stops approval while a segment has an open problem, for people and agents.
- Earlier versions lists what a segment's translation was before, with who wrote it and when, and puts one back.
- Export the list of problems, in Files, saves them as CSV with their reasons.

### Fixed

- A problem names the number, placeholder or term it is about. Before, the message was always the general one.

## 0.75.0

Zoom, Google Meet and Teams tell form.md who spoke.

### New

- Connect Zoom, Google Meet or Microsoft Teams to fetch the transcript of a finished meeting. It becomes a meeting of its own, or its names go on the lines you recorded, and your words and corrections stay.
- An admin sets each service up once with an app of their own; the dialog says how and shows the address to register. Every person then connects their own account and can disconnect it. Access is read only.
- Zoom's paid Developer Pack is not needed. An ordinary Zoom plan with cloud recording is enough.
- Open a recording. Choose one file for everybody, or several with one person in each, as Zoom saves them, and every line has the right name.
- Open a transcript file: VTT, SRT, Zoom's saved captions, and the Word and text files of Teams and Google Meet.

### Not there yet

- The three connections were checked against stand-ins, not yet with a real Zoom, Google or Microsoft account.
- Teams needs a work or school account whose admin allows transcripts for apps.

## 0.74.0

Meetings are written down as they happen, with who said what, on your own computer.

### New

- A meeting block follows a meeting live: the words, the time and who is speaking, from the microphone, or from the microphone and the sound of a call in Zoom, Google Meet, Teams or anything else.
- The words and the speakers are worked out on the computer form.md runs on. The first time, it downloads the programs and a model and checks them. No sound is sent to a service.
- After Stop, the whole recording is gone through once more for exact speakers. Names you gave and lines you corrected stay.
- Name a speaker, give a line to someone else, join two speakers, correct a line, listen again with the number of people, and save the transcript as VTT.
- Write a summary asks your AI provider with instructions you can read and change. Each decision and task names the line it comes from; form.md checks that and marks the ones that name none.
- Who saw this lists every agent and provider that got something from the meeting. Agents may read nothing of it until you allow it, after the meeting or while people speak.

### Changed

- Once speech is set up on the computer, a recording is no longer sent to an AI provider to be written down.

### Not there yet

- The macOS and Linux desktop apps cannot capture the sound of a call. Use form.md in Chrome or Edge there.
- Short interjections can be given to the wrong person.

Not tried for this version: Windows, macOS, Android and the packaged apps.

## 0.73.0

A repeated sentence is translated once, earlier translations can be searched by any words in them, and FormCite's PDFs are at hand while you translate.

### New

- Confirming a segment fills in the same text further down, in every page of the job, and one Undo takes that back. The job's menu chooses the ones that follow, all of them, or none. A segment can be set to be translated separately. Reviewed, approved and locked segments, and text a person wrote, are never replaced.
- Word count, in the job's menu, says how many segments, words and characters repeat, are in the memory, are similar or are new, for the whole job or only what is left, and saves as CSV with a count for each page.
- Look up, in the translation editor (Alt+K for the selected words), finds words inside earlier translations, not only whole sentences that are alike.
- Look up also finds the words in the PDFs of your FormCite library and shows the passage around them. FormCite can be connected from there.
- Agents have two more translation tools, `translation_analyse` and `translation_concordance`, and `form-md cli translate` has `analyse` and `phrase`.

### Changed

- Jobs started from this version on fill in repeated segments that follow. Jobs you already have stay as they are until you turn it on in their menu.
- After Confirm, the editor goes past the segments it is about to fill in.

### Fixed

- Citations on a translated page offer the page's own language when you edit them or use Update citations. Before, they kept the language of the source page.
- The citation language now starts at the usual country of a language, for example German for Germany and French for France, and traditional Chinese no longer starts as simplified.
- A double click on a citation opens one dialog, not two.
- `FORMCITE_DATA_DIR` may start with `~`, as it may in FormCite.

### Not there yet

- When only FormCite is told to keep its data in another folder, form.md cannot find it. Set `FORMCITE_DATA_DIR` for form.md too.
- On Android, form.md and FormCite cannot reach each other.
- Machine translation still needs the separate formtranslate program, which is not published yet.

Not tried for this version: Windows, macOS, Android and the packaged apps.

## 0.72.0

Pages can be translated in the workspace, with a memory, terms and review, and cite sources from your FormCite library.

### New

- Translate this page, in the page menu and Find a command, starts a translation job for one page or several, or for a Word, Markdown or XLIFF file. Each language gets a page of its own inside the source page, a translator, a reviewer and a due date, and people are told in their inbox when it is their turn.
- The translation editor shows the text sentence by sentence, with suggestions from the memory, your terms marked in the source, notes, locks and checks for lost placeholders, numbers, terms, punctuation and length.
- The workspace remembers approved translations and offers them again when the same or nearly the same text comes up. Text from pages that not everyone in the workspace can read stays out of the memory unless the job says to share it.
- Terms say how a word is to be translated, or that it must not be used. The memory goes in and out as TMX, the terms as TBX and CSV, and a job's segments as XLIFF.
- When the source page changes, only the segments whose text changed are marked to translate again, and blocks you add, move or remove follow in the translated page. Text typed straight into the translated page goes back into its segment.
- Translations in the sidebar lists the jobs as a table or a board.
- Citation and Bibliography in the slash menu cite from your own FormCite library, with page and chapter locators and one style and language for the page. Everyone who opens the page sees them, and Markdown, HTML and PDF exports keep them as formatted text.
- Agents have nine translation tools, and `form-md cli translate` does the same from a terminal.

### Changed

- A window still open from an older version is asked to reload before it opens a page that holds a citation, because it would remove the citation for everyone.

### Not there yet

- Machine translation needs the separate formtranslate program, which is not published yet. form.md does not carry it; everything else in translation works without it.
- FormCite answers only on its own computer, so sources can be added in the form.md app or in a browser on the same computer as the server, not on a server somewhere else.
- The bibliography of a translated page keeps its language until you use Update citations there.

Not tried for this version: Windows, macOS, Android and the packaged apps.

## 0.71.2

A fix release of 25 December 2026, about who can open what and about keeping what you typed. If you run form.md for other people, read Changed first: it says what they will notice. The first start brings the data folder up to date by itself and indexes every page for search once.

### Changed

- Sign-up with **Email domain allowed** needs mail and a **Public address** in the admin settings. form.md mails a link to the address, good for 24 hours, and makes the account only when the link is opened. A server without both refuses this kind of sign-up and says why: set them up, invite people, or use single sign-on. Invitations, single sign-on and the accounts you have are not affected.
- A person who is removed from a workspace loses what its groups and shared spaces gave them. This also holds for people removed before this version. Added again, they are in no group until someone puts them in one. A page shared with them by name stays shared until you remove that share.
- A private row is private. People who cannot open it no longer find it in the database's views, counts, charts, search, feed, relations or exports. Whoever made it private sees it everywhere as before.
- **Make private** says what is still open. When the page has a web site, share links or shares, the message says that they still work and where to turn them off; form.md does not turn them off for you.
- Making a page private, sharing it with the workspace, or moving it to where other people see it takes Full access, or being the person who made the page. With Can edit you still write, rename and put pages in order.
- A guest sees only their own entry in a page's sharing list, and no names of pages above theirs, there or in search. Members who cannot share a page see who has access without the email addresses.
- A published database shows only what its published views show, also on the pages of its rows, in its site map and for its pictures.
- A relation needs a database you can open, and a two-way relation one whose columns you may change.
- A picture you use as a cover, an icon or a site's preview must be one you can open yourself.
- A file whose page was deleted for good opens only for the person who uploaded it and for members who can open a page that shows it.
- Webhook events about pages that not every member can open leave out the title and what was changed, and say so with `data_omitted`. The page's id is still there, and a stream to a SIEM stays complete.
- Markdown and CSV exports hold every column and every row you can open, also those a view hides. When something is left out, the window says so and `Not in this export.txt` in the zip lists it.
- Deleting a user says how many of their private pages in shared workspaces stay behind closed.

### Fixed

- Text the server could not save, for example on a full disk, is kept and saved again, and the window says so meanwhile. It was dropped when the page closed.
- Text written offline is no longer lost when the server tidies the page up in the meantime. It is in **Page history** as Offline changes.
- Database cells and page titles changed while the connection or the server is gone are kept and sent later, also after a reload.
- Two databases that relate to each other no longer lock up under load, which only a restart cured.
- A database shows the latest value after several quick changes to one row.
- Saving a linked cell keeps its links to pages you cannot open.
- A page restored from the trash stays private when the page above it was private, and so do the trashed pages of a deleted shared space that was not open.
- With Can edit content you can undo deleting a row.
- A new share link or invitation works for a person whose earlier share has ended, and an ended share gets no more live updates.
- Turning off a share link no longer takes the page from a person you shared it with by name later.
- Sign-in works with Microsoft, Auth0, Keycloak and other providers whose keys carry a certificate chain.
- The address you return to after signing in, or after a site's password, is always on the same site.
- A duplicated page keeps its Style, and its pictures and files open for the people you share the copy with. Duplicating no longer holds up the server.
- Rows made from a template go to the end, in the order you make them.
- Importing a CSV keeps decimal commas: 2,50 is 2.5 and no longer 250. Numbers imported earlier are not changed.
- Importing a CSV accepts longer files in Chinese, Japanese, Korean and other scripts.
- Importing from Notion keeps a page's first lines when they read like "Note: call Ann".
- Days and weeks between two dates are right across the spring clock change, and one month after 31 January is the last day of February.
- Today and Now in buttons and automations follow your time zone.
- "This week" in filters and groups starts on the day your calendar starts on.
- Number and date filters on a formula or rollup leave out rows without a result.
- Search finds the words typed just before the server stopped.
- A table cell that claims an enormous span no longer uses up the server's memory.
- Uploaded fonts load on a site with its own domain.
- A restore that fails half way puts the data folder back as it was.
- Quitting the desktop app waits up to 115 seconds, instead of 8, for the last cloud sync to finish.

Not tried for this version: Windows, macOS, Android and the packaged apps.

## 0.71.1

A small fix release.

### Fixed

- Right-clicking the window no longer opens the browser's menu (Back, Refresh, Save as, Print). Text fields, the page's text and the terminal keep Cut, Copy and Paste, and form.md's own right-click menus work as before. In the desktop app the same holds inside an extension's panel, a demo and an embedded web page.
- A meeting recording is no longer lost by a refresh or a closed window. Until its transcript is in the page, F5, Ctrl+R, Alt+Left (Cmd+R and Cmd+[ on a Mac) and a mouse's Back button do not touch the page, and closing the window asks first. On a Mac, Quit in the form.md menu asks too.

## 0.71.0

The Form family's window, and an MCP server that answers even when form.md is closed.

### New

- Settings is two joined panels: the tabs float beside the window with a line to the chosen one. Drag the window by its top and it remembers its place; fold the tabs to icons; Up, Down, Home and End move between them.
- The menus in form.md's own titlebar work from the keyboard: Alt goes to the bar, Alt and a letter or F10 opens a menu, and the arrows move through it and to the next one. With a menu open, pointing at another opens it.
- An arrow on the sidebar's edge folds and unfolds it, and dragging the edge far to the left folds it too. Home, End and Enter work on the edge.
- Light, Graphite and Cocoa join the themes, so all 26 of the Form family's are here. form.md's own Dark, Warm light (before: Light) and light High contrast stay, at the end of the lists. The old Graphite is now called GitHub Dark and Night is NodeMode Dark; their colours did not change.
- `form-md run mcp`, the same words in every Form app. `--check` prints the app, its version and the number of tools. `--save-token` keeps your API token in this computer's password store, so it no longer has to stand in a settings file; `--forget-token` takes it out.

### Fixed

- The MCP server answers its first message and lists its tools when form.md is closed or no token is set, instead of looking broken. A tool that needs your pages says what is missing.
- The MCP server finds the open app when it runs on another port than 8750.
- The terminal panel shows its tour the first time only, also when you close the app in the middle of it. Preferences, Agent dock, shows it again.
- The theme, the widths and the other settings of the window are kept when the app starts on another port.

Not tried for this version: Windows, macOS, Android and the packaged apps.

## 0.70.0

The follow-ups 0.69.0 left open: database edits can be undone, the group names the server makes are in your language, and collapsed groups, renamed properties, row tags and custom colours stay where you put them.

### New

- Undo and redo for database edits: a cell, an option, a property (renamed, changed or deleted, with its values), a view setting, and rows added, moved or deleted. Mod+Z and Shift+Mod+Z (or Mod+Y) while a database view or a row's properties has the focus, and Undo database edit and Redo database edit in the Edit menu. Each gesture is one step. Changes that lose data on the server (changing a property's type, removing an option, a two-way relation) cannot be undone. In the page's text Mod+Z still undoes the page.

### Fixed

- Group names the server makes ("No" and the property, Checked, Unchecked, To do, In progress, Complete) show in your language in tables, boards, lists, galleries and charts. They were English in every language.
- Collapsed groups in tables, lists and galleries, and collapsed board lanes, are saved with the view, so they stay collapsed when the view is opened again.
- Renaming a property in the property editor saves when you click elsewhere; Escape in the name keeps the old one. Before, only Done saved it.
- The sidebar's Tags list includes tags that only database rows carry, with their counts.
- Custom option colours show in charts, in the graph view (nodes and legend) and on published boards, instead of the default colour.
- The upload messages of the Files and media cell (uploading, added, skipped) are translated in all 25 languages.
- The start bundle has room again (271.5 of 272 KB): the Trash view and the shared space dialog load when used.

## 0.69.0

Everything in a page, a database view or the sidebar that looks editable now is: tags keep their colours and can be renamed, colours can be anything you like, boards and lists edit in place, and pictures, files, links and embeds can be changed without deleting them.

### Fixed

- Tags: a colour picked for a tag that only database rows carry stays, on the page, in the sidebar's Tags list and after a restart. It used to flip back at once, because the tag list the window reloads left database rows out.
- Database views: Escape in a cell cancels what you typed instead of saving it. Renaming a view or setting a board column's limit saves when you click away, not only on Enter.
- Database views: a sort, filter, group or column change no longer comes back in the old order; the view waits for the change to be saved before it asks for its rows again. A view opened right after an edit elsewhere no longer shows stale rows.
- Database views: renaming an option and then picking its colour keeps both, cells show a renamed or recoloured option at once, and the colours in the option editor are shown (they were there but invisible).
- Database views: Copy link to view opens that view; Enter opens a focused calendar or timeline item; a timeline item without a date stays in sight.
- Pages: pictures, videos, audio, files, dividers, link cards, embeds, tables of contents and equations get their block handle and menu back (Caption, Duplicate, Move, Delete).
- Pages: Mod+K or the link button on a link shows its address so it can be changed; clearing it removes the link. Before, the link was removed at once, and with the cursor inside a link Mod+K opened Search.
- Pages: Link card, Embed and Media from a link in the slash list keep the cursor in their address box, so the address is no longer typed into the page.
- Pages: Viewing and Suggesting really are read-only for the title, description, icon, cover, tags and a row's properties.
- The breadcrumb's ... lists the pages it hides.

### New

- Rename tag, from a tag's menu on a page or a right-click in the sidebar's Tags list: every page and database row is renamed at once and keeps the colour. Renaming to a tag that exists asks before merging. Agents get `rename_tag` and `set_tag_color` (MCP, undone with `undo_run`), and the CLI `tags.rename` and `tags.color`.
- Custom colours: under the presets for tags and for select, multi-select and status options, Custom opens a full colour picker (wheel, field, sliders, hex, recent and saved colours). The text on a custom chip turns dark or white to stay readable in both themes.
- Grouped boards, tables, lists and galleries can hide the group for rows with no value (the "No tag" column), from the Group panel or the empty column's menu, saved with the view.
- Boards: rename or recolour a column from its menu, add one with Add a group, and drag columns into an order that is saved. Grouped tables rename and recolour an option from the group header.
- Lists and galleries: edit a row or card in place with its pencil, and drag to reorder or into another group. While a card is edited its empty properties show, so they can be filled from the card.
- Map: the page card's properties can be edited, the place too. Dragging an undated timeline item gives it a date.
- The block menu has Replace for pictures, videos, audio and files, Rename for files, and Edit link for link cards and embeds, each one undo step that keeps the caption and links to the block.
- Page icons from the sidebar's menu, the page menu and the Library, which now has the page menu (right-click, Menu key or Shift+F10). Shared spaces can have an icon.
- Tabs reorder by dragging or Mod+Shift+Left and Right.
- Templates: a workspace template can be opened to edit, or made a normal page again.

### Changed

- Formula, rollup, created and edited, and ID columns look read-only: a lock in the header, muted text and a plain cursor.
- The new strings are translated into all 26 languages.
- The colour picker comes from FormVis by way of FormMorpheus 0.89.0 (Apache-2.0), credited in NOTICES.md.

## 0.68.0

form.md comes to Android and joins the Form family's shared setup: more AI providers, a fuller terminal panel, and its own titlebar with the menus on Windows and Linux.

### New

- Android: form.md runs on Android 14 and newer (tablets, Samsung DeX, Chromebooks and phones) with the same server and window as the desktop app. Your workspace stays on the device.
- Android: a wide window with a mouse gets the desktop layout, a tablet touch-sized controls and a phone one column; the menu row (File, Edit, View, Extensions, Window, Help) shows on all of them and scrolls sideways when narrow.
- Android: Markdown, text, HTML, CSV, OPML, ENEX, JSON, ZIP, PDF, Word and Excel files open in form.md from other apps and from Share, straight into Import, up to 20 files and 100 MB at a time. Downloads go through Android's save sheet.
- Android: your workspace is encrypted on the device with a key that the Android Keystore protects. If that key cannot be unlocked, form.md does not start and says why; it never replaces the key.
- Android: the terminal panel opens with Providers and Termux agents. Claude Code, Codex, OpenCode and Grok Build start in Termux when Termux has them; otherwise the tab explains the two setup steps.
- Android: an Ollama tab takes the address of an Ollama server on your network or in Termux, lists its models and sets the one the AI tools use.
- Android: FormSlot, the family's codebase memory for agents, ships inside the app as its own program. FormSlot status in the Window menu says whether this build has it.
- Android: other Form apps signed with the same key (FormMCP, FormPortal, form.ext) can find form.md's server on the device.
- AI providers: Admin settings, AI offers OpenCode, OpenCode Go, xAI, OpenRouter, Ollama and LM Studio beside Anthropic, OpenAI, Google and your own OpenAI-compatible provider. OpenCode's GPT models use the Responses API and its Anthropic models the Messages API, chosen per model.
- Terminal panel: OpenCode, Grok Build and Ollama join Claude Code, Codex, Cursor and Antigravity. Programs that are not on the computer are listed under Not found with their install line and an Install button. A Providers tab shows the AI provider and model in use.
- Window: on Windows and Linux form.md draws its own titlebar with its menus, the title, and minimise, maximise and close, and the window resizes from every edge. On Linux, Preferences, Desktop app, Use the desktop's titlebar brings the desktop's frame back with the menus in a row under it.

### Changed

- Grok is called Grok Build everywhere.
- Cursor is also found as `cursor`, and Antigravity as `antigravity`. `form-md where` knows all seven programs.
- form.md reads FormPortal's chosen apps folder and install records the way FormPortal does, and the family list says where FormPortal installed each sibling app.
- The instance keeps the family's `providers` setting, written from its providers; keys stay in its encrypted store.
- The new menus, window buttons, settings and terminal panel tabs are translated into all 26 languages.
- macOS: unchanged; the menus stay in the menu bar at the top of the screen.
