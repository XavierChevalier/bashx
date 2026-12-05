package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// configFile is the project's bashx settings, at the root of its git
// repository, as .bashq.yaml is for bashq:
//
//	mutation:
//	  exclude:                 # scripts never mutated
//	    - vendor
//	  operators:
//	    rel-lt:                # a name, a group (rel) or "all"
//	      exclude:
//	        - lib/clock.sh     # say why in a comment
//	    bool:
//	      enabled: false       # off everywhere
//
// Paths are globs, as in bashq: a name without "/" matches at any depth,
// * and ? stay in one directory, ** crosses them, a directory matches
// everything under it.
const configFile = ".bashx.yaml"

// config is what bashx reads from configFile.
type config struct {
	// exclude: the scripts never mutated.
	exclude []*regexp.Regexp
	// operators: per operator name, where it does not run.
	operators map[string]operatorConfig
}

type operatorConfig struct {
	disabled bool
	exclude  []*regexp.Regexp
}

// loadConfig reads <root>/.bashx.yaml; a missing file is an empty config.
func loadConfig(root string) (config, error) {
	data, err := os.ReadFile(filepath.Join(root, configFile))
	if errors.Is(err, os.ErrNotExist) {
		return config{operators: map[string]operatorConfig{}}, nil
	}
	if err != nil {
		return config{}, err
	}
	cfg, err := parseConfig(string(data))
	if err != nil {
		return config{}, fmt.Errorf("%s: %w", configFile, err)
	}
	return cfg, nil
}

// parseConfig reads the settings from the text of a .bashx.yaml.
func parseConfig(text string) (config, error) {
	cfg := config{operators: map[string]operatorConfig{}}
	tree, err := parseYAML(text)
	if err != nil {
		return cfg, err
	}
	top, err := asMap(tree, "the file")
	if err != nil {
		return cfg, err
	}
	for key, v := range top {
		if key != "mutation" {
			return cfg, fmt.Errorf("unknown key %q (known: mutation)", key)
		}
		m, err := asMap(v, "mutation")
		if err != nil {
			return cfg, err
		}
		for k, v := range m {
			switch k {
			case "exclude":
				if cfg.exclude, err = globs(v, "mutation.exclude"); err != nil {
					return cfg, err
				}
			case "operators":
				if err := cfg.readOperators(v); err != nil {
					return cfg, err
				}
			default:
				return cfg, fmt.Errorf("unknown key mutation.%s (known: exclude, operators)", k)
			}
		}
	}
	return cfg, nil
}

func (cfg *config) readOperators(v any) error {
	ops, err := asMap(v, "mutation.operators")
	if err != nil {
		return err
	}
	for name, v := range ops {
		where := "mutation.operators." + name
		var matched []operator
		if name == "all" {
			matched = operators
		} else {
			matched = selectOperators(name)
		}
		if len(matched) == 0 {
			return fmt.Errorf("%s: no operator is named %q (bashx mutate -L lists them; a group such as rel, or all)", where, name)
		}
		settings, err := asMap(v, where)
		if err != nil {
			return err
		}
		var oc operatorConfig
		for k, v := range settings {
			switch k {
			case "enabled":
				s, ok := v.(string)
				if !ok || (s != "true" && s != "false") {
					return fmt.Errorf("%s.enabled: want true or false", where)
				}
				oc.disabled = s == "false"
			case "exclude":
				if oc.exclude, err = globs(v, where+".exclude"); err != nil {
					return err
				}
			default:
				return fmt.Errorf("unknown key %s.%s (known: enabled, exclude)", where, k)
			}
		}
		for _, op := range matched {
			prev := cfg.operators[op.name]
			prev.disabled = prev.disabled || oc.disabled
			prev.exclude = append(prev.exclude, oc.exclude...)
			cfg.operators[op.name] = prev
		}
	}
	return nil
}

// skips reports whether script (relative to the root) is never mutated.
func (cfg config) skips(script string) bool {
	return matchAny(cfg.exclude, script)
}

// operatorsFor keeps the operators of ops that run on script.
func (cfg config) operatorsFor(script string, ops []operator) []operator {
	var out []operator
	for _, op := range ops {
		oc := cfg.operators[op.name]
		if oc.disabled || matchAny(oc.exclude, script) {
			continue
		}
		out = append(out, op)
	}
	return out
}

func matchAny(globs []*regexp.Regexp, path string) bool {
	path = filepath.ToSlash(filepath.Clean(path))
	for _, g := range globs {
		if g.MatchString(path) {
			return true
		}
	}
	return false
}

func globs(v any, where string) ([]*regexp.Regexp, error) {
	var items []any
	switch t := v.(type) {
	case []any:
		items = t
	case string:
		items = []any{t}
	default:
		return nil, fmt.Errorf("%s: want a list of paths", where)
	}
	var out []*regexp.Regexp
	for _, it := range items {
		s, ok := it.(string)
		if !ok || s == "" {
			return nil, fmt.Errorf("%s: want a list of paths", where)
		}
		out = append(out, globRegexp(s))
	}
	return out, nil
}

// globRegexp turns a path glob into a regular expression, as bashq does.
func globRegexp(glob string) *regexp.Regexp {
	glob = strings.TrimPrefix(filepath.ToSlash(glob), "./")
	glob = strings.TrimSuffix(glob, "/")
	var b strings.Builder
	b.WriteString("^")
	if !strings.Contains(glob, "/") {
		b.WriteString("(?:.*/)?")
	}
	for i := 0; i < len(glob); i++ {
		c := glob[i]
		switch {
		case c == '*' && i+1 < len(glob) && glob[i+1] == '*':
			i++
			if i+1 < len(glob) && glob[i+1] == '/' {
				i++
				b.WriteString("(?:.*/)?")
			} else {
				b.WriteString(".*")
			}
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("(?:/.*)?$")
	return regexp.MustCompile(b.String())
}

func asMap(v any, where string) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: want keys", where)
	}
	return m, nil
}

