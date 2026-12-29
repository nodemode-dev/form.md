# Translation

form.md translates pages and keeps the work in order: a job for one page, several pages or an imported file, one or more target languages, people to translate and review, and a memory of what was approved. A language can be split between several translators, and a project keeps several jobs together on one board. All of it works without machine translation, which is installed from Settings with one button.

## Layout

| Path | What lives there |
|---|---|
| `internal/translation/` | Jobs, target languages, segments, files, background tasks, the client of the machine translation program, the routes |
| `internal/translation/tm/` | The translation memory, the term base, exchange files, checks and the sentence splitter |
| `internal/translation/carrier/` | Reading a file's text, writing the translation back into it, and making new files |
| `internal/translation/shares.go`, `projects.go` | A language split between translators; projects and who has what |
| `internal/helper/` | The program that translates by machine and converts files: the list of parts with hashes, the download, running it |
| `internal/doc/nodes.go` | Reading a page's blocks and writing text into them in place, so open editors change live |
| `internal/transfer/single.go` | One Markdown file into a page |
| `internal/mcp/tools_translation.go` | The agents' tools |
| `cmd/form-md/translate.go` | `form-md cli translate` |

## Jobs, languages and pages

A job has a source language and one or more target languages. Each language gets a page of its own inside its source page, so it starts with the same readers. It holds the source text until its segments are translated. Deleting a job leaves the pages.

A language goes from `new` to `translating`, `review` and `approved`. Assigning a person or a reviewer, a due date that passes, a review, a return and an approval reach people through the inbox, and by mail and push where those are on.

## Splitting a language between translators

Split between translators, in the menu of a language, gives each person a run of paragraphs. You set each person's share of the words, and the split falls between paragraphs. Keep each page with one person splits between pages instead. A part has a due date of its own, and one person can have several.

- Everyone sees the whole text. Only the part's translator, the reviewer, whoever started the job, the language's own translator and a workspace admin can change a segment of a part; for others the answer is `not_your_part`. Notes are open to everyone.
- In the editor, My part shows only your segments. Hand in my part says it is done, and is refused while segments of it are not translated. When the last part is handed in, the language goes to its reviewer.
- Give to, in the menu of a segment, moves everything from there to the end of the part to the next person. Splitting again hands the paragraphs out anew; what is translated stays.
- A paragraph added to the source page goes to the part it was added in, and that part opens again.

## Projects

A project keeps the jobs of one piece of work together. It has a source language, a due date and, for each target language, its translators and reviewer. A file or page added to the project gets those languages and people, and with more than one translator a language is split between them at once.

The board shows each file or page against each language, with its state, people, due date and words done, and under it who has what: words left, words to review, the next due date and what is late. A person sees the jobs whose pages they may see. Deleting a project keeps its translations.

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
| PDF | yes, with file conversion | as a PDF, Word or other file with the layout rebuilt | yes, with file conversion; without it from one page |
| Word 97-2003 (`.doc`, `.dot`) | yes, with file conversion | as `.docx` or another format | no |

Every paragraph, cell, caption, note, header and chart label becomes a paragraph of the source page, in the file's order. A picture, a note mark, a formula or a tab inside a sentence is a placeholder such as `{1}`. Text with a look of its own, such as one coloured phrase, stands between two of them. Text that is struck out as a tracked change stays as it is. Bibliography entries and computed fields are kept.

Save the translated file, under Files, says before you save how many segments still have the source text, whether a paragraph could not be placed exactly, and whether paragraphs were added to the source page that the file does not have. A placeholder that a translation lost is put at the end of its paragraph, so no picture goes missing.

With file conversion installed, a FormTxt, Word, OpenDocument, RTF or HTML file also comes back in any of the other formats with its styles, pictures, tables and page setup. Without it, a file in another format has a plain layout made from the translated page.

### File conversion

An instance admin installs it once under Settings, Translation, or from New translation when a file needs it. It is FormTxt's own code for reading and writing files, run by form.md on this server: FormTxt does not have to be installed, and nothing is sent anywhere.

A PDF has no paragraphs of its own, so form.md works them out from where the text stands: lines become paragraphs, two columns are read one after the other, and pictures and tables are kept where they can be found. The translated file is laid out anew, in one column. Look through it before you send it.

- An old Word file keeps its text, styles, tables and pictures; footnotes, text boxes and drawings are left out, and New translation says how many. Save it as `.docx` in Word or LibreOffice first when you need them.
- A PDF that is only scanned pictures has no text to translate and is refused. Run text recognition on it first.
- A PDF in Arabic, Hebrew, Thai, Hindi or a similar script cannot be made, because letters in these scripts join and stack in ways the PDF writer does not do. Save a Word file instead.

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
| split a language, change a part, put a job in a project | edit access to the source pages, or to have started the job |
| make, change or delete a project | write access to the workspace |
| install or remove a model, the translation program or file conversion | an instance admin in a signed-in window |

Approved segments go into the workspace's memory only when everyone in the workspace can read both pages, or when the job was started with `share_memory`. Guests are never shown the memory. A job without a title of its own is shown under the title of the first of its pages the person may see. When all its pages move to another workspace the job moves with them; approved text of a page that is no longer in the job's workspace goes into no memory.

## Machine translation

form.md starts the program when it is first needed, talks to it over standard input and output, and stops it after ten idle minutes or with the server. It opens no port, is never started through a shell, and gets no `FORMMD_` variable. When it ends during a request it is started once more; a request that takes too long ends it.

