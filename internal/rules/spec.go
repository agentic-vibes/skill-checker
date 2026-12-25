package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/unicode/norm"
)

func Normalize(s string) string { return norm.NFKC.String(s) }

func validName(s string) bool {
	if s == "" || utf8.RuneCountInString(s) > 64 || strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") || strings.Contains(s, "--") || strings.ToLower(s) != s {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-' {
			return false
		}
	}
	return true
}

func text(n *yaml.Node) bool { return n != nil && n.Tag == "!!str" && strings.TrimSpace(n.Value) != "" }

func stringMap(n *yaml.Node) bool {
	return invalidStringEntry(n) == nil
}

// Point at the offending key even when its value starts on the next line.
func invalidStringEntry(n *yaml.Node) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		return n
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Tag != "!!str" || n.Content[i+1].Tag != "!!str" {
			return n.Content[i]
		}
	}
	return nil
}

type Predicate func(*yaml.Node) bool

func Spec(d parser.Document, dir, profile string, emit model.Emit) (string, string) {
	if d.Meta == nil {
		emit("SPEC_FRONTMATTER", 0, 0, "")
		return "", ""
	}
	fields := parser.Fields(d.Meta)
	for _, key := range []string{"name", "description"} {
		if fields[key] == nil {
			emit("SPEC_"+strings.ToUpper(key), 0, 0, "")
		}
	}
	validators := map[string]Predicate{
		"name": func(n *yaml.Node) bool {
			return text(n) && validName(Normalize(n.Value)) && Normalize(n.Value) == Normalize(dir)
		},
		"description":   func(n *yaml.Node) bool { return text(n) && utf8.RuneCountInString(n.Value) <= 1024 },
		"compatibility": func(n *yaml.Node) bool { return text(n) && utf8.RuneCountInString(n.Value) <= 500 },
		"license":       func(n *yaml.Node) bool { return n.Tag == "!!str" },
		"allowed-tools": func(n *yaml.Node) bool { return text(n) && !strings.ContainsAny(n.Value, ",\n\t") },
	}
	for i := 0; i < len(d.Meta.Content); i += 2 {
		k, n := d.Meta.Content[i], d.Meta.Content[i+1]
		key := k.Value
		if key == "name" && len(n.Value) != utf8.RuneCountInString(n.Value) {
			emit("PORTABILITY_NAME", n.Line+1, n.Column, "")
		}
		if profile == "claude-code" {
			if check, ok := extensions[key]; ok && (key != "allowed-tools" || n.Kind == yaml.SequenceNode || strings.Contains(n.Value, ",")) {
				id := "CLAUDE_EXTENSION"
				if !check(n) {
					id = "CLAUDE_FIELD"
				}
				emit(id, k.Line+1, k.Column, key)
				continue
			}
		}
		if key == "metadata" {
			if bad := invalidStringEntry(n); bad != nil {
				emit("SPEC_METADATA", bad.Line+1, bad.Column, "")
			}
		} else if valid, ok := validators[key]; !ok {
			emit("SPEC_EXTRA_FIELD", k.Line+1, k.Column, key)
		} else if !valid(n) {
			emit("SPEC_"+strings.ToUpper(strings.ReplaceAll(key, "-", "_")), n.Line+1, n.Column, "")
		}
	}
	var name, desc string
	if n := fields["name"]; text(n) {
		name = Normalize(n.Value)
	}
	if n := fields["description"]; text(n) {
		desc = strings.ToLower(strings.Join(strings.Fields(n.Value), " "))
		switch desc {
		case "test", "todo", "example", "helper", "a skill", "use when needed", "...":
			emit("QUALITY_DESCRIPTION_TRIGGER", n.Line+1, n.Column, "")
		}
	}
	return name, desc
}