// yamlLine is one meaningful line: its indentation and its text, without
// its comment.
type yamlLine struct {
	nr, indent int
	text       string
}

// parseYAML reads the subset of YAML a .bashx.yaml needs: nested keys,
// lists of strings (one "- item" per line, or [a, b]), plain or quoted
// strings, comments. Anything else is an error, not a guess.
func parseYAML(text string) (any, error) {
	var lines []yamlLine
	for i, raw := range strings.Split(text, "\n") {
		if lead := raw[:len(raw)-len(strings.TrimLeft(raw, " \t"))]; strings.Contains(lead, "\t") {
			return nil, fmt.Errorf("line %d: indent with spaces, not tabs", i+1)
		}
		s := stripComment(raw)
		if strings.TrimSpace(s) == "" {
			continue
		}
		lines = append(lines, yamlLine{nr: i + 1, indent: len(s) - len(strings.TrimLeft(s, " ")), text: strings.TrimSpace(s)})
	}
	if len(lines) == 0 {
		return nil, nil
	}
	v, rest, err := parseBlock(lines, lines[0].indent)
	if err != nil {
		return nil, err
	}
	if len(rest) > 0 {
		return nil, fmt.Errorf("line %d: unexpected indentation", rest[0].nr)
	}
	return v, nil
}

// stripComment removes a # comment (at the start, or after a blank) that is
// not inside quotes.
func stripComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (i == 0 || s[i-1] == ' '):
			return s[:i]
		}
	}
	return s
}

// parseBlock reads the lines at one indentation: a list or a map.
func parseBlock(lines []yamlLine, indent int) (any, []yamlLine, error) {
	if strings.HasPrefix(lines[0].text, "- ") || lines[0].text == "-" {
		var list []any
		for len(lines) > 0 && lines[0].indent == indent && (strings.HasPrefix(lines[0].text, "- ") || lines[0].text == "-") {
			item := strings.TrimSpace(strings.TrimPrefix(lines[0].text, "-"))
			if item == "" || strings.HasSuffix(item, ":") || strings.Contains(item, ": ") {
				return nil, nil, fmt.Errorf("line %d: a list holds paths only", lines[0].nr)
			}
			s, err := scalar(item, lines[0].nr)
			if err != nil {
				return nil, nil, err
			}
			list = append(list, s)
			lines = lines[1:]
		}
		if len(lines) > 0 && lines[0].indent > indent {
			return nil, nil, fmt.Errorf("line %d: unexpected indentation", lines[0].nr)
		}
		return list, lines, nil
	}
	m := map[string]any{}
	for len(lines) > 0 && lines[0].indent == indent {
		l := lines[0]
		key, value, ok := strings.Cut(l.text, ":")
		key = strings.TrimSpace(key)
		if !ok || key == "" || (value != "" && value[0] != ' ') {
			return nil, nil, fmt.Errorf("line %d: want key: value", l.nr)
		}
		if _, dup := m[key]; dup {
			return nil, nil, fmt.Errorf("line %d: %s is set twice", l.nr, key)
		}
		lines = lines[1:]
		value = strings.TrimSpace(value)
		if value != "" {
			v, err := inlineValue(value, l.nr)
			if err != nil {
				return nil, nil, err
			}
			m[key] = v
			continue
		}
		if len(lines) == 0 || lines[0].indent < indent || (lines[0].indent == indent && !strings.HasPrefix(lines[0].text, "-")) {
			m[key] = nil
			continue
		}
		child := lines[0].indent
		if child == indent && !strings.HasPrefix(lines[0].text, "-") {
			return nil, nil, fmt.Errorf("line %d: indent the value of %s", lines[0].nr, key)
		}
		v, rest, err := parseBlock(lines, child)
		if err != nil {
			return nil, nil, err
		}
		m[key], lines = v, rest
	}
	if len(lines) > 0 && lines[0].indent > indent {
		return nil, nil, fmt.Errorf("line %d: unexpected indentation", lines[0].nr)
	}
	return m, lines, nil
}

// inlineValue reads a value on the line of its key: [a, b] or a string.
func inlineValue(v string, nr int) (any, error) {
	if strings.HasPrefix(v, "[") {
		if !strings.HasSuffix(v, "]") {
			return nil, fmt.Errorf("line %d: a [list] ends on its line", nr)
		}
		var list []any
		inner := strings.TrimSpace(v[1 : len(v)-1])
		if inner == "" {
			return list, nil
		}
		for _, it := range strings.Split(inner, ",") {
			s, err := scalar(strings.TrimSpace(it), nr)
			if err != nil {
				return nil, err
			}
			list = append(list, s)
		}
		return list, nil
	}
	return scalar(v, nr)
}

// scalar reads a plain or quoted string.
func scalar(s string, nr int) (string, error) {
	if s == "" {
		return "", fmt.Errorf("line %d: empty value", nr)
	}
	if q := s[0]; q == '"' || q == '\'' {
		if len(s) < 2 || s[len(s)-1] != q {
			return "", fmt.Errorf("line %d: unclosed quote", nr)
		}
		return s[1 : len(s)-1], nil
	}
	if strings.ContainsAny(s[:1], "{&*!|>%@`") {
		return "", fmt.Errorf("line %d: %q is not supported here: quote it", nr, s)
	}
	return s, nil
}
