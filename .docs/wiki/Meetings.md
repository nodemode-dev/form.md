# Meetings

A meeting block writes down what is said while it is said, works out who said it, and keeps the transcript with the page. The words and the speakers are worked out by the computer form.md runs on. No sound is sent to a service.

## Layout

| Path | What lives there |
|---|---|
| `internal/speech/` | The speech programs and models: the list with sizes and hashes, the download, running them |
| `internal/meeting/` | Meetings, their sound, lines and speakers, the live and the final pass, the summary, who saw what, the routes |
| `internal/ai/ask.go` | One question to a configured AI provider, used for the summary |
| `web/src/extensions/blocks/meeting-panel.ts` | The transcript under the notes, its menus and dialogs |
| `web/src/extensions/blocks/meeting-record.ts`, `meeting-tap.ts` | Recording in the window and sending the sound in small pieces |

## Recording

Start in the block offers the microphone alone, for people in one room, or the microphone and the sound of a call. With a call, your voice and the call are two channels: your lines are yours by name, and the call's voices are told apart. The sound of a call is what the browser or the system shares when it asks: a tab, or the whole system where that exists. Chrome and Edge share a tab's sound on every system and the system's sound on Windows. The desktop apps for macOS and Linux cannot capture the sound of a call; use form.md in Chrome or Edge there.

The first words show after about fifteen seconds. While the meeting runs the lines and speakers are provisional: speakers are worked out again every forty seconds. After Stop, the whole recording is gone through once more, and that result replaces the live one. A name you gave or a line you corrected in the meantime is kept. When the connection drops, the window keeps the sound and sends it when it is back.

## Setting speech up

The first time, form.md downloads what it needs into `speech` in the data folder and checks every file against the hash it was built with. Nothing is installed in the system.

| Model | Size | For |
|---|---|---|
| Whisper base | 207 MB | Following a live meeting on most computers |
| Whisper small | 639 MB | More accurate, slower |

| Part | From | Licence |
|---|---|---|
| sherpa-onnx, with ONNX Runtime | k2-fsa | Apache-2.0, MIT |
| Whisper | OpenAI | MIT |
| Silero VAD | Silero Team | MIT |
| pyannote segmentation 3.0 | Hervé Bredin and others | MIT |
| WeSpeaker voxceleb resnet34 LM | WeNet community, trained on VoxCeleb | CC BY 4.0 |

Linux, macOS and Windows are covered on Intel and ARM processors. With Whisper base on two processor cores of a small server, the words took about an eighth of the sound's length and the speakers about a fifth.

## What is kept

The transcript is in the database. The sound is kept in pieces in `meetings` in the data folder, encrypted when the data folder is, and is deleted when the final pass is done, unless Keep the sound afterwards is on. Sound is not in backups.

A line can be corrected, given to another speaker, and a speaker can be named or joined with another. Save the transcript writes a VTT file. Delete the transcript removes lines, speakers and sound for everyone and leaves the notes.

## The summary

Write a summary asks the AI provider an admin set up in the instance settings. The dialog says what is sent and shows the instructions, which can be changed. Every decision and action item has to end with the time of the line it comes from. form.md checks each time against the transcript: a time no line has is removed, and a point without one is marked `(no line)`. A click on a time in the notes goes to the line.

The summary is written into the block as ordinary text and can be edited like the rest of the page.

## Who saw this

Every meeting keeps a list of the agents and providers that were given something from it: who, what, how much and when. It is in the meeting's options.

Agents may read nothing of a meeting until a person who can edit the page allows it: the transcript after the meeting, or while people speak. This holds for API tokens and for agents that work through form.md.

## Routes

`GET /api/openapi.json` lists every one.

| Route | What it does |
|---|---|
| `/api/speech` | Whether speech is ready, which models there are, the download |
| `/api/meetings` | The meeting of a block, by `page_id` and `block_id`; `POST` starts one |
| `/api/meetings/{id}` | `GET` with `since`, `PATCH`, `DELETE`; under it `audio`, `stop`, `again`, `summary`, `speakers`, `lines`, `access` and `transcript.vtt` |

## The contract

1. A meeting's text leaves the server only through `internal/meeting`, which checks the page's level, asks whether agents may read, and writes the access note.
2. Sound is written and read only through the data folder's key.
3. The final pass never changes a line a person corrected or a name a person gave.

## Related

[[Manual-Pages-and-Editor]] · [[Agents-and-MCP]] · [[Backup-and-restore]] · [[Architecture]]
