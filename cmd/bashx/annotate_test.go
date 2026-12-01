package main

import (
	"reflect"
	"testing"
)

func TestGithubAnnotations(t *testing.T) {
	cases := "" +
		"tests/ok.test.sh\tpassed\t3\tshould pass\t\n" +
		"tests/cases.test.sh\tfailed\t9\tshould compare\t" +
		escapeField("✗ cases.test.sh:4  assert \"1 & 2\" == \"1 & 3\"\n  expected: 1 & 3") + "\n" +
		"tests/cases.test.sh\tfailed\t9\tshould help, 100%\t" +
		escapeField("✗ helper.sh:1  check_it() {\n  called from cases.test.sh:5 (test_should_help)") + "\n" +
		"tests/bad.test.sh\tfailed\t0\t(whole file)\tboom\n" +
		"tests/quiet.test.sh\tfailed\t0\t(whole file)\t\n" +
		"tests/skip.test.sh\tskipped\t0\tshould wait\tskipped: later\n"
	got := githubAnnotations("/repo/sub", "/repo", cases)
	want := []string{
		"::error file=sub/tests/cases.test.sh,line=4,title=should compare::✗ cases.test.sh:4  assert \"1 & 2\" == \"1 & 3\"%0A  expected: 1 & 3",
		"::error file=sub/tests/cases.test.sh,line=5,title=should help%2C 100%25::✗ helper.sh:1  check_it() {%0A  called from cases.test.sh:5 (test_should_help)",
		"::error file=sub/tests/bad.test.sh,title=(whole file)::boom",
		"::error file=sub/tests/quiet.test.sh,title=(whole file)::test failed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("githubAnnotations:\n got  %q\n want %q", got, want)
	}
}

func TestGithubAnnotationsOutsideBase(t *testing.T) {
	got := githubAnnotations("/elsewhere", "/repo", "a.test.sh\tfailed\t0\t(whole file)\tx\n")
	want := []string{"::error file=/elsewhere/a.test.sh,title=(whole file)::x"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCaseLineIgnoresLongerNames(t *testing.T) {
	if got := caseLine("a.test.sh", "✗ xa.test.sh:3  boom"); got != "" {
		t.Fatalf("caseLine = %q, want none", got)
	}
}
