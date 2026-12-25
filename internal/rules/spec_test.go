package rules

import (
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/parser"
)

func TestSpec(t *testing.T) {
	for _, s := range []struct{ yaml, id string }{
		{"name: good\ndescription: foo---bar", ""},
		{"name: good\ndescription: foo\nmetadata: {x: 1}", "SPEC_METADATA"},
		{"name: good\ndescription: foo\nname: bad", "SPEC_FRONTMATTER"},
	} {
		d := parser.Parse("---\n" + s.yaml + "\n---\nbody")
		var got string
		Spec(d, "good", "standard", func(id string, _, _ int, _ string) { got += id })
		if got != s.id {
			t.Errorf("%s: got %s", s.yaml, got)
		}
	}
}
