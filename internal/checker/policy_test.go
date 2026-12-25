package checker

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestProjectPolicy(t *testing.T) {
	d := t.TempDir()
	file := put(t, d, "config.yaml", `version: 1
profile: codex
reference-aliases: {'@docs/': shared/}
rules:
  QUALITY_BODY_LINES: {max: 2, severity: info}
custom-rules:
  - {id: TEAM, target: body, match: forbidden, pattern: draft, message: Remove draft, severity: warning}
`)
	p := put(t, d, "good/SKILL.md", valid+"@docs/example.md draft [missing](missing.md)\n")
	put(t, d, "shared/example.md", "guide")
	put(t, d, "good/agents/openai.yaml", "interface: {icon_small: 'https://example.com/image'}")
	c, e := config.Load(file, "", "")
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range Check(c, file, []string{p}, false).Findings {
		if f.ID == "REF_MISSING" {
			c.Suppress = []config.Exception{{ID: f.ID, Path: f.Path, Line: f.Line, Fingerprint: f.Fingerprint, Reason: "Generated example"}}
		}
	}
	check := func() model.Report { return Check(c, file, []string{p}, false) }
	r := Check(c, file, []string{p}, false)
	if !r.Complete || r.Summary.Suppressed != 1 || r.Summary.Info != 1 || r.Summary.Errors != 1 || r.Summary.Warnings != 1 || !slices.Contains(ids(r), "TEAM") {
		t.Fatal(r)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if !reflect.DeepEqual(r, check()) {
				t.Error("concurrent result differs")
			}
		})
	}
	wg.Wait()
	for _, input := range []string{t.TempDir(), file, filepath.Join(d, "missing")} {
		if Check(c, file, []string{input}, false).Complete {
			t.Error(input)
		}
	}
	put(t, d, "good/SKILL.md", "---\nname: "+strings.Repeat("x", 65537)+"\n---\nx")
	if Check(c, file, []string{p}, false).Complete {
		t.Error("oversized YAML")
	}
}
