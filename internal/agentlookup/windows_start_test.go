package agentlookup_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nodemode-ai/form.md/internal/agentlookup"
)

const npmShim = "@ECHO off\r\nGOTO start\r\n:find_dp0\r\nSET dp0=%~dp0\r\nEXIT /b\r\n:start\r\nSETLOCAL\r\nCALL :find_dp0\r\n" +
	"IF EXIST \"%dp0%\\node.exe\" (\r\n  SET \"_prog=%dp0%\\node.exe\"\r\n) ELSE (\r\n  SET \"_prog=node\"\r\n)\r\n" +
	"endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  \"%dp0%\\node_modules\\tool\\cli.js\" %*\r\n"

const exeShim = "@ECHO off\r\n\"%~dp0\\node_modules\\tool\\bin\\tool.exe\"   %*\r\n"

func TestAWindowsScriptShimRunsItsTargetWithoutCmd(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "claude.cmd"), npmShim)
	cli := put(t, filepath.Join(dir, "node_modules", "tool", "cli.js"), "")
	node := put(t, filepath.Join(dir, "node.exe"), "")
	args := []string{shim, "-p", "line one\nline two & 100% \"done\""}
	got, err := agentlookup.StartArgv(args, []string{"COMSPEC=cmd.exe"}, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{node, cli, "-p", args[2]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	pathNode := put(t, filepath.Join(t.TempDir(), "node.exe"), "")
	other := t.TempDir()
	shim2 := put(t, filepath.Join(other, "claude.cmd"), npmShim)
	cli2 := put(t, filepath.Join(other, "node_modules", "tool", "cli.js"), "")
	got, err = agentlookup.StartArgv([]string{shim2}, []string{"PATH=" + filepath.Dir(pathNode)}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{pathNode, cli2}) {
		t.Fatalf("argv with node on the path = %q, %v", got, err)
	}
}

func TestAWindowsShimToAProgramRunsTheProgram(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "codex.cmd"), exeShim)
	exe := put(t, filepath.Join(dir, "node_modules", "tool", "bin", "tool.exe"), "")
	got, err := agentlookup.StartArgv([]string{shim, "a&b"}, []string{}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{exe, "a&b"}) {
		t.Fatalf("argv = %q, %v", got, err)
	}
}

func TestTheCmdFallbackRefusesTextCmdWouldReadAsCommands(t *testing.T) {
	shim := put(t, filepath.Join(t.TempDir(), "tool.bat"), "@echo off\r\n")
	env := []string{"COMSPEC=cmd.exe"}
	words := []string{"a\nb", "tab\there", "del\x7f", "\x00", "\x1f",
		"100%", "say \"hi\"", "a&b", "a|b", "x>y", "x<y", "a^b", "(a)", "a!b",
		"a & b", "two words (quoted)", "spaced | pipe", "\"a b\"", "50 %", "hi there!"}
	for _, word := range words {
		if _, err := agentlookup.StartArgv([]string{shim, word}, env, "windows"); !errors.Is(err, agentlookup.ErrUnsafeArg) {
			t.Fatalf("%q: err = %v", word, err)
		}
	}
	got, err := agentlookup.StartArgv([]string{shim, "--flag", "plain words, with: punctuation.", "C:\\data\\file.md", ""}, env, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"cmd.exe", "/c", shim, "--flag", "plain words, with: punctuation.", "C:\\data\\file.md", ""}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

func TestTheCmdFallbackChecksTheProgramPathToo(t *testing.T) {
	shim := put(t, filepath.Join(t.TempDir(), "tool(1).cmd"), "@echo off\r\n")
	if _, err := agentlookup.StartArgv([]string{shim}, []string{}, "windows"); !errors.Is(err, agentlookup.ErrUnsafeArg) {
		t.Fatalf("err = %v", err)
	}
}

func TestTheRefusalPointsAtStandardInputOrAFile(t *testing.T) {
	_, err := agentlookup.StartArgv([]string{`C:\npm\tool.cmd`, "a&b"}, []string{}, "windows")
	var refused *agentlookup.CommandLineRefused
	if !errors.As(err, &refused) || !strings.Contains(err.Error(), "standard input or a file") {
		t.Fatalf("err = %v", err)
	}
}

func TestAResolvedShimNeedsNoCharacterCheck(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "codex.cmd"), exeShim)
	exe := put(t, filepath.Join(dir, "node_modules", "tool", "bin", "tool.exe"), "")
	text := "a & b (c) | d ^ e ! 100% \"f\"\n"
	got, err := agentlookup.StartArgv([]string{shim, text}, []string{"COMSPEC=cmd.exe"}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{exe, text}) {
		t.Fatalf("argv = %q, %v", got, err)
	}
}
