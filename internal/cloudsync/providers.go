package cloudsync

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/nowindow"
)

type Provider struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Root   string `json:"root"`
	Folder string `json:"folder"`
}

const FolderName = "form.md sync"

var driveSkip = map[string]bool{
	"shared drives": true, "other computers": true, "unidades compartidas": true, "otros ordenadores": true, "otras computadoras": true,
	"geteilte ablagen": true, "andere computer": true, "drives partagés": true, "autres ordinateurs": true, "drive condivisi": true, "altri computer": true,
}

func myDrive(root string) string {
	if st, err := os.Stat(filepath.Join(root, "My Drive")); err == nil && st.IsDir() {
		return filepath.Join(root, "My Drive")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") || driveSkip[strings.ToLower(n)] || strings.EqualFold(n, "System Volume Information") {
			continue
		}
		return filepath.Join(root, n)
	}
	return ""
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func Providers() []Provider {
	home, _ := os.UserHomeDir()
	out := []Provider{}
	add := func(id, name, root string) {
		if root == "" || !isDir(root) {
			return
		}
		for _, p := range out {
			if p.Root == root {
				return
			}
		}
		out = append(out, Provider{ID: id, Name: name, Root: root, Folder: filepath.Join(root, FolderName)})
	}
	switch runtime.GOOS {
	case "darwin":
		add("icloud", "iCloud Drive", filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs"))
		accounts, _ := filepath.Glob(filepath.Join(home, "Library", "CloudStorage", "GoogleDrive-*"))
		sort.Strings(accounts)
		for _, a := range accounts {
			name := "Google Drive"
			if len(accounts) > 1 {
				name += " (" + strings.TrimPrefix(filepath.Base(a), "GoogleDrive-") + ")"
			}
			add("google-drive", name, myDrive(a))
		}
		add("google-drive", "Google Drive", myDrive(filepath.Join(home, "Google Drive")))
	case "windows":
		add("icloud", "iCloud Drive", filepath.Join(home, "iCloudDrive"))
		for c := 'D'; c <= 'Z'; c++ {
			root := string(c) + `:\`
			if isDir(filepath.Join(root, ".shortcut-targets-by-id")) {
				add("google-drive", "Google Drive", myDrive(root))
			}
		}
		add("google-drive", "Google Drive", myDrive(filepath.Join(home, "Google Drive")))
	default:
		for _, d := range []string{"Google Drive", "GoogleDrive", "google-drive", "gdrive"} {
			p := filepath.Join(home, d)
			if inner := myDrive(p); inner != "" && strings.EqualFold(filepath.Base(inner), "My Drive") {
				p = inner
			}
			add("google-drive", "Google Drive", p)
		}
		insync, _ := filepath.Glob(filepath.Join(home, "Insync", "*", "My Drive"))
		for _, p := range insync {
			add("google-drive", "Google Drive (Insync)", p)
		}
	}
	return out
}

var watched = []string{
	filepath.Join("Library", "Mobile Documents"), filepath.Join("Library", "CloudStorage"), "iCloudDrive", "Google Drive", "GoogleDrive",
	"Dropbox", "OneDrive", "Insync", "pCloudDrive", "Box", "MEGA",
}

func InCloudFolder(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	home, _ := os.UserHomeDir()
	for _, w := range watched {
		root := filepath.Join(home, w)
		if within(abs, root) {
			return root
		}
	}
	if runtime.GOOS == "windows" && len(abs) > 3 && isDir(filepath.Join(abs[:3], ".shortcut-targets-by-id")) {
		return abs[:3]
	}
	return ""
}

func within(p, root string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func ready(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	}
	if runtime.GOOS == "darwin" {
		stub := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".icloud")
		if _, err := os.Stat(stub); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = nowindow.CommandContext(ctx, "brctl", "download", path).Run()
		}
	}
	return false
}
