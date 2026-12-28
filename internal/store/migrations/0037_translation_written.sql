CREATE TABLE translation_written (
	doc_id TEXT NOT NULL REFERENCES translation_docs (id) ON DELETE CASCADE,
	key TEXT NOT NULL,
	page TEXT NOT NULL,
	said TEXT NOT NULL,
	PRIMARY KEY (doc_id, key)
) STRICT, WITHOUT ROWID;
