CREATE TABLE meetings (
  id TEXT PRIMARY KEY,
  page_id TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
  block_id TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT 'room',
  state TEXT NOT NULL DEFAULT 'live' CHECK (state IN ('live', 'finishing', 'done', 'failed')),
  started_at INTEGER NOT NULL,
  lang TEXT NOT NULL DEFAULT '',
  people INTEGER NOT NULL DEFAULT 0,
  keep_audio INTEGER NOT NULL DEFAULT 0,
  has_audio INTEGER NOT NULL DEFAULT 1,
  agents TEXT NOT NULL DEFAULT 'off' CHECK (agents IN ('off', 'after', 'live')),
  error TEXT NOT NULL DEFAULT '',
  rev INTEGER NOT NULL DEFAULT 1,
  base_rev INTEGER NOT NULL DEFAULT 1,
  created_by TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX meetings_block ON meetings (page_id, block_id, created_at);

CREATE TABLE meeting_speakers (
  id TEXT PRIMARY KEY,
  meeting_id TEXT NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
  n INTEGER NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  origin TEXT NOT NULL DEFAULT ''
);
CREATE INDEX meeting_speakers_of ON meeting_speakers (meeting_id, n);

CREATE TABLE meeting_channels (
  meeting_id TEXT NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
  channel TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('one', 'split')),
  speaker_id TEXT NOT NULL DEFAULT '',
  heard INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (meeting_id, channel)
) WITHOUT ROWID;

CREATE TABLE meeting_lines (
  id TEXT PRIMARY KEY,
  meeting_id TEXT NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
  channel TEXT NOT NULL,
  speaker_id TEXT NOT NULL DEFAULT '',
  start_ms INTEGER NOT NULL,
  end_ms INTEGER NOT NULL,
  text TEXT NOT NULL,
  edited INTEGER NOT NULL DEFAULT 0,
  gone INTEGER NOT NULL DEFAULT 0,
  rev INTEGER NOT NULL
);
CREATE INDEX meeting_lines_of ON meeting_lines (meeting_id, start_ms);

CREATE TABLE meeting_access (
  id TEXT PRIMARY KEY,
  meeting_id TEXT NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
  at INTEGER NOT NULL,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  what TEXT NOT NULL,
  place TEXT NOT NULL DEFAULT '',
  amount INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX meeting_access_of ON meeting_access (meeting_id, at);
