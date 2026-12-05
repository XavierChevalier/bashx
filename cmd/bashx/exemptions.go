package main

import (
	"fmt"
	"regexp"
	"strings"
)

// A line is left out of mutation testing by a comment that names the
// operators and says why, as bashq-disable and oxlint-disable comments do:
//
//	[[ ${n} -lt 0 ]] && n=0 # bashx-disable-line rel-lt -- -le also yields 0 for 0
//	# bashx-disable-next-line stmt-del -- a log line, not part of the contract
//	logger::log_info "done"
//
// Operators are named as with -o: a name (rel-lt), a group (rel), or
// mutation for all of them. The reason after " -- " is required.
// "# no-mutate: <why>" is the old form: every operator on its line.

var (
	exemptionRe = regexp.MustCompile(`(?:^|\s)#\s*bashx-(disable-next-line|disable-line)\b(.*)$`)
	// noMutateRe: the old "# no-mutate" comment, after code.
	noMutateRe = regexp.MustCompilePOSIX(`[ \t]#[ \t]*no-mutate([ \t:]|$)`)
)

// exemption: the operators a comment leaves out on one line.
type exemption struct {
	// at is the line of the comment, line the line it exempts.
	at, line int
	kind     string
	ops      []operator
	names    []string
}

// exempts reports whether the exemption leaves out op on its line.
func (e exemption) exempts(op string) bool {
	for _, o := range e.ops {
		if o.name == op {
			return true
		}
	}
	return false
}

// parseExemptions reads the exemption comments of a script, and the
// problems of the malformed ones: no reason, no operator, an unknown one.
// A malformed comment exempts nothing.
func parseExemptions(content string) ([]exemption, []string) {
	var out []exemption
	var problems []string
	for i, text := range fileLines(content) {
		nr := i + 1
		if loc := noMutateRe.FindStringIndex(text); loc != nil {
			why := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text[loc[0]:]), "#"))
			why = strings.TrimSpace(strings.TrimPrefix(why, "no-mutate"))
			if why = strings.TrimSpace(strings.TrimPrefix(why, ":")); why == "" {
				problems = append(problems, fmt.Sprintf("line %d: no-mutate has no reason: write # bashx-disable-line mutation -- <why>", nr))
				continue
			}
			out = append(out, exemption{at: nr, line: nr, kind: "no-mutate", ops: operators, names: []string{"mutation"}})
			continue
		}
		m := exemptionRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		kind := "bashx-" + m[1]
		list, reason, _ := strings.Cut(m[2], " -- ")
		list = strings.TrimSuffix(strings.TrimSpace(list), " --")
		names := strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		bad := func(msg string) { problems = append(problems, fmt.Sprintf("line %d: %s %s", nr, kind, msg)) }
		if len(names) == 0 {
			bad("names no operator: name them as with -o (rel-lt, rel, mutation for all)")
			continue
		}
		if strings.TrimSpace(reason) == "" {
			bad(fmt.Sprintf("has no reason: say why after \" -- \", e.g. # %s %s -- <why>", kind, strings.Join(names, ", ")))
			continue
		}
		var ops []operator
		known := true
		for _, n := range names {
			if n == "mutation" {
				ops = append(ops, operators...)
				continue
			}
			sel := selectOperators(n)
			if len(sel) == 0 {
				bad(fmt.Sprintf("names %q, which is no operator (bashx mutate -L lists them)", n))
				known = false
				continue
			}
			ops = append(ops, sel...)
		}
		if !known {
			continue
		}
		line := nr
		if m[1] == "disable-next-line" {
			line = nr + 1
		}
		out = append(out, exemption{at: nr, line: line, kind: kind, ops: ops, names: names})
	}
	return out, problems
}

// exemptionsByLine: the exemptions of a script, by the line they exempt.
func exemptionsByLine(content string) map[int][]exemption {
	ex, _ := parseExemptions(content)
	out := map[int][]exemption{}
	for _, e := range ex {
		out[e.line] = append(out[e.line], e)
	}
	return out
}

// exempted reports whether op is left out on line.
func exempted(byLine map[int][]exemption, line int, op string) bool {
	for _, e := range byLine[line] {
		if e.exempts(op) {
			return true
		}
	}
	return false
}

// exemptionProblems: what is wrong with the exemption comments of a script:
// malformed ones, and bashx-disable comments that leave out no mutant of
// any operator (the code changed: remove them).
func exemptionProblems(content string) []string {
	ex, problems := parseExemptions(content)
	raw := generateAll(content, operators)
	for _, e := range ex {
		if e.kind == "no-mutate" {
			continue // the old form keeps its old, lenient meaning
		}
		used := false
		for _, m := range raw {
			if m.changes[0].line == e.line && e.exempts(m.op) {
				used = true
				break
			}
		}
		if !used {
			problems = append(problems, fmt.Sprintf("line %d: %s %s leaves out no mutant: remove it", e.at, e.kind, strings.Join(e.names, ", ")))
		}
	}
	return problems
}
