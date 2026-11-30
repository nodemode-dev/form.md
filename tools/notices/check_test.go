package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mitText = "MIT License\n\nCopyright (c) A\n\n" + mitBody

func notices(rows ...string) string {
	var b strings.Builder
	b.WriteString("# Third-party notices\n\n| Component | Version | License |\n| --- | --- | --- |\n")
	for _, r := range rows {
		f := strings.SplitN(r, " ", 2)
		b.WriteString("| " + f[0] + " | " + f[1] + " | MIT |\n")
	}
	for _, r := range rows {
		b.WriteString("\n## " + r + "\n\n```text\n" + mitText + "\n```\n")
	}
	return b.String()
}

func TestTheCheckPassesAFileThatListsWhatShips(t *testing.T) {
	text := notices("a 1.0.0", "b 2.0.0")
	if got := compare("N", text, map[string]bool{"a 1.0.0": true, "b 2.0.0": true}, nil); len(got) != 0 {
		t.Fatalf("problems: %q", got)
	}
}

func TestTheCheckNamesMissingStaleAndTextlessComponents(t *testing.T) {
	text := notices("a 1.0.0", "old 0.1.0") + "\n## c 3.0.0\n"
	text = strings.Replace(text, "| old | 0.1.0 | MIT |\n", "| old | 0.1.0 | MIT |\n| c | 3.0.0 | MIT |\n", 1)
	got := strings.Join(compare("N", text, map[string]bool{"a 1.0.0": true, "c 3.0.0": true, "new 1.0.0": true}, nil), "\n")
	for _, want := range []string{"old 0.1.0 is listed but no longer ships", "new 1.0.0 ships but is not listed", "c 3.0.0 has no licence text"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q not in %q", want, got)
		}
	}
}

func TestTheCheckIgnoresTablesInsideLicenceTextsAndRefusesWindowsLineEnds(t *testing.T) {
	text := notices("a 1.0.0") + "\n| inner | 9 | x |\n"
	if got := compare("N", text, map[string]bool{"a 1.0.0": true}, nil); len(got) != 0 {
		t.Fatalf("problems: %q", got)
	}
	if got := compare("N", strings.ReplaceAll(text, "\n", "\r\n"), map[string]bool{"a 1.0.0": true}, nil); len(got) == 0 || !strings.Contains(got[0], "line ends") {
		t.Fatalf("problems: %q", got)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestACrateUnderAndKeepsEveryLicenceFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "LICENSE.MIT", mitText)
	write(t, dir, "LICENSE.BSD-3-Clause", "Copyright (c) B\n\n"+bsd3Body)
	got := crateLicense(crate{name: "x", license: "BSD-3-Clause AND MIT", dir: dir}, "")
	if !strings.Contains(got, "Copyright (c) A") || !strings.Contains(got, "Copyright (c) B") {
		t.Fatalf("text = %q", got)
	}
}

func TestACrateUnderOrKeepsOneLicenceWithItsCopyrightAndThirdPartyFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "LICENSE-MIT", mitText)
	write(t, dir, "LICENSE-APACHE", "Apache License\nVersion 2.0\nTERMS AND CONDITIONS FOR USE, REPRODUCTION")
	write(t, dir, "COPYRIGHT", "Copyright C")
	write(t, dir, "LICENSE-THIRD-PARTY", "third party D")
	write(t, dir, "license-update.mjs", "code")
	got := crateLicense(crate{name: "x", license: "MIT OR Apache-2.0", dir: dir}, "")
	if !strings.Contains(got, "Copyright (c) A") || !strings.Contains(got, "Copyright C") || !strings.Contains(got, "third party D") {
		t.Fatalf("text = %q", got)
	}
	if strings.Contains(got, "TERMS AND CONDITIONS") || strings.Contains(got, "code") {
		t.Fatalf("text kept the other choice or a script: %q", got)
	}
}

func TestACrateWithoutALicenceTextNamesItsLicenceAndRepository(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "COPYRIGHT", "Licensed under the MIT license")
	got := crateLicense(crate{name: "x", license: "MIT", dir: dir, repository: "https://example.org/x", authors: []string{"E"}}, "")
	for _, want := range []string{"ships no licence text", "declares MIT", "https://example.org/x", "Copyright (c) E", "Permission is hereby granted", "Licensed under the MIT license"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q not in %q", want, got)
		}
	}
}

func TestACrateWithoutALicenceTextTakesTheKeptTextAndItsSource(t *testing.T) {
	dir, kept := t.TempDir(), filepath.Join(t.TempDir(), "crate", "x-1.0.0")
	if err := os.MkdirAll(kept, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "COPYRIGHT", "Licensed under the MIT license")
	write(t, kept, "LICENSE-MIT", "MIT License\n\nCopyright (c) Upstream\n\n"+mitBody)
	write(t, kept, "SOURCE.txt", "Repository: https://example.org/x\nRef: abc123")
	got := crateLicense(crate{name: "x", license: "MIT", dir: dir, authors: []string{"E"}, texts: kept}, "")
	for _, want := range []string{"ships no licence text", "declares MIT", "licence_texts/crate/x-1.0.0", "Ref: abc123", "--- LICENSE-MIT ---", "Copyright (c) Upstream", "Licensed under the MIT license"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q not in %q", want, got)
		}
	}
	if strings.Contains(got, "Copyright (c) E") || strings.Contains(got, "standard text") {
		t.Fatalf("text fell back to the standard text: %q", got)
	}
}

func TestAPackageWithoutALicenceFileTakesTheKeptText(t *testing.T) {
	dir, kept := t.TempDir(), filepath.Join(t.TempDir(), "npm", "y-2.0.0")
	if err := os.MkdirAll(kept, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, kept, "LICENSE", "(The MIT License)\n\nCopyright (c) Y\n\n"+mitBody)
	write(t, kept, "SOURCE.txt", "taken from the License section of README.md")
	got := webLicense(dir, kept, "y", "MIT", nil)
	for _, want := range []string{"The published package ships no licence text", "package.json declares MIT", "names where it came from:\n\ntaken from the License section", "Copyright (c) Y"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q not in %q", want, got)
		}
	}
	if got := webLicense(dir, filepath.Join(kept, "missing"), "y", "MIT", nil); !strings.Contains(got, "its package.json declares MIT") {
		t.Fatalf("without a kept text: %q", got)
	}
}
