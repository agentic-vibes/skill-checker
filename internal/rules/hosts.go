package rules

import (
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
	"go.yaml.in/yaml/v3"
)

func boolean(n *yaml.Node) bool { return n.Tag == "!!bool" }

func list(n *yaml.Node) bool {
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return false
	}
	for _, v := range n.Content {
		if !text(v) {
			return false
		}
	}
	return true
}

var extensions = map[string]Predicate{
	"disable-model-invocation": boolean, "user-invocable": boolean, "argument-hint": text, "agent": text, "model": text, "allowed-tools": func(n *yaml.Node) bool { return text(n) || list(n) },
	"context": func(n *yaml.Node) bool { return n.Value == "fork" },
	"hooks": func(n *yaml.Node) bool {
		if len(parser.Fields(n)) == 0 {
			return false
		}
		for _, events := range parser.Fields(n) {
			if events.Kind != yaml.SequenceNode || len(events.Content) == 0 {
				return false
			}
			for _, event := range events.Content {
				hooks := parser.Fields(event)["hooks"]
				if hooks == nil || hooks.Kind != yaml.SequenceNode || len(hooks.Content) == 0 {
					return false
				}
				for _, h := range hooks.Content {
					f := parser.Fields(h)
					if !text(f["type"]) || f["type"].Value == "command" && !text(f["command"]) {
						return false
					}
				}
			}
		}
		return true
	},
}

func Codex(s string, emit model.Emit) []model.Link {
	m, e := parser.Mapping(s)
	if e != nil {
		emit("CODEX_MANIFEST", 0, 0, "")
		return nil
	}
	var links []model.Link
	invalid := func(n *yaml.Node) { emit("CODEX_MANIFEST", n.Line, n.Column, "") }
	for key, v := range parser.Fields(m) {
		if v.Kind != yaml.MappingNode {
			invalid(v)
			continue
		}
		f := parser.Fields(v)
		switch key {
		case "interface":
			for k, n := range f {
				if !text(n) {
					invalid(n)
					continue
				}
				if k == "icon_small" || k == "icon_large" {
					links = append(links, model.Link{Target: n.Value, Line: n.Line})
				}
			}
		case "policy":
			if n := f["allow_implicit_invocation"]; n != nil && !boolean(n) {
				invalid(n)
			}
		case "dependencies":
			t := f["tools"]
			if t == nil || t.Kind != yaml.SequenceNode {
				invalid(v)
				continue
			}
			for _, tool := range t.Content {
				a := parser.Fields(tool)
				if !text(a["type"]) || !text(a["value"]) || !stringMap(tool) {
					invalid(tool)
				}
			}
		default:
			invalid(v)
		}
	}
	return links
}
