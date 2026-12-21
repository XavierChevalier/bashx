package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// lineRange: lines first to last, both included.
type lineRange struct{ first, last int }

// changedLines: per file (relative to the git root), its lines that are new.
type changedLines map[string][]lineRange

func (c changedLines) has(path string, line int) bool {
	for _, r := range c[path] {
		if r.first <= line && line <= r.last {
			return true
		}
	}
	return false
}

// changesSince lists the lines added or changed since the current branch left
// ref: committed, staged, not staged, and the files git does not track yet.
func changesSince(root, ref string) (changedLines, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "core.quotePath=false"}, args...)...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(stderr.String()))
		}
		return string(out), nil
	}
	base, err := git("merge-base", ref, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("no common commit with %s (in CI, fetch the whole history: fetch-depth: 0)", ref)
	}
	diff, err := git("diff", "--unified=0", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", strings.TrimSpace(base), "--")
	if err != nil {
		return nil, err
	}
	changes := parseDiff(diff)
	untracked, err := git("ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for _, path := range strings.Split(untracked, "\x00") {
		if data, err := os.ReadFile(filepath.Join(root, path)); path != "" && err == nil {
			changes[path] = []lineRange{{1, len(fileLines(string(data)))}}
		}
	}
	return changes, nil
}

var hunkRe = regexp.MustCompile(`^@@ -\S+ \+([0-9]+)(?:,([0-9]+))? @@`)

// parseDiff reads the new side of a `git diff --unified=0`.
func parseDiff(diff string) changedLines {
	changes := changedLines{}
	path := ""
	left := 0 // lines of the current hunk still to come: they are not headers
	sc := bufio.NewScanner(strings.NewReader(diff))
	sc.Buffer(nil, len(diff)+1)
	for sc.Scan() {
		line := sc.Text()
		if left > 0 && strings.HasPrefix(line, "+") {
			left--
			continue
		}
		if name, ok := strings.CutPrefix(line, "+++ b/"); ok {
			path = strings.TrimSuffix(name, "\t") // git ends a name with a space by a tab
			continue
		}
		if m := hunkRe.FindStringSubmatch(line); m != nil {
			first, _ := strconv.Atoi(m[1])
			left = 1
			if m[2] != "" {
				left, _ = strconv.Atoi(m[2])
			}
			if left > 0 {
				changes[path] = append(changes[path], lineRange{first, first + left - 1})
			}
		}
	}
	return changes
}

// changedScripts are the changed files bashx mutate can run: scripts named
// *.sh or *.bash, not test files, that have tests of their own or are given
// some. The others are returned apart.
func changedScripts(root string, changes changedLines, givenTests bool) (scripts, untested []string) {
	for path := range changes {
		if ext := filepath.Ext(path); (ext != ".sh" && ext != ".bash") || strings.HasSuffix(path, ".test.sh") {
			continue
		}
		if givenTests || len(ownTests(root, path)) > 0 {
			scripts = append(scripts, path)
		} else {
			untested = append(untested, path)
		}
	}
	sort.Strings(scripts)
	sort.Strings(untested)
	return scripts, untested
}
