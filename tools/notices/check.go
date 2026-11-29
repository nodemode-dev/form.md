package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// checkAll is `go run ./tools/notices --check`: it fails when NOTICES.md or
// src-tauri/NOTICES.md does not list, with a licence text, every component
// that ships, or lists one that no longer does. It reads go list, the npm
// lock file and cargo metadata, so it needs no node_modules. --server checks
// NOTICES.md only.
func checkAll(root string, args []string) int {
	serverOnly := len(args) > 0 && args[0] == "--server"
	var problems []string
	problems = append(problems, checkServer(root)...)
	if !serverOnly {
		problems = append(problems, checkDesktop(root)...)
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p)
		}
		fmt.Println("regenerate with `go run ./tools/notices` and `go run ./tools/notices desktop`")
		return 1
	}
	fmt.Println("the third-party notices cover everything that ships")
	return 0
}

func checkServer(root string) []string {
	text, err := os.ReadFile(filepath.Join(root, "NOTICES.md"))
	if err != nil {
		return []string{"NOTICES.md is missing"}
	}
	want := map[string]bool{}
	want[row("Go standard library", goVersion(root))] = true
	for _, m := range goModuleList(root) {
		want[row(m.path, m.version)] = true
	}
	for _, e := range webLock(root) {
		name := e.name
		if name == "vite" {
			name = viteLabel
		}
		want[row(name, e.version)] = true
	}
	for _, f := range fontFiles {
		want[row(f.name, f.version)] = true
	}
	want[row(basemapName, "4.1.0 / 2.0.2")] = true
	fixed := map[string]bool{}
	for _, l := range listed {
		fixed[row(l.name, l.version)] = true
	}
	return compare("NOTICES.md", string(text), want, fixed)
}

func checkDesktop(root string) []string {
	text, err := os.ReadFile(filepath.Join(root, "src-tauri", "NOTICES.md"))
	if err != nil {
		return []string{"src-tauri/NOTICES.md is missing"}
	}
	want := map[string]bool{}
	for _, c := range shippedCrates(root) {
		want[row(c.name, c.version)] = true
	}
	return compare("src-tauri/NOTICES.md", string(text), want, nil)
}

// goVersion is the Go release the binary is built with: the toolchain line of
// go.mod when there is one, else its go line.
func goVersion(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	check(err)
	version := ""
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "go" && version == "" {
			version = "go" + f[1]
		}
		if len(f) == 2 && f[0] == "toolchain" {
			return f[1]
		}
	}
	return version
}

func row(name, version string) string { return name + " " + version }

var tableRow = regexp.MustCompile(`^\| (.+?) \| (.+?) \| .+ \|$`)

// listedRows is the component and version of each row of the table at the
// top of the file, before the first licence text.
func listedRows(text string) []string {
	if i := strings.Index(text, "\n## "); i >= 0 {
		text = text[:i]
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		m := tableRow.FindStringSubmatch(line)
		if m == nil || m[1] == "Component" || m[1] == "Crate" || strings.HasPrefix(m[1], "---") {
			continue
		}
		out = append(out, row(m[1], m[2]))
	}
	return out
}

// sectionText is the licence text under the heading for key, or false.
func sectionText(text, key string) (string, bool) {
	head := "\n## " + key + "\n\n```text\n"
	i := strings.Index(text, head)
	if i < 0 {
		return "", false
	}
	body := text[i+len(head):]
	if j := strings.Index(body, "\n```\n"); j >= 0 {
		body = body[:j]
	}
	return body, true
}

// compare lists what is wrong with one notices file: a shipped component it
// does not list, a listed one that no longer ships, one without its licence
// text, and Windows line ends.
func compare(file, text string, want, fixed map[string]bool) []string {
	var problems []string
	if strings.Contains(text, "\r") {
		problems = append(problems, file+" has Windows line ends")
	}
	have := map[string]bool{}
	for _, key := range listedRows(text) {
		have[key] = true
		if fixed[key] {
			continue
		}
		if !want[key] {
			problems = append(problems, file+": "+key+" is listed but no longer ships")
			continue
		}
		body, ok := sectionText(text, key)
		if !ok || !hasBody(body) {
			problems = append(problems, file+": "+key+" has no licence text")
		}
	}
	var missing []string
	for key := range want {
		if !have[key] {
			missing = append(missing, file+": "+key+" ships but is not listed")
		}
	}
	sort.Strings(missing)
	return append(problems, missing...)
}
