# Translation

form.md translates pages and keeps the work in order: a job for one page, several pages or an imported file, one or more target languages, people to translate and review, and a memory of what was approved. All of it works without machine translation, which is a separate program the owner can add.

## Layout

| Path | What lives there |
|---|---|
| `internal/translation/` | Jobs, target languages, segments, files, background tasks, the client of the machine translation program, the routes |
| `internal/translation/tm/` | The translation memory, the term base, exchange files, checks and the sentence splitter |
| `internal/doc/nodes.go` | Reading a page's blocks and writing text into them in place, so open editors change live |
| `internal/transfer/single.go` | One Word or Markdown file into a page |
| `internal/mcp/tools_translation.go` | The agents' tools |
| `cmd/form-md/translate.go` | `form-md cli translate` |

## Jobs, languages and pages

A job has a source language and one or more target languages. Each language gets a page of its own inside its source page, so it starts with the same readers. It holds the source text until its segments are translated. Deleting a job leaves the pages.

A language goes from `new` to `translating`, `review` and `approved`. Assigning a person or a reviewer, a due date that passes, a review, a return and an approval reach people through the inbox, and by mail and push where those are on.

## Segments

A segment is a sentence of a block, a caption, a button's label, or the page's title or description. `{1}`, `{2}` and so on stand for formatting, links, mentions, formulas and other parts that are not text, and a translation keeps every one of them. Code blocks, formulas, embeds, databases and mirrored blocks are copied and not translated.

A segment is `new`, `draft`, `translated`, `reviewed` or `approved`. When the source page changes, the segments whose text changed become `new`, keep their translation and say what it was made from; the other segments are left alone, and blocks added, moved or removed in the source follow in the target page. An approved language opens again when its source changes.

Text goes from the segments to the target page, and what a person types straight into the target page goes back into the segments a few seconds later: a new or draft segment becomes a draft, an approved one is only translated again. A write to a segment that was changed on the page a moment before is refused with `segment_changed`. Some typed text has no place in a segment: formatting, a link or a citation the source does not have, a sentence that was deleted, or a locked segment. Then the page keeps it, a write to that block answers `"page": "kept"`, and the block does not follow the source until the same write is sent with `"replace": true` or the page is put right.

A citation in the target page keeps the style and language it was last formatted in there, until the citation changes in the source. The bibliography is not formatted in the target language by itself: open the target page and use Update citations.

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
| `POST /api/translation/jobs/import` | Start one from a Word, Markdown or XLIFF file (multipart, `file`) |
| `/api/translation/jobs/{id}` | `GET`, `PATCH`, `DELETE`; languages under `targets/{lang}` |
| `targets/{lang}/segments` | Segments with `from`, `count`, `state` and `q`; `PATCH` one by id, with `updated_at` to refuse a write over someone else's |
| `targets/{lang}/pretranslate` | `POST` fills from the memory, then by machine, in the background; `DELETE` stops it |
| `targets/{lang}/check`, `approve`, `refresh`, `xliff` | Checks, approval of several segments, following the source page now, and XLIFF out and in |
| `/api/translation/memory/lookup`, `/api/translation/terms` | The shared memory and terms; each needs `workspace_id` |
| `tmx`, `tbx`, `terms.csv` under the same root | The memory as TMX and the terms as TBX, out and in, and terms in from CSV; each needs `workspace_id` |
| `/api/translation/worker` | What machine translation has and what is missing |

## The contract

1. `internal/translation/tm` holds the scores, terms, checks and file formats; nothing else computes them.
2. Text reaches a target page only through `internal/doc`, as the person who caused it.
3. A new route checks the pages' levels through `fill` or `workspace`, never the token type.

## Related

[[API-and-agents]] · [[Agents-and-MCP]] · [[Configuration]] · [[Architecture]]
