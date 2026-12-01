package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// githubAnnotations turns the failed cases of cases.tsv into GitHub Actions
// workflow commands, one "::error" per case: GitHub shows them on the run
// and, for files the pull request changes, on the diff. file is relative to
// base (the repository root on a runner); line is the first "<name>:<line>"
// of the case output that names the test file itself (the failing assertion,
// or the "called from" line of a helper outside it), none when there is none.
func githubAnnotations(root, base, cases string) []string {
	var out []string
	for _, c := range parseCases(cases) {
		if c.status != "failed" {
			continue
		}
		file := unescapeField(c.file)
		path := filepath.Join(root, file)
		if rel, err := filepath.Rel(base, path); err == nil && !strings.HasPrefix(rel, "..") {
			path = rel
		}
		output := unescapeField(c.output)
		props := "file=" + escapeProperty(filepath.ToSlash(path))
		if line := caseLine(filepath.Base(file), output); line != "" {
			props += ",line=" + line
		}
		props += ",title=" + escapeProperty(unescapeField(c.name))
		message := strings.TrimSpace(output)
		if message == "" {
			message = "test failed"
		}
		out = append(out, fmt.Sprintf("::error %s::%s", props, escapeData(message)))
	}
	return out
}

// caseLine is the line of the first "<name>:<line>" in output, "" if none.
func caseLine(name, output string) string {
	re := regexp.MustCompile(`(?:^|[\s(✗])` + regexp.QuoteMeta(name) + `:([0-9]+)\b`)
	if m := re.FindStringSubmatch(output); m != nil {
		return m[1]
	}
	return ""
}

var (
	dataEscaper     = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscaper = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

func escapeData(s string) string     { return dataEscaper.Replace(s) }
func escapeProperty(s string) string { return propertyEscaper.Replace(s) }
