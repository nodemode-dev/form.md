CREATE TABLE translation_files (
  job_id TEXT PRIMARY KEY REFERENCES translation_jobs(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  format TEXT NOT NULL,
  blocks TEXT NOT NULL,
  data BLOB NOT NULL
);
