package rules

import (
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/parser"
)

func TestHosts(t *testing.T) {
	for _, tc := range []struct {
		entry string
		valid bool
	}{
		{"allowed-tools: [Read, Write]", true}, {"allowed-tools: [1]", false}, {"allowed-tools: []", false},
		{"hooks: {PreToolUse: [{hooks: [{type: command, command: example}]}]}", true},
		{"hooks: {PreToolUse: [{hooks: [{type: command}]}]}", false},
		{"hooks: {PreToolUse: [{}]}", false}, {"hooks: {PreToolUse: false}", false}, {"hooks: {}", false},
	} {
		var id string
		Spec(parser.Parse("---\nname: good\ndescription: Check files.\n"+tc.entry+"\n---\nBody"), "good", "claude-code", func(s string, _, _ int, _ string) { id = s })
		if (id == "CLAUDE_EXTENSION") != tc.valid || id != "CLAUDE_FIELD" && !tc.valid {
			t.Error(tc, id)
		}
	}
	for _, s := range []string{"[", "interface: {icon_small: true}", "policy: 0", "dependencies: {}", "dependencies: {tools: [wrong]}", "other: {}"} {
		invalid := false
		Codex(s, func(string, int, int, string) { invalid = true })
		if !invalid {
			t.Error(s)
		}
	}
}