Settings, Translation, Install downloads the program into `helper` in the data folder, 27 to 49 MB, checks every file against the hash form.md was built with, and starts it once to see that it runs. It touches nothing else on the computer. Then install a model for the languages you need. File conversion is a download of its own, about 82 MB on Linux.

| Computer | Translation program | Needs |
|---|---|---|
| Linux on Intel or AMD | The published formtranslate worker | glibc 2.35, such as Ubuntu 22.04 or Debian 12 |
| Windows | The published formtranslate worker | Windows 10 |
| Mac with an Intel processor | The published formtranslate worker | macOS 14 |
| Mac with Apple silicon, Linux on ARM | formtranslate with a Python and CTranslate2's own packages | macOS 11, or glibc 2.28 |

Alpine Linux is not covered. None of these holds Intel's Math Kernel Library or Intel's OpenMP library. CTranslate2's own packages for Intel and AMD processors do, under Intel's licences, which is why the published worker is built from source without them. Version 0.78.0 used those packages; a later version deletes them when it starts, and the program is installed again with the same button.

| Part | Licence |
|---|---|
| Python, from python-build-standalone or inside the worker | PSF, with the licences of the libraries in it |
| CTranslate2, oneDNN, LLVM's OpenMP, SentencePiece, NumPy, PyYAML | MIT, Apache-2.0, Apache-2.0 with the LLVM exception, BSD |
| The published worker as a whole | Apache-2.0; its `THIRD-PARTY-NOTICES.txt` and `licences` folder come with it |
| python-docx, pdfplumber, pypdf, pypdfium2, ReportLab, Pillow, lxml and what they need | MIT, BSD, Apache-2.0, MIT-CMU |
| Fonts put into PDF files | SIL Open Font License 1.1 |
| FormTxt's file code and formtranslate, part of form.md | see [NOTICES](https://github.com/nodemode-dev/form.md/blob/main/NOTICES.md) |

To use another copy, `FORMMD_TRANSLATE_WORKER` names the program: its path, a Python that has formtranslate installed, or a folder holding one. Without it and without the installed program, form.md looks in `translate` in the data folder for `formtranslate-worker` (the program or the folder it comes in), `bin/formtranslate-worker` or `venv`. Models are kept in that folder too. A `.bat` or `.cmd` file is refused.

## Routes

All are under `/api/translation`. `GET /api/openapi.json` lists every one.

| Route | What it does |
|---|---|
| `GET /api/translation/jobs` | Jobs, by `workspace_id`, `page_id`, `mine=1` or `state` |
| `POST /api/translation/jobs` | Start one: `pages`, `src`, `targets`, and `assignee`, `reviewer`, `due_at`, `note`, `share_memory` |
| `/api/translation/projects` | Projects of a workspace, by `workspace_id`; `POST` makes one. `/{id}`: `GET`, `PATCH`, `DELETE`. A job joins one with `project_id` |
| `targets/{lang}/parts` | `PUT` splits the language between `people` (`user_id`, `weight`, `due_at`), or joins it again with an empty list; `PATCH` one part by id: its person, due date, `state` (`open` or `done`), or the segments `from` and `to` that move into it |
| `/api/translation/programs` | The translation program and file conversion: installed, size, download; `POST` or `DELETE` with `/{part}` |
| `POST /api/translation/jobs/import` | Start one from a FormTxt, Word, PDF, OpenDocument, RTF, HTML, EPUB, Markdown, text or XLIFF file (multipart, `file`) |
| `/api/translation/jobs/{id}` | `GET`, `PATCH`, `DELETE`; languages under `targets/{lang}` |
| `targets/{lang}/segments` | Segments with `from`, `count`, `state` and `q`; `PATCH` one by id, with `updated_at` to refuse a write over someone else's |
| `targets/{lang}/pretranslate` | `POST` fills from the memory, then by machine, in the background; `DELETE` stops it |
| `targets/{lang}/check`, `approve`, `refresh`, `xliff` | Checks, approval of several segments, following the source page now, and XLIFF out and in |
| `targets/{lang}/file` | The translated file: the original's format, or `format` as `ftxt`, `docx`, `dotx`, `odt`, `rtf`, `html`, `md`, `epub`, `txt` or `pdf`; `check=1` answers with what is open or left out |
| `targets/{lang}/restore` | Takes back what a write filled in |
| `targets/{lang}/analysis` | Segments, words and characters by band; `left=1` counts only what is not translated |
| `/api/translation/memory/lookup`, `/api/translation/memory/phrase`, `/api/translation/terms` | The shared memory and terms; each needs `workspace_id` |
| `tmx`, `tbx`, `terms.csv` under the same root | The memory as TMX and the terms as TBX, out and in, and terms in from CSV; each needs `workspace_id` |
| `/api/translation/worker` | What machine translation has and what is missing |

## The contract

1. `internal/translation/tm` holds the scores, terms, checks and file formats; nothing else computes them.
2. Text reaches a target page only through `internal/doc`, as the person who caused it.
3. A file is delivered by replacing text in the original, never by building a likeness of it. Another format is made from that delivered original.
4. A new route checks the pages' levels through `fill` or `workspace`, never the token type.

## Related

[[API-and-agents]] · [[Agents-and-MCP]] · [[Configuration]] · [[Architecture]]
