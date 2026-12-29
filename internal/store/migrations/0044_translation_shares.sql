CREATE TABLE translation_shares (
	id TEXT PRIMARY KEY,
	job_id TEXT NOT NULL,
	lang TEXT NOT NULL,
	pos INTEGER NOT NULL,
	user_id TEXT NOT NULL,
	due_at INTEGER NOT NULL DEFAULT 0,
	state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'done')),
	reminded_at INTEGER NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL,
	FOREIGN KEY (job_id, lang) REFERENCES translation_targets (job_id, lang) ON DELETE CASCADE
) STRICT;

CREATE INDEX translation_shares_target ON translation_shares (job_id, lang, pos);
CREATE INDEX translation_shares_user ON translation_shares (user_id, state);

ALTER TABLE translation_segments ADD COLUMN share TEXT NOT NULL DEFAULT '';
ALTER TABLE translation_segments ADD COLUMN words INTEGER NOT NULL DEFAULT -1;
