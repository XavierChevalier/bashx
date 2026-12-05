package main

import (
	"strings"
	"testing"
)

const sampleConfig = `# bashx settings
mutation:
  exclude:
    - vendor          # third-party
    - "lib/gen/*.sh"
  operators:
    rel-lt:
      exclude:
        - lib/clock.sh   # -le also yields 0 for 0
    stmt-del:
      exclude: [lib/fs.sh, lib/log.sh]
    bool:
      enabled: false
`

func TestConfigTurnsOperatorsOffOnTheirScripts(t *testing.T) {
	cfg, err := parseConfig(sampleConfig)
	if err != nil {
		t.Fatal(err)
	}
	names := func(script string) string {
		var out []string
		for _, op := range cfg.operatorsFor(script, selectOperators("rel-lt,rel-le,stmt-del,bool")) {
			out = append(out, op.name)
		}
		return strings.Join(out, ",")
	}
	expect(t, names("lib/clock.sh"), "rel-le,stmt-del")
	expect(t, names("lib/fs.sh"), "rel-lt,rel-le")
	expect(t, names("lib/other.sh"), "rel-lt,rel-le,stmt-del")
	if !cfg.skips("a/vendor/x.sh") || !cfg.skips("lib/gen/a.sh") || cfg.skips("lib/gen/sub/a.sh") || cfg.skips("lib/clock.sh") {
		t.Error("mutation.exclude does not match as a bashq glob")
	}
}

func TestConfigGroupsAndAll(t *testing.T) {
	cfg, err := parseConfig("mutation:\n  operators:\n    rel:\n      exclude: [a.sh]\n    all:\n      exclude: [b.sh]\n")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(cfg.operatorsFor("a.sh", selectOperators("rel"))); n != 0 {
		t.Errorf("the rel group left %d operators on a.sh", n)
	}
	if n := len(cfg.operatorsFor("b.sh", operators)); n != 0 {
		t.Errorf("all left %d operators on b.sh", n)
	}
	if n := len(cfg.operatorsFor("c.sh", operators)); n != len(operators) {
		t.Errorf("c.sh lost operators: %d of %d", n, len(operators))
	}
}

func TestEmptyConfigTurnsNothingOff(t *testing.T) {
	for _, text := range []string{"", "# nothing\n", "mutation:\n"} {
		cfg, err := parseConfig(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if n := len(cfg.operatorsFor("a.sh", operators)); n != len(operators) {
			t.Errorf("%q turned operators off", text)
		}
	}
}

func TestConfigErrors(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"unknown top key", "mutations:\n", `unknown key "mutations"`},
		{"unknown mutation key", "mutation:\n  exclud: [a]\n", "unknown key mutation.exclud"},
		{"unknown operator", "mutation:\n  operators:\n    rel-lte:\n      exclude: [a]\n", `no operator is named "rel-lte"`},
		{"unknown operator key", "mutation:\n  operators:\n    rel-lt:\n      files: [a]\n", "unknown key mutation.operators.rel-lt.files"},
		{"enabled is a boolean", "mutation:\n  operators:\n    rel-lt:\n      enabled: no\n", "want true or false"},
		{"a path list holds paths", "mutation:\n  exclude:\n    - a: b\n", "a list holds paths only"},
		{"tabs", "mutation:\n\texclude: [a]\n", "indent with spaces"},
		{"set twice", "mutation:\nmutation:\n", "set twice"},
		{"unclosed list", "mutation:\n  exclude: [a, b\n", "ends on its line"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseConfig(tt.text)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
