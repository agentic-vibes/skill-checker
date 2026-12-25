package rules

import (
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/parser"
)

func TestBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, desc, extra, want string }{
		{strings.Repeat("a", 64), strings.Repeat("é", 1024), "compatibility: " + strings.Repeat("x", 500), ""},
		{strings.Repeat("a", 65), "ok", "", "SPEC_NAME"},
		{"-no", "ok", "", "SPEC_NAME"}, {"a--b", "ok", "", "SPEC_NAME"}, {"no-", "ok", "", "SPEC_NAME"},
		{"good", strings.Repeat("a", 1025), "", "SPEC_DESCRIPTION"},
		{"good", "okay", "compatibility: " + strings.Repeat("a", 501), "SPEC_COMPATIBILITY"},
		{"good", "okay", "metadata: {version: '1'}", ""},
		{"ｇood", "okay", "", "PORTABILITY_NAME"},
		{"český", "okay", "", "PORTABILITY_NAME"},
	} {
		d := parser.Parse("---\r\nname: " + tc.name + "\r\ndescription: " + tc.desc + "\r\n" + tc.extra + "\r\n---\r\nbody")
		var got string
		Spec(d, Normalize(tc.name), "standard", func(id string, line, col int, _ string) {
			got += id
			if line < 2 || col < 1 {
				t.Error(line, col)
			}
		})
		if got != tc.want {
			t.Error(got, tc.want)
		}
	}
}
