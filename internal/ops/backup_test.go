package ops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nodemode-ai/form.md/internal/store"
)

func TestRestoreKeepsTheFolderWhenTheLockPinsIt(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	st, err := store.Open(ctx, dataDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Bootstrap(ctx, "v0.0.0-test"); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "backup.tgz")
	if _, err := Backup(ctx, dataDir, "", archive, func() bool { return false }); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dataDir, "marker.txt")
	if err := os.WriteFile(marker, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	prev := lockPinsDir
	lockPinsDir = true
	t.Cleanup(func() { lockPinsDir = prev })
	old, _, err := Restore(ctx, dataDir, "", archive)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("the data folder was replaced instead of restored in place")
	}
	if !strings.HasPrefix(old, dataDir+string(filepath.Separator)) {
		t.Fatalf("previous data kept at %q, want inside the data folder", old)
	}
	if _, err := os.Stat(filepath.Join(old, "marker.txt")); err != nil {
		t.Fatalf("previous data not kept: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("previous data left in the restored folder")
	}
	if !store.HasData(dataDir) {
		t.Fatal("no restored database")
	}
}
