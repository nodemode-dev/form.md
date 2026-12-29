# Translation

form.md translates pages and keeps the work in order: a job for one page, several pages or an imported file, one or more target languages, people to translate and review, and a memory of what was approved. All of it works without machine translation, which is a separate program the owner can add.

## Layout

| Path | What lives there |
|---|---|
| `internal/translation/` | Jobs, target languages, segments, files, background tasks, the client of the machine translation program, the routes |
| `internal/translation/tm/` | The translation memory, the term base, exchange files, checks and the sentence splitter |
| `internal/translation/carrier/` | Reading a file's text, writing the translation back into it, and making new files |
| `internal/doc/nodes.go` | Reading a page's blocks and writing text into them in place, so open editors change live |
| `internal/transfer/single.go` | One Markdown file into a page |
| `internal/mcp/tools_translation.go` | The agents' tools |
| `cmd/form-md/translate.go` | `form-md cli translate` |

## Jobs, languages and pages

A job has a source language and one or more target languages. Each language gets a page of its own inside its source page, so it starts with the same readers. It holds the source text until its segments are translated. Deleting a job leaves the pages.

A language goes from `new` to `translating`, `review` and `approved`. Assigning a person or a reviewer, a due date that passes, a review, a return and an approval reach people through the inbox, and by mail and push where those are on.

## Segments

A segment is a sentence of a block, a caption, a button's label, or the page's title or description. `{1}`, `{2}` and so on stand for formatting, links, mentions, formulas and other parts that are not text, and a translation keeps every one of them. Code blocks, formulas, embeds, databases and mirrored blocks are copied and not translated.

A segment is `new`, `draft`, `translated`, `reviewed` or `approved`. When the source page changes, the segments whose text changed become `new`, keep their translation and say what it was made from; the other segments are left alone, and blocks added, moved or removed in the source follow in the target page. An approved language opens again when its source changes.

Text goes from the segments to the target page, and what a person types straight into the target page goes back into the segments a few seconds later: a new or draft segment becomes a draft, an approved one is only translated again. A write to a segment that was changed on the page a moment before is refused with `segment_changed`. Some typed text has no place in a segment: formatting, a link or a citation the source does not have, a sentence that was deleted, or a locked segment. Then the page keeps it, a write to that block answers `"page": "kept"`, and the block does not follow the source until the same write is sent with `"replace": true` or the page is put right.

A citation in the target page keeps the style and language it was last formatted in there, until the citation changes in the source. Citations and the bibliography are not formatted in the target language by themselves: open the target page and use Update citations, which starts at the page's own language.

## Repeated text

When a segment becomes translated, reviewed or approved, the segments of the same language in the job with exactly the same source text get its translation, with the origin `repeat` and the state `translated`. The job's `repeats` says which: `forward` (those that come after it, the default for a new job), `all` or `off` (a job made before v0.73.0). A segment is filled when it is empty, was filled this way before, or holds a memory or machine draft nobody confirmed. It is left alone when it is locked, reviewed, approved, written by a person, or `solo`, which means it is translated separately.

A write that filled others answers with `filled` (what they are now) and `prior` (what they were). `POST targets/{lang}/restore` with `prior` and `wrote`, the `updated_at` of each filled segment, puts back the ones nobody has touched since.

`targets/{lang}/analysis` sorts every segment into one band: `repeat` (the same text came earlier in the job), `context` and `100` (in the memory, with and without the same neighbours), `95`, `85` and `75` (the lower end of how alike the closest text in the memory or earlier in the job is), and `new`. Over 5000 different texts, the comparison inside the job is left out and `inside` is `false`.

`memory/phrase` finds words in the source side of the memory, whole words in the order given, newest first.

## Files in and out

A job can start from a file, and the translation goes back into that same file: only the words change. Styles, pictures, tables, headers, notes, tracked changes and page setup stay as they are, because form.md keeps the file with the job and replaces the text in place.

| Format | In | Back into the same file | A new file from any job |
|---|---|---|---|
| FormTxt (`.ftxt`) | yes | yes | yes |
| Word (`.docx`, `.dotx`, `.docm`) | yes | yes | `.docx`, `.dotx` |
| OpenDocument (`.odt`, `.ott`) | yes | yes | `.odt` |
| RTF, HTML, EPUB, plain text | yes | yes | yes |
| Markdown | yes, as pages | no | yes |
| PDF | no | no | from one page, with form.md's own PDF export |
| Word 97-2003 (`.doc`) and PDF files | open them in FormTxt first and save as `.ftxt` | | |

Every paragraph, cell, caption, note, header and chart label becomes a paragraph of the source page, in the file's order. A picture, a note mark, a formula or a tab inside a sentence is a placeholder such as `{1}`. Text with a look of its own, such as one coloured phrase, stands between two of them. Text that is struck out as a tracked change stays as it is. Bibliography entries and computed fields are kept.

Save the translated file, under Files, says before you save how many segments still have the source text, whether a paragraph could not be placed exactly, and whether paragraphs were added to the source page that the file does not have. A placeholder that a translation lost is put at the end of its paragraph, so no picture goes missing.

