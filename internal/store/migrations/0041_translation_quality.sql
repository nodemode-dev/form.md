ALTER TABLE translation_jobs ADD COLUMN strict INTEGER NOT NULL DEFAULT 0;

CREATE TABLE translation_accepted (
  segment_id TEXT NOT NULL REFERENCES translation_segments(id) ON DELETE CASCADE,
  rule TEXT NOT NULL,
  source TEXT NOT NULL,
  target TEXT NOT NULL,
  reason TEXT NOT NULL,
  user_id TEXT NOT NULL,
  at INTEGER NOT NULL,
  PRIMARY KEY (segment_id, rule)
) WITHOUT ROWID;

CREATE TABLE translation_history (
  id INTEGER PRIMARY KEY,
  segment_id TEXT NOT NULL REFERENCES translation_segments(id) ON DELETE CASCADE,
  target TEXT NOT NULL,
  state TEXT NOT NULL,
  origin TEXT NOT NULL,
  user_id TEXT NOT NULL,
  at INTEGER NOT NULL
);
CREATE INDEX translation_history_of ON translation_history (segment_id, id);

CREATE TRIGGER translation_history_keep AFTER UPDATE OF target ON translation_segments
WHEN old.target != '' AND old.target != new.target AND (old.state NOT IN ('new', 'draft') OR old.updated_by != new.updated_by OR old.origin != new.origin)
BEGIN
  INSERT INTO translation_history (segment_id, target, state, origin, user_id, at) VALUES (old.id, old.target, old.state, old.origin, old.updated_by, old.updated_at);
  DELETE FROM translation_history WHERE segment_id = old.id AND id <= (SELECT id FROM translation_history WHERE segment_id = old.id ORDER BY id DESC LIMIT 1 OFFSET 30);
END;
