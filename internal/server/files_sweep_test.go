package server_test

import (
	"context"
	"testing"
)

func TestSweepKeepsWorkspaceFonts(t *testing.T) {
	e := newEnv(t, "")
	ctx := context.Background()
	db := e.srv.Deps.Store.W
	kept := "aaaaaaaaaaaaaaaaaaaaaaaaaa"
	orphan := "bbbbbbbbbbbbbbbbbbbbbbbbbb"
	stmts := []string{
		`INSERT INTO workspaces (id, name, created_at, updated_at, fonts) VALUES ('wsweep', 'Fonts', 1, 1, '[{"file":"f:` + kept + `","family":"House"}]')`,
		`INSERT INTO files (id, workspace_id, purpose, name, ext, mime, size, sha256, created_at) VALUES ('` + kept + `', 'wsweep', 'workspace', 'house.woff2', '.woff2', 'font/woff2', 1, 'x', 1)`,
		`INSERT INTO files (id, workspace_id, purpose, name, ext, mime, size, sha256, created_at) VALUES ('` + orphan + `', 'wsweep', 'workspace', 'old.woff2', '.woff2', 'font/woff2', 1, 'x', 1)`,
	}
	for _, q := range stmts {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	e.srv.Files.Sweep(ctx)
	count := func(id string) int {
		var n int
		if err := e.srv.Deps.Store.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM files WHERE id = ?", id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count(kept) != 1 {
		t.Fatal("a font listed in the workspace fonts was removed")
	}
	if count(orphan) != 0 {
		t.Fatal("an unused workspace file was kept")
	}
}
