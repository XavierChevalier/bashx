package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadsTheNewLinesOfADiff(t *testing.T) {
	got := parseDiff(strings.Join([]string{
		"diff --git a/a b.sh b/a b.sh",
		"--- a/a b.sh\t",
		"+++ b/a b.sh\t",
		"@@ -1 +1,2 @@ main() {",
		"-old",
		"+new",
		"+++ b/not-a-header.sh",
		"@@ -9,2 +10,0 @@",
		"-gone",
		"-gone",
		"@@ -20 +19 @@",
		"-x",
		"+y",
		"diff --git a/gone.sh b/gone.sh",
		"--- a/gone.sh",
		"+++ /dev/null",
		"@@ -1 +0,0 @@",
		"-x",
	}, "\n"))
	expect(t, fmt.Sprint(got), "map[a b.sh:[{1 2} {19 19}]]")
}

func TestListsTheLinesChangedSinceABranch(t *testing.T) {
	repo := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() {
		git(t, repo, "add", ".")
		git(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x")
	}
	git(t, repo, "init", "-qb", "main")
	write("a.sh", "1\n2\n3\n")
	write("other.sh", "1\n")
	commit()
	git(t, repo, "checkout", "-qb", "topic")
	write("a.sh", "1\nTWO\n3\n")
	commit()
	git(t, repo, "checkout", "-q", "main")
	write("other.sh", "changed on main, not by the topic\n")
	commit()
	git(t, repo, "checkout", "-q", "topic")
	write("a.sh", "1\nTWO\n3\n4\n") // not committed
	write("new.sh", "1\n2\n")       // not tracked

	got, err := changesSince(repo, "main")
	if err != nil {
		t.Fatal(err)
	}
	expect(t, fmt.Sprint(got), "map[a.sh:[{2 2} {4 4}] new.sh:[{1 2}]]")
	if _, err := changesSince(repo, "nowhere"); err == nil || !strings.Contains(err.Error(), "nowhere") {
		t.Errorf("an unknown ref: %v", err)
	}
}

func TestReadsSinceAmongTheShortOptions(t *testing.T) {
	o, rc := parseMutationArgs([]string{"-j2", "--since=origin/main", "-n"})
	if rc != -1 || o.since != "origin/main" || o.jobs != 2 || o.dry != 1 || len(o.scripts) != 0 {
		t.Fatalf("%+v %d", o, rc)
	}
}
