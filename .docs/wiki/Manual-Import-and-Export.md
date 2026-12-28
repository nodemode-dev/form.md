# Manual: Import, Export and Templates

How to bring notes and data into form.md, take them out again, and start pages from templates.

## Import

File > Import (or **Import into this page** in a page's **...** menu) opens the import dialog. Drop files on it or **Choose files**, then **Import**. Each import reports what came in; large ones show progress (**Uploading**, **Reading the files**) and wait if another import is running.

What it reads: Markdown, plain text, HTML, XML, CSV and TSV (as databases), OPML outlines, ENEX (Evernote), JSON, ZIP archives of these, PDF, and Word (.docx) and Excel (.xlsx) files. Workspace settings, **Import and export**, has the same Import for the whole workspace.

In the sidebar, **Paste notes, an outline or Markdown** (**Paste text**) turns pasted text into pages.

## Export

**...** menu, **Export** (**Export page**), or Workspace settings, **Import and export**, **Export workspace**:

| Format | What you get |
| --- | --- |
| Markdown and CSV | Pages as Markdown files and databases as CSV, in a zip. Each CSV has every column and every row you can open, also those a view hides |
| HTML | Pages as web pages with their styles and uploaded fonts |
| PDF | The page as a PDF, with annotation marks |

**Include pages inside** exports the pages under it too. One export holds up to 5,000 pages. If something is left out of a zip, the window says so and the zip has a file, `Not in this export.txt`, that lists it. **Copy page as Markdown** (Shift+Mod+C) copies the open page to the clipboard instead. In the desktop app and a browser the file downloads; on Android, Android's save sheet asks where ([[Manual-Android-and-Touch]]).

## Templates

- **New from a template** (File menu) opens the templates: **All templates**, **Featured** and your workspace's own, with **Search templates**. Pick one to make a page from it.
- **Save as template** (**...** menu) makes the page a template for the workspace. It then leaves the sidebar; in the templates, **From this workspace**, its **Edit template** opens it to change it and **Stop using as a template** makes it a normal page again.
- A **Template button** in a page inserts a template's content when pressed.

## Backups

Exports are for moving content. To keep a whole instance safe, the admin's backups are on [[Backup-and-restore]].

## Related

[[User-Manual]] · [[Manual-Pages-and-Editor]] · [[Backup-and-restore]]
