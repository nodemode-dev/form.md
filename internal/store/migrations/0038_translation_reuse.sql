ALTER TABLE translation_jobs ADD COLUMN repeats TEXT NOT NULL DEFAULT 'off' CHECK (repeats IN ('off', 'forward', 'all'));

ALTER TABLE translation_segments ADD COLUMN solo INTEGER NOT NULL DEFAULT 0;
