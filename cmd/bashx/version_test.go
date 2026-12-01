package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// release-please bumps them together; a hand edit of one would leave the
// changelog out of step with the tag. The binary's own version comes from the
// tag (ldflags or the module version), not from a file.
func TestAgreesOnTheVersionEverywhere(t *testing.T) {
	read := func(path, pattern string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(pattern).FindSubmatch(data)
		if m == nil {
			t.Fatalf("no version in %s", path)
		}
		return string(m[1])
	}
	manifest := read("../../.release-please-manifest.json", `"\."\s*:\s*"([^"]+)"`)
	for path, got := range map[string]string{
		"version.txt":  read("../../version.txt", `^(\S+)`),
		"CHANGELOG.md": read("../../CHANGELOG.md", `(?m)^## \[([0-9][^\]]*)\]`),
	} {
		if got != manifest {
			t.Errorf("%s says %s, .release-please-manifest.json %s", path, got, manifest)
		}
	}
}

// Inside the x-release-please blocks of the docs, every version is the
// released one. The generic updater bumps only the first version of a line
// (a download URL naming it twice kept the old archive name), and only in
// the files listed in release-please-config.json.
func TestDocsShowTheReleasedVersion(t *testing.T) {
	data, err := os.ReadFile("../../.release-please-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(regexp.MustCompile(`"\."\s*:\s*"([^"]+)"`).FindSubmatch(data)[1])
	config, err := os.ReadFile("../../release-please-config.json")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)<!-- x-release-please-start-version -->(.*?)<!-- x-release-please-end -->`)
	version := regexp.MustCompile(`(?:^|[^0-9.])([0-9]+\.[0-9]+\.[0-9]+)`)
	files, _ := filepath.Glob("../../docs/*.md")
	files = append(files, "../../README.md")
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(path, "../../")
		blocks := block.FindAllSubmatch(data, -1)
		if len(blocks) > 0 && !strings.Contains(string(config), `"path": "`+name+`"`) {
			t.Errorf("%s has release-please blocks but is not in release-please-config.json extra-files", name)
		}
		for _, b := range blocks {
			for _, line := range strings.Split(string(b[1]), "\n") {
				found := version.FindAllStringSubmatch(line, -1)
				if len(found) > 1 {
					t.Errorf("%s: two versions on one line, release-please bumps only the first: %s", name, line)
				}
				for _, m := range found {
					if v := m[1]; v != manifest {
						t.Errorf("%s: %s, want %s: %s", name, v, manifest, line)
					}
				}
			}
		}
	}
}
