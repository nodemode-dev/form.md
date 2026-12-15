package formportal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	PrefsFile = "preferences.json"
	StateFile = "installed.json"
)

func home() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return "."
}

func isDir(path string) bool {
	st, err := os.Lstat(path)
	return err == nil && st.IsDir()
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func PortalRoot() string {
	if env := os.Getenv("FORMPORTAL_ROOT"); env != "" {
		return env
	}
	switch runtime.GOOS {
	case "darwin":
		support := filepath.Join(home(), "Library", "Application Support")
		next, old := filepath.Join(support, "studio.formai.portal"), filepath.Join(support, "dev.formai.portal")
		if isDir(old) && !exists(next) {
			return old
		}
		return next
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home(), "AppData", "Local")
		}
		return filepath.Join(base, "FormPortal")
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(home(), ".local", "share")
	}
	return filepath.Join(base, "formportal")
}

type preferences struct {
	AppsFolder *string           `json:"apps_folder"`
	AppFolders map[string]string `json:"app_folders"`
}

func readPrefs(root string) preferences {
	var p preferences
	if raw, err := os.ReadFile(filepath.Join(root, PrefsFile)); err == nil {
		_ = json.Unmarshal(raw, &p)
	}
	return p
}

func chosen(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return text
}

func DefaultAppsFolderIn(root string) string {
	p := readPrefs(root)
	if p.AppsFolder != nil {
		if dir := chosen(*p.AppsFolder); dir != "" {
			return dir
		}
	}
	return filepath.Join(root, "apps")
}

func AppsFolderIn(root, product string) string {
	if dir := chosen(readPrefs(root).AppFolders[product]); dir != "" {
		return dir
	}
	return DefaultAppsFolderIn(root)
}

func AppsFolder(product string) string { return AppsFolderIn(PortalRoot(), product) }

type state struct {
	Installs []struct {
		Product string `json:"product"`
		Channel string `json:"channel"`
		Current struct {
			Path string `json:"path"`
		} `json:"current"`
	} `json:"installs"`
}

func InstallPathIn(root, product, channel string) string {
	raw, err := os.ReadFile(filepath.Join(root, StateFile))
	if err != nil {
		return ""
	}
	var s state
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	for _, in := range s.Installs {
		if in.Product == product && in.Channel == channel {
			return in.Current.Path
		}
	}
	return ""
}

func InstallPath(product, channel string) string {
	return InstallPathIn(PortalRoot(), product, channel)
}

func IsPortalInstallIn(root, product, path string) bool {
	folder := filepath.Join(AppsFolderIn(root, product), product)
	found, err1 := filepath.EvalSymlinks(path)
	owned, err2 := filepath.EvalSymlinks(folder)
	if err1 != nil || err2 != nil {
		found, owned = filepath.Clean(path), filepath.Clean(folder)
	}
	return found == owned || strings.HasPrefix(found, owned+string(filepath.Separator))
}
