package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func grokFile(folder string) string { return filepath.Join(folder, ".mcp.json") }

func GrokFolder(dataDir, tab string) (string, error) {
	folder := filepath.Join(dataDir, "agent-tabs", "grok", tab)
	return folder, os.MkdirAll(folder, 0o700)
}

func grokEntry(engineURL, token string) map[string]any {
	return map[string]any{"type": "http", "url": engineURL + "/mcp", "headers": map[string]any{"Authorization": "Bearer " + token}}
}

func GrokConfig(folder, engineURL, token string) (string, error) {
	path := grokFile(folder)
	current, servers, err := serversIn(path, "Grok")
	if err != nil {
		return "", err
	}
	servers[TabServer] = grokEntry(engineURL, token)
	current["mcpServers"] = servers
	raw, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return "", err
	}
	return path, writePrivate(folder, path, raw)
}

func GrokForget(folder, token string) {
	path := grokFile(folder)
	current, servers, err := serversIn(path, "Grok")
	if err != nil {
		return
	}
	entry, _ := servers[TabServer].(map[string]any)
	headers, _ := entry["headers"].(map[string]any)
	if headers["Authorization"] != "Bearer "+token {
		return
	}
	delete(servers, TabServer)
	if len(servers) == 0 && len(current) == 1 {
		_ = os.Remove(path)
		_ = os.Remove(folder)
		return
	}
	current["mcpServers"] = servers
	raw, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return
	}
	_ = writePrivate(folder, path, raw)
}
