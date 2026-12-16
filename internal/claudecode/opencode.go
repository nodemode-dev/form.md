package claudecode

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func opencodeFile(folder string) string { return filepath.Join(folder, "opencode.json") }

func OpencodeFolder(dataDir, tab string) (string, error) {
	folder := filepath.Join(dataDir, "agent-tabs", "opencode", tab)
	return folder, os.MkdirAll(folder, 0o700)
}

func OpencodeConfig(folder, engineURL, token string) (string, error) {
	path := opencodeFile(folder)
	entry := map[string]any{"type": "remote", "url": engineURL + "/mcp", "enabled": true, "headers": map[string]any{"Authorization": "Bearer " + token}}
	raw, err := json.MarshalIndent(map[string]any{"$schema": "https://opencode.ai/config.json", "mcp": map[string]any{TabServer: entry}}, "", "  ")
	if err != nil {
		return "", err
	}
	return path, writePrivate(folder, path, raw)
}

func OpencodeForget(folder string) {
	_ = os.Remove(opencodeFile(folder))
	_ = os.Remove(folder)
}

const OllamaAddr = "http://127.0.0.1:11434"

func ollamaModel() string {
	addr := os.Getenv("OLLAMA_HOST")
	if addr == "" {
		addr = OllamaAddr
	} else if !hasScheme(addr) {
		addr = "http://" + addr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr+"/api/tags", nil)
	if err != nil {
		return ""
	}
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&tags) != nil || len(tags.Models) == 0 {
		return ""
	}
	return tags.Models[0].Name
}

func hasScheme(addr string) bool {
	return strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://")
}
