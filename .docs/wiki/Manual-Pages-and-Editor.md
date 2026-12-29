# Manual: Pages and the Editor

A page is a title, an optional icon and cover, and a body of blocks: text, headings, lists, to-dos, toggles, callouts, code, diagrams, equations, pictures, files, embeds, buttons and databases. Everyone who opens a page edits the same document live; an agent writing through MCP merges with what you type.

## Writing

- **Title:** type it, then Enter moves into the body.
- **The slash menu:** type a slash (/) to insert a block. It is grouped into **Basic blocks** (Text, Heading 1 to 3, Bulleted list, Numbered list, To-do list, Toggle, Quote, Callout, Code, Diagram), **Media** (Image, Video, Audio, File, embeds and **Media from a link**), **Layout** (Table of contents, Block equation, Inline equation, Citation, Bibliography, Breadcrumb, Columns), **Links** (Link to a page, Link card), data blocks (a database, **Linked view of a database**), **AI** and **Actions** (buttons). Type a word after the slash to filter. Account settings, Advanced decides whether the slash opens the menu only at the start of a line.
- **Markdown as you type:** `#` for headings, `-` for a bullet, `1.` for a numbered list, a fence of three backticks for code.
- **@ mentions:** `@` links a page or mentions a person (who then gets it in their Inbox) or sets a reminder.
- **Paste:** a link pasted on its own can become an embed, a link card or a plain link.

## Formatting

Select text for the toolbar: **Bold** (Mod+B), **Italic** (Mod+I), Underline (Mod+U), **Strikethrough** (Shift+Mod+X), **Inline code** (Mod+E), **Link** (Mod+K; on a link, or with the caret inside one, it shows the address to change, and an empty address removes the link), **Highlight** and colour, **Comment** (Shift+Mod+M), and **Ask AI** (Mod+J). Inline equation: Shift+Mod+E.

## Blocks

Every block has a handle on its left: drag it to move the block, click it for options: **Turn into** (another block type, or **a mirrored block** that shows the same content in several places), **Duplicate block** (Mod+D), **Move block up** and **Move block down** (Alt+Up and Alt+Down), **Copy link to block**, **Text alignment**, **Comment**, **Delete**. Pictures, videos and audio add **Caption** and **Replace**, files add **Replace** and **Rename**, and link cards and embeds add **Edit link**. Mod+Enter ticks or unticks a to-do.

- **Columns:** **Columns** from the slash menu; **Add a column**, **Remove the last column**, **Make columns equal**.
- **Diagrams:** Mermaid code shown as a diagram; large ones open as a preview you can pan, zoom and view full screen.
- **Images:** **Annotate** draws marks on a picture; marks can be picked, moved, recoloured and deleted.
- **Buttons:** **New button** or **Template button** inserts content or runs an action when pressed.

## Meetings

**Meeting notes** in the slash menu makes a block for your notes and the transcript of a meeting.

- **Start:** choose **Microphone** for people in the room, or **Microphone and the sound of a call**. In a browser, share the tab or window of the call with its sound; the macOS and Linux apps hear what the computer plays, and a Mac asks for permission once. The first time, **Set up speech recognition on this computer** downloads what is needed. The words and who said them are worked out on the computer form.md runs on.
- **While it runs:** write your notes in the block; the transcript grows below them. Speakers become exact after **Stop**.
- **Speakers and words:** click a name to name the person, give a line to someone else or join two speakers. Click a line to correct it.
- **A finished meeting:** **From Zoom, Google Meet or Teams** brings in a meeting's own transcript, and **A recording or a transcript file** opens a file. Choose several recordings at once when each holds one person. In **Meeting options**, **Names from the call** puts the call's names on lines you recorded.
- **Write a summary:** asks your AI provider, and names the time of the line each decision and task comes from. Points without one are marked. Click a time to go to the line.
- **Meeting options:** **Who saw this** lists every agent and provider that got something from the meeting. **Agents may read** is on **Nothing** until you change it. **Listen again**, **Save the transcript**, **Keep the sound afterwards** and **Delete the transcript** are here too.

See [[Meetings]] for what is stored and which programs are used.

## Translating a file

**Translations**, **New translation**, **Use a file** takes a FormTxt, Word, PDF, OpenDocument, RTF, HTML, EPUB, Markdown, text or XLIFF file. PDF and old `.doc` files need file conversion, which the dialog offers to install the first time. When the work is done, **Files**, **Save the translated file** gives the same file back in the new language with its layout, or with the same layout in another format. See [[Translation]].

