package main

import (
	"strings"
	"testing"
)

func TestDisableLineLeavesOutItsOperatorsOnly(t *testing.T) {
	expect(t, mutantsText("[[ $n -lt 0 && $m -eq 1 ]] # bashx-disable-line rel-lt -- -le also yields 0 for 0\n", "rel"),
		"rel-eq:1:[[ $n -lt 0 && $m -ne 1 ]] # bashx-disable-line rel-lt -- -le also yields 0 for 0")
}

func TestDisableNextLineLeavesOutTheNextLine(t *testing.T) {
	expect(t, mutantsText("# bashx-disable-next-line bool -- a default, any value works\nx=true\ny=true\n", "bool"),
		"bool-true:3:y=false")
}

func TestMutationLeavesOutEveryOperator(t *testing.T) {
	expect(t, mutantsText("[[ $a -eq 1 ]] && x=true # bashx-disable-line mutation -- equivalent\n", ""), "")
}

func TestExemptionProblems(t *testing.T) {
	tests := []struct {
		name, script, want string
	}{
		{"no reason", "x=true # bashx-disable-line bool\n", "line 1: bashx-disable-line has no reason"},
		{"empty reason", "x=true # bashx-disable-line bool --\n", "line 1: bashx-disable-line has no reason"},
		{"no operator", "x=true # bashx-disable-line -- why\n", "line 1: bashx-disable-line names no operator"},
		{"unknown operator", "x=true # bashx-disable-line boolean -- why\n", `line 1: bashx-disable-line names "boolean"`},
		{"leaves out nothing", "# bashx-disable-next-line rel -- why\nx=true\n", "line 1: bashx-disable-next-line rel leaves out no mutant"},
		{"old form without a reason", "x=true # no-mutate\n", "line 1: no-mutate has no reason"},
		{"right", "x=true # bashx-disable-line bool -- a default\ny=1 # no-mutate: equivalent\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(exemptionProblems(tt.script), "\n")
			if tt.want == "" && got != "" || !strings.HasPrefix(got, tt.want) {
				t.Errorf("got %q, want it to start with %q", got, tt.want)
			}
		})
	}
}

func TestAMalformedCommentLeavesOutNothing(t *testing.T) {
	expect(t, mutantsText("x=true # bashx-disable-line bool\n", "bool"), "bool-true:1:x=false # bashx-disable-line bool")
}
