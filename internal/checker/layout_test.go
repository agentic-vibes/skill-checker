package checker

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestLayoutRedGreen(t *testing.T) {
	for _, tc := range []struct{ name, rule, path string }{
		{"missing", "LAYOUT_ENTRY", "pending/SKILL.md"},
		{"nested", "LAYOUT_NESTED", "good/examples/sub/SKILL.md"},
		{"case", "LAYOUT_RESOURCE", "good/References"},
		{"file", "LAYOUT_RESOURCE", "good/assets"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, state := range []string{"red", "green"} {
				t.Run(state, func(t *testing.T) {
					d := t.TempDir()
					put(t, d, "good/SKILL.md", valid)
					put(t, d, "good/templates/custom.md", "custom structure")
					put(t, d, "_shared/scripts/helper.sh", "")
					put(t, d, "node_modules/unused/scripts/helper.sh", "")
					red := state == "red"
					switch tc.name {
					case "missing":
						put(t, d, "pending/scripts/run.py", "")
						if !red {
							put(t, d, "pending/SKILL.md", "---\nname: pending\ndescription: Check pending work.\n---\nRun `scripts/run.py`.")
						}
					case "nested":
						if red {
							put(t, d, tc.path, "not a skill")
						} else {
							put(t, d, "good/examples/sub/guide.md", "an example")
						}
					case "case", "file":
						if red && tc.name == "file" {
							put(t, d, tc.path, "data")
						} else {
							name := tc.path
							if !red && tc.name == "case" {
								name = "good/references"
							}
							if err := os.MkdirAll(filepath.Join(d, name), 0755); err != nil {
								t.Fatal(err)
							}
						}
					}
					r := Check(conf(t, ""), "", []string{d}, false)
					if !r.Complete || r.Summary.Suppressed != 0 {
						t.Fatal(r)
					}
					if !red {
						if len(r.Findings) != 0 {
							t.Fatal(r.Findings)
						}
						return
					}
					if !slices.Equal(ids(r), []string{tc.rule}) || r.Findings[0].Path != filepath.Base(d)+"/"+tc.path {
						t.Fatal(r.Findings)
					}
				})
			}
		})
	}
}

func TestEvidenceCannotFollowSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires symlink permission")
	}
	d := t.TempDir()
	p := put(t, d, "policy.yaml", "version: 1")
	put(t, d, "skills/good/SKILL.md", valid+"[tool](run.sh)")
	external := t.TempDir()
	put(t, external, "run.sh", "")
	put(t, external, "checks_test.go", "run.sh")
	if err := os.Symlink(external, filepath.Join(d, "tests")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(external, "run.sh"), filepath.Join(d, "run.sh")); err != nil {
		t.Fatal(err)
	}
	r := Inspect(conf(t, ""), p, []string{filepath.Join(d, "skills")}, false, "")
	if !r.Complete || len(r.Findings) != 1 {
		t.Fatal(r)
	}
	a := r.Findings[0].Advice
	if a == nil || len(a.Candidates)+len(a.RelatedTests) != 0 {
		t.Fatal(a)
	}
}

func TestEvidenceDoesNotChangeNormalReport(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[a](missing.md) [b](missing2.md)")
	c := conf(t, "")
	normal := Check(c, "", []string{d}, false)
	verbose := Inspect(c, "", []string{d}, false, "")
	if len(normal.Findings) != 2 || !slices.EqualFunc(normal.Findings, verbose.Findings, func(a, b model.Finding) bool {
		if b.Advice == nil {
			return false
		}
		b.Advice = nil
		return a == b
	}) {
		t.Fatal(normal, verbose)
	}
}
