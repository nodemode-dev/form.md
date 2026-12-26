CREATE TABLE tm_pairs (
	id INTEGER PRIMARY KEY,
	workspace_id TEXT NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
	src TEXT NOT NULL,
	tgt TEXT NOT NULL,
	UNIQUE (workspace_id, src, tgt)
) STRICT;

CREATE TABLE tm_units (
	id INTEGER PRIMARY KEY,
	pair INTEGER NOT NULL REFERENCES tm_pairs (id) ON DELETE CASCADE,
	same INTEGER NOT NULL,
	fold INTEGER NOT NULL,
	source TEXT NOT NULL,
	target TEXT NOT NULL,
	who TEXT NOT NULL DEFAULT '',
	stamp TEXT NOT NULL,
	document TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	creator TEXT NOT NULL DEFAULT '',
	created TEXT NOT NULL,
	uses INTEGER NOT NULL DEFAULT 1
) STRICT;

CREATE INDEX tm_units_same ON tm_units (pair, same);
CREATE INDEX tm_units_fold ON tm_units (pair, fold, stamp);

CREATE TABLE tm_contexts (
	unit INTEGER NOT NULL REFERENCES tm_units (id) ON DELETE CASCADE,
	key TEXT NOT NULL,
	PRIMARY KEY (unit, key)
) STRICT, WITHOUT ROWID;

CREATE TABLE tm_counts (
	pair INTEGER NOT NULL REFERENCES tm_pairs (id) ON DELETE CASCADE,
	token TEXT NOT NULL,
	n INTEGER NOT NULL,
	PRIMARY KEY (pair, token)
) STRICT, WITHOUT ROWID;

CREATE VIRTUAL TABLE tm_words USING fts5(
	body,
	content = '',
	contentless_delete = 1,
	detail = 'none',
	tokenize = 'ascii'
);

CREATE TRIGGER tm_units_gone AFTER DELETE ON tm_units BEGIN
	DELETE FROM tm_words WHERE rowid = old.id;
END;

CREATE TABLE tm_concepts (
	id INTEGER PRIMARY KEY,
	workspace_id TEXT NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
	definition TEXT NOT NULL DEFAULT '',
	subject TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX tm_concepts_workspace ON tm_concepts (workspace_id, id);

CREATE TABLE tm_names (
	id INTEGER PRIMARY KEY,
	workspace_id TEXT NOT NULL,
	concept INTEGER NOT NULL REFERENCES tm_concepts (id) ON DELETE CASCADE,
	lang TEXT NOT NULL,
	term TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('preferred', 'allowed', 'forbidden')),
	exact INTEGER NOT NULL DEFAULT 0,
	forms TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	gender TEXT NOT NULL DEFAULT '',
	pos TEXT NOT NULL DEFAULT '',
	UNIQUE (concept, lang, term)
) STRICT;

CREATE INDEX tm_names_term ON tm_names (workspace_id, lang, term);

CREATE TABLE tm_starts (
	workspace_id TEXT NOT NULL,
	lang TEXT NOT NULL,
	token TEXT NOT NULL,
	name INTEGER NOT NULL REFERENCES tm_names (id) ON DELETE CASCADE,
	PRIMARY KEY (workspace_id, lang, token, name)
) STRICT, WITHOUT ROWID;

CREATE INDEX tm_starts_name ON tm_starts (name);
