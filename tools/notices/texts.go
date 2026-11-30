package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// noticeName matches the files a package keeps its licence terms in: the
// licence itself, a NOTICE or PATENTS file, the copyright or authors list,
// and the licences of code it carries from others.
var noticeName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|copyright|notice|patents|authors|unlicense)|third.?party`)

var codeExt = map[string]bool{".js": true, ".mjs": true, ".cjs": true, ".ts": true, ".go": true, ".rs": true, ".py": true, ".sh": true, ".json": true}

// extraName is a file kept beside whichever licence is chosen from an OR
// choice: copyright and authors lists, NOTICE and PATENTS files, and the
// licences of third-party code inside the package.
var extraName = regexp.MustCompile(`(?i)^(copyright|notice|patents|authors)|third.?party`)

// bodies are phrases from the terms of each licence the components use, so a
// text that only names a licence is not taken for the licence itself.
var bodies = []string{
	"Permission is hereby granted",
	"TERMS AND CONDITIONS FOR USE, REPRODUCTION",
	"Redistribution and use in source and binary forms",
	"Permission to use, copy, modify",
	"Mozilla Public License Version 2.0",
	"This is free and unencumbered software",
	"This software is provided 'as-is'",
	"UNICODE LICENSE",
	"SIL OPEN FONT LICENSE",
	"Natural Earth",
	"Do What The Fuck You Want",
	"public domain",
	"PYTHON SOFTWARE FOUNDATION LICENSE",
	"CC0 1.0 Universal",
}

func hasBody(text string) bool {
	low := strings.ToLower(text)
	for _, b := range bodies {
		if strings.Contains(low, strings.ToLower(b)) {
			return true
		}
	}
	return false
}

// unix gives every text Unix line ends, as the repository stores them.
func unix(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }

// noticeFiles lists, sorted, the non-empty licence-like files at the top of dir.
func noticeFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !noticeName.MatchString(name) || codeExt[strings.ToLower(filepath.Ext(name))] {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil && len(bytes.TrimSpace(b)) > 0 {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func extras(names []string, chosen string) []string {
	var out []string
	for _, n := range names {
		if n != chosen && extraName.MatchString(n) {
			out = append(out, n)
		}
	}
	return out
}

// joinFiles is the text of the named files in dir, each under its own name
// when there is more than one.
func joinFiles(dir string, names []string) string {
	if len(names) == 1 {
		b, _ := os.ReadFile(filepath.Join(dir, names[0]))
		return unix(string(b))
	}
	parts := make([]string, 0, len(names))
	for _, n := range names {
		b, _ := os.ReadFile(filepath.Join(dir, n))
		parts = append(parts, "--- "+n+" ---\n\n"+strings.TrimSpace(unix(string(b))))
	}
	return strings.Join(parts, "\n\n")
}

// licenceTexts holds the licence files of packages that publish none, one
// folder per <ecosystem>/<name>-<version>, each with a SOURCE.txt naming the
// upstream file and ref it was taken from, or the standard text it was
// reconstructed from.
const licenceTexts = "tools/notices/licence_texts"

func textsDir(root, ecosystem, name, version string) string {
	return filepath.Join(root, filepath.FromSlash(licenceTexts), ecosystem, name+"-"+version)
}

// vendoredText is the kept licence text of a package that ships none, headed
// by its source, or false when none is kept. A folder without SOURCE.txt or
// without a licence text stops the generator.
func vendoredText(dir, kind, manifest, declared string) (string, bool) {
	if _, err := os.Stat(dir); err != nil {
		return "", false
	}
	rel := licenceTexts + "/" + filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir)
	source, err := os.ReadFile(filepath.Join(dir, "SOURCE.txt"))
	names := noticeFiles(dir)
	text := joinFiles(dir, names)
	if err != nil || len(names) == 0 || !hasBody(text) {
		fmt.Fprintf(os.Stderr, "notices: %s needs SOURCE.txt and a licence text\n", rel)
		os.Exit(1)
	}
	if len(names) == 1 {
		text = "--- " + names[0] + " ---\n\n" + strings.TrimSpace(text)
	}
	head := "The published " + kind + " ships no licence text; its " + manifest + " declares " + declared + ". The text below is kept in " + rel + "; its SOURCE.txt names where it came from:\n\n" + strings.TrimSpace(unix(string(source)))
	return head + "\n\n" + text, true
}
