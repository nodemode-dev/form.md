CREATE TABLE translation_projects (
	id TEXT PRIMARY KEY,
	workspace_id TEXT NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	note TEXT NOT NULL DEFAULT '',
	src TEXT NOT NULL DEFAULT '',
	langs TEXT NOT NULL DEFAULT '[]',
	due_at INTEGER NOT NULL DEFAULT 0,
	closed_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	created_by TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX translation_projects_workspace ON translation_projects (workspace_id, created_at);

ALTER TABLE translation_jobs ADD COLUMN project_id TEXT REFERENCES translation_projects (id) ON DELETE SET NULL;

CREATE INDEX translation_jobs_project ON translation_jobs (project_id);
