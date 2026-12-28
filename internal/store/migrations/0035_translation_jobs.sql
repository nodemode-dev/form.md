CREATE TABLE translation_jobs (
	id TEXT PRIMARY KEY,
	workspace_id TEXT NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
	title TEXT NOT NULL DEFAULT '',
	source_kind TEXT NOT NULL CHECK (source_kind IN ('page', 'import')),
	format TEXT NOT NULL DEFAULT '',
	src TEXT NOT NULL,
	note TEXT NOT NULL DEFAULT '',
	share_memory INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	created_by TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX translation_jobs_workspace ON translation_jobs (workspace_id, created_at);

CREATE TABLE translation_targets (
	job_id TEXT NOT NULL REFERENCES translation_jobs (id) ON DELETE CASCADE,
	lang TEXT NOT NULL,
	state TEXT NOT NULL DEFAULT 'new' CHECK (state IN ('new', 'translating', 'review', 'approved')),
	assignee TEXT NOT NULL DEFAULT '',
	reviewer TEXT NOT NULL DEFAULT '',
	due_at INTEGER NOT NULL DEFAULT 0,
	reminded_at INTEGER NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (job_id, lang)
) STRICT;

CREATE INDEX translation_targets_due ON translation_targets (reminded_at, due_at);

CREATE TABLE translation_docs (
	id TEXT PRIMARY KEY,
	job_id TEXT NOT NULL,
	lang TEXT NOT NULL,
	pos INTEGER NOT NULL,
	source_page TEXT NOT NULL REFERENCES pages (id) ON DELETE CASCADE,
	target_page TEXT NOT NULL REFERENCES pages (id) ON DELETE CASCADE,
	whole INTEGER NOT NULL DEFAULT 0,
	outline TEXT NOT NULL DEFAULT '[]',
	FOREIGN KEY (job_id, lang) REFERENCES translation_targets (job_id, lang) ON DELETE CASCADE
) STRICT;

CREATE INDEX translation_docs_target ON translation_docs (job_id, lang, pos);
CREATE INDEX translation_docs_source ON translation_docs (source_page);
CREATE INDEX translation_docs_page ON translation_docs (target_page);

CREATE TABLE translation_segments (
	id TEXT PRIMARY KEY,
	doc_id TEXT NOT NULL REFERENCES translation_docs (id) ON DELETE CASCADE,
	pos INTEGER NOT NULL,
	block TEXT NOT NULL,
	part TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL,
	after TEXT NOT NULL DEFAULT '',
	tags TEXT NOT NULL DEFAULT '[]',
	target TEXT NOT NULL DEFAULT '',
	state TEXT NOT NULL DEFAULT 'new' CHECK (state IN ('new', 'draft', 'translated', 'reviewed', 'approved')),
	origin TEXT NOT NULL DEFAULT '',
	score REAL NOT NULL DEFAULT 0,
	note TEXT NOT NULL DEFAULT '',
	locked INTEGER NOT NULL DEFAULT 0,
	fixed INTEGER NOT NULL DEFAULT 0,
	before TEXT NOT NULL DEFAULT '',
	ref TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL,
	updated_by TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX translation_segments_doc ON translation_segments (doc_id, pos);
