# Meetings

A meeting block writes down what is said while it is said, works out who said it, and keeps the transcript with the page. The words and the speakers are worked out by the computer form.md runs on. No sound is sent to a service.

## Layout

| Path | What lives there |
|---|---|
| `internal/speech/` | The speech programs and models: the list with sizes and hashes, the download, running them |
| `internal/meeting/` | Meetings, their sound, lines and speakers, the live and the final pass, the summary, who saw what, the routes |
| `internal/soundin/`, `src-tauri/src/system_sound.rs` | What the computer plays and the microphone, in the desktop apps |
| `internal/meeting/connect.go`, `official.go` | Signing in to Zoom, Google Meet and Teams; reading transcripts and putting their names on lines |
| `internal/ai/ask.go` | One question to a configured AI provider, used for the summary |
| `web/src/extensions/blocks/meeting-panel.ts` | The transcript under the notes, its menus and dialogs |
| `web/src/extensions/blocks/meeting-record.ts`, `meeting-tap.ts` | Recording in the window and sending the sound in small pieces |

## Recording

Start in the block offers the microphone alone, for people in one room, or the microphone and the sound of a call. With a call, your voice and the call are two channels: your lines are yours by name, and the call's voices are told apart. In a browser the sound of a call is what you share when it asks: a tab, or the whole system where that exists. Chrome and Edge share a tab's sound on every system and the system's sound on Windows.

The desktop apps for macOS and Linux record what the computer plays, so there is nothing to share, and a call in Zoom's, Teams' or any other program is heard too. On a Mac this needs macOS 14.4 or newer and your permission, asked the first time (System Settings, Privacy and Security, System Audio Recording). On Linux it needs PulseAudio, or PipeWire with its PulseAudio part, which most desktops have; when you change the speakers or headphones during a call, the recording follows. Everything the computer plays is recorded, so stop music first.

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

## Names from the call

A call's own service knows who spoke. There are three ways to use that.

- **Zoom, Google Meet and Teams.** Names from the call, in the meeting's options, fetches the transcript the service made of a finished meeting. Its names go on the lines form.md recorded, matched by their words, and the words you have stay. A meeting that was not recorded in form.md can be brought in the same way, from Start.
- **A transcript file.** VTT, SRT, Zoom's saved captions, and the Word and text files Teams and Google Meet make.
- **A recording.** One file is written down like a live meeting. With one file for each person, every line has the right name: Zoom makes them when Record a separate audio file for each participant is on in its settings for local recordings. The names come from the file names.

An admin sets each service up once for the server, and every person then connects an account of their own. The dialog shows the return address to register.

| Service | What to make | What the person needs |
|---|---|---|
| Zoom | A General app, user-managed, with `cloud_recording:read:list_user_recordings` and `cloud_recording:read:list_recording_files`. It is free and need not be published for your own account | A plan with cloud recording, and Audio transcript on |
| Google Meet | An OAuth client for a web application, with the Google Meet REST API turned on and the scope `meetings.space.readonly` | A Workspace edition with transcripts. Google deletes the list of what was said 30 days after the meeting |
| Microsoft Teams | An app registration in Entra with `OnlineMeetings.Read`, `OnlineMeetingTranscript.Read.All` and `Calendars.Read`, approved by an admin | A work or school account. An admin can turn transcripts or speaker names off |

Zoom's paid Developer Pack is only for its live feed of a call's sound and transcript. form.md does not use that feed: it hears the call on your computer and takes names from the finished recording.

Access is read only. Each person's grant is encrypted in the database, used only for that person, and removed with Disconnect. form.md asks only the three services' own addresses.

## The summary

Write a summary asks the AI provider an admin set up in the instance settings. The dialog says what is sent and shows the instructions, which can be changed. Every decision and action item has to end with the time of the line it comes from. form.md checks each time against the transcript: a time no line has is removed, and a point without one is marked `(no line)`. A click on a time in the notes goes to the line.

The summary is written into the block as ordinary text and can be edited like the rest of the page.

## Who saw this

Every meeting keeps a list of the agents and providers that were given something from it: who, what, how much and when. It is in the meeting's options.

Agents may read nothing of a meeting until a person who can edit the page allows it: the transcript after the meeting, or while people speak. This holds for API tokens and for agents that work through form.md. Agents cannot change this setting.

An agent has two tools. `meeting_list` shows the meetings of the pages it may open and whether it may read each. `meeting_transcript` gives the lines with speaker and time, from any second on, so an agent can follow a running meeting. It writes notes with the ordinary page tools, and each run can be undone.

## Routes

`GET /api/openapi.json` lists every one.

| Route | What it does |
|---|---|
| `/api/speech` | Whether speech is ready, which models there are, the download |
| `POST /api/speech/sound/{channel}` | The computer's own sound, `mic` or `call`, as it plays; only in the desktop app, only for a signed-in window |
| `/api/meetings` | The meeting of a block, by `page_id` and `block_id`; `POST` starts one |
| `/api/meetings/{id}` | `GET` with `since`, `PATCH`, `DELETE`; under it `audio`, `stop`, `again`, `summary`, `speakers`, `lines`, `access` and `transcript.vtt` |
| `/api/meeting-services` | The three services: set up, connected, recent meetings, sign-in and its return address |
| `/api/meetings/official` | A transcript from a service or a file, for a new meeting or for the names of one |

## The contract

1. A meeting's text leaves the server only through `internal/meeting`, which checks the page's level, asks whether agents may read, and writes the access note.
2. Sound is written and read only through the data folder's key.
3. The final pass never changes a line a person corrected or a name a person gave.

## Related

[[Manual-Pages-and-Editor]] · [[Agents-and-MCP]] · [[Backup-and-restore]] · [[Architecture]]
