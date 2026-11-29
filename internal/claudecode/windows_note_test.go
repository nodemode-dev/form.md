package claudecode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nodemode-ai/form.md/internal/agentlookup"
)

func TestTheFixedLaunchWordsPassTheWindowsCmdCheck(t *testing.T) {
	shim := filepath.Join(t.TempDir(), "claude.bat")
	if err := os.WriteFile(shim, []byte("@echo off\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	argv := []string{shim, "--mcp-config", `C:\data\tab.json`, "--allowedTools", ToolPrefix, "--append-system-prompt", Note,
		"--output-format", "stream-json", "--append-system-prompt", chatNote}
	if _, err := agentlookup.StartArgv(argv, []string{"COMSPEC=cmd.exe"}, "windows"); err != nil {
		t.Fatalf("fixed launch words refused: %v", err)
	}
}