- **Machine translation:** in **Settings**, **Translation**, choose **Install**, then a model for your languages.
- **Several translators:** **Split between translators**, in a translation's menu, gives each person a run of paragraphs. Each one works in **My part** and chooses **Hand in my part** at the end.
- **Projects:** **Translations**, **Projects** keeps the files and pages of one piece of work together, with who has what, the words left and what is late.

## Citations and bibliographies

Cite sources from your own FormCite library. FormCite answers only on the computer it runs on, so this works in the form.md app, or in a browser on the same computer as the form.md server.

- **Insert:** **Citation** in the slash menu, or **Insert citation** in **Find a command**. The first time, press **Connect** and approve form.md in FormCite, under its connections. Search your library, choose one or more sources, add a page, chapter or other locator, and choose the **Citation style** and **Citation language**. The page has one style: inserting a citation formats the others again, so numbers stay in order.
- **Bibliography:** **Bibliography** in the slash menu lists every source the page cites.
- **Update citations:** in **Find a command**, or a click on the bibliography, formats the whole page again in the style and language you choose, with the details your library has now. On a translated page it starts at that page's language.
- **Change one:** click a citation, or select it and press Enter.
- **Your PDFs while translating:** **Look up** in the translation editor finds words in the PDFs of your FormCite library and shows the passage around them.

The page keeps what each citation needs, so everyone who opens it sees the citations and the bibliography, and they are in the published page and in every export as plain formatted text. Abstracts, notes and keywords from your library are not copied to the page. Without FormCite, for example on a server that runs elsewhere, the dialog says why sources cannot be added; you can still change a locator, remove a source or write the citation's text by hand, and the next update formats it.

A source someone else added may not be in your library; the page's own copy of it is used. FormCite 0.20.1 and older cannot do that, so the dialog names the source and offers to add it to your library, or to format only the citation you are inserting. Citations inside a mirrored block are not counted with the page's own.

## Comments and discussions

**Comment on the selection** (Shift+Mod+M) or on a block. **Comments** (Mod+Alt+M) opens the page's comment pane, with open and **Resolved** comments; reply, resolve and reopen there.

## Page history

**...** menu, **Page history** lists saved versions (**Saved while editing**, **Saved by hand**, **Before a restore**, **Offline changes**). **Save the current version** keeps one by hand. Choose a version to compare, then **Restore this version**.

## Page style

**...** menu, **Style**: the page's font, size and width, **Focus mode**, typewriter scrolling and the word count (**Show or hide the word count**). **Save this style...** keeps a style to reuse; **Reset this page to the workspace style** goes back to the workspace default. Fonts uploaded to the workspace can be renamed or removed here.

## The page's ... menu

**Open**, **Open in new tab**, **Rename**, **Add icon** or **Change icon**, **Add a page inside**, **Add to favorites** or **Remove from favorites**, **Duplicate**, **Move to** (another place or **Move to top level**), **Copy link**, **Copy Markdown link**, **Share**, **Publish to the web**, **Make private** or **Share with the workspace**, **Available offline**, **Style**, **Page history**, **Analytics**, **Import into this page**, **Export**, **Save as template**, **Move to trash**.

## Find and replace

**Find in page** (Mod+F, Edit menu) searches the open page and replaces.

## Tags

Type in **Add tag** under the title to tag a page or a database row. Click a tag (or right-click it in the sidebar's **Tags** list) for its menu:

- **Show pages tagged** filters the sidebar to that tag.
- **Colour** sets the tag's colour for the whole workspace: **Automatic**, one of ten presets, or **Custom**, which opens the colour picker (a wheel, a field with a strip along hue, saturation, brightness, red, green, blue or Lab, slider sets, hex, recent and saved colours). A custom colour is stored as `#rrggbb` and the chip picks dark or light text by contrast, so it stays readable in light and dark themes. Escape in the picker puts the old colour back.
- **Rename tag** renames it on every page and database row that carries it, in one step, keeping its colour. Renaming to a tag that already exists asks before merging the two. Pages you cannot edit keep the old name, and a message says how many.

Agents do the same with the MCP tools `set_tag_color` and `rename_tag` (undone with `undo_run`), and the window commands `tags.color` and `tags.rename` (`form-md cli run tags.rename tag=Draft to=Drafts`).

## Databases

Databases are pages too: a table of rows with typed properties, and views over it (table, board, gallery, list, calendar, timeline, map, chart, heatmap, graph, dashboard, feed). See [[Data-views]].

## Related

[[User-Manual]] · [[Manual-Sharing-and-Publishing]] · [[Manual-Agents-and-AI]] · [[Data-views]]
