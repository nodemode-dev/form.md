CREATE TABLE meeting_links (
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  service TEXT NOT NULL,
  refresh TEXT NOT NULL,
  account TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  PRIMARY KEY (user_id, service)
) WITHOUT ROWID;
