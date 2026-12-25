package parser

import (
	"strings"
	"testing"
)

func TestRestrictedYAML(t *testing.T) {
	for _, s := range []string{"a: &a [*a]", "a: 1\na: 2", "a: !run test", "a: b\n---\nb: c", "a: " + strings.Repeat("[", 200) + strings.Repeat("]", 200), "a: " + strings.Repeat("x", 65536)} {
		if _, e := Mapping(s); e == nil {
			t.Fatal("accepted unsafe document")
		}
	}
}

func FuzzDocument(f *testing.F) {
	f.Add("---\nname: example\n---\n[a](a.md)")
	f.Add("---\r\nx: &x [*x]\r\n---")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 65536 {
			return
		}
		d := Parse(s)
		Markdown(d.Body, d.Start, []string{"@lib/"}, func(string, int, int, string) {})
	})
}