A new file has a plain layout made from the translated page. To have a FormTxt file's layout in another format, save the `.ftxt` and export it from FormTxt.

Limits: headers and footers of RTF files are not translated; text direction is not switched in the original file for right-to-left languages; files are up to 64 MB and 20,000 paragraphs.

## Checks and approval

`targets/{lang}/check` reports, per segment: an empty translation, one that equals its source, lost placeholders, numbers that differ, terms that are missing or forbidden, two spaces in a row, end punctuation, a length that differs a lot, `inconsistent` (the same source is also translated in another way in this job) and `same-target` (two different sources of twelve characters or more share one translation).

A person can accept a finding with a reason: `POST targets/{lang}/segments/{sid}/accept` with `rule` and `reason`; an empty reason takes it back. The acceptance belongs to the source and the translation as they were, so it ends when either changes. An empty translation cannot be accepted, and agents cannot accept anything.

With `strict` on for a job, a segment with an open finding cannot be approved by anyone, one by one, all at once or by an agent. The answer is `has_problems` with how many are left. Jobs start with it off.

`targets/{lang}/segments/{sid}/history` lists up to thirty earlier versions of a translation with who wrote each and when. Drafts of one person in a row count as one.

## Who may do what

Access is the access to the pages, checked on every request.

| To | A person needs |
|---|---|
| see a document of a job | view access to both the source page and the target page |
| translate | content access to the target page |
| review and approve | edit access to the target page, or content access and to be the reviewer |
| start a job | content access to the source page |
| assign, set a due date, add or remove a language, delete | edit access to the source pages, or to have started the job |
| read the memory and terms | membership of the workspace |
| change the memory and terms | write access to the workspace |
| install or remove a model | an instance admin in a signed-in window |

Approved segments go into the workspace's memory only when everyone in the workspace can read both pages, or when the job was started with `share_memory`. Guests are never shown the memory. A job without a title of its own is shown under the title of the first of its pages the person may see. When all its pages move to another workspace the job moves with them; approved text of a page that is no longer in the job's workspace goes into no memory.

## Machine translation

form.md starts the program when it is first needed, talks to it over standard input and output, and stops it after ten idle minutes or with the server. It opens no port, is never started through a shell, and gets no `FORMMD_` variable. When it ends during a request it is started once more; a request that takes too long ends it.

`FORMMD_TRANSLATE_WORKER` names the program: its path, a Python that has formtranslate installed, or a folder holding one. Unset, form.md looks in `translate` in the data folder for `formtranslate-worker` (the program or the folder it comes in), `bin/formtranslate-worker` or `venv`. Models are kept in that folder too. A `.bat` or `.cmd` file is refused.

## Routes

All are under `/api/translation`. `GET /api/openapi.json` lists every one.

| Route | What it does |
|---|---|
| `GET /api/translation/jobs` | Jobs, by `workspace_id`, `page_id`, `mine=1` or `state` |
| `POST /api/translation/jobs` | Start one: `pages`, `src`, `targets`, and `assignee`, `reviewer`, `due_at`, `note`, `share_memory` |
| `POST /api/translation/jobs/import` | Start one from a FormTxt, Word, OpenDocument, RTF, HTML, EPUB, Markdown, text or XLIFF file (multipart, `file`) |
| `/api/translation/jobs/{id}` | `GET`, `PATCH`, `DELETE`; languages under `targets/{lang}` |
| `targets/{lang}/segments` | Segments with `from`, `count`, `state` and `q`; `PATCH` one by id, with `updated_at` to refuse a write over someone else's |
| `targets/{lang}/pretranslate` | `POST` fills from the memory, then by machine, in the background; `DELETE` stops it |
| `targets/{lang}/check`, `approve`, `refresh`, `xliff` | Checks, approval of several segments, following the source page now, and XLIFF out and in |
| `targets/{lang}/file` | The translated file: the original's format, or `format` as `ftxt`, `docx`, `dotx`, `odt`, `rtf`, `html`, `md`, `epub` or `txt`; `check=1` answers with what is open or left out |
| `targets/{lang}/restore` | Takes back what a write filled in |
| `targets/{lang}/analysis` | Segments, words and characters by band; `left=1` counts only what is not translated |
| `/api/translation/memory/lookup`, `/api/translation/memory/phrase`, `/api/translation/terms` | The shared memory and terms; each needs `workspace_id` |
| `tmx`, `tbx`, `terms.csv` under the same root | The memory as TMX and the terms as TBX, out and in, and terms in from CSV; each needs `workspace_id` |
| `/api/translation/worker` | What machine translation has and what is missing |

## The contract

1. `internal/translation/tm` holds the scores, terms, checks and file formats; nothing else computes them.
2. Text reaches a target page only through `internal/doc`, as the person who caused it.
3. A file is delivered by replacing text in the original, never by building a likeness of it.
4. A new route checks the pages' levels through `fill` or `workspace`, never the token type.

## Related

[[API-and-agents]] · [[Agents-and-MCP]] · [[Configuration]] · [[Architecture]]
