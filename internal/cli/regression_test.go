package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestRedGreen(t *testing.T) {
	for _, tc := range []struct {
		name, rule  string
		line, count int
	}{
		{"code-review-github", "REF_MISSING", 5, 1},
		{"api-guide", "SPEC_DESCRIPTION", 3, 1},
		{"agents-sdk", "QUALITY_SCRIPT_PIN", 5, 1},
		{"create-branch", "SPEC_EXTRA_FIELD", 4, 1},
		{"openai-docs", "REF_ESCAPE", 5, 1},
		{"writing-skills", "REF_MISSING", 5, 2},
		{"composition-patterns", "SPEC_NAME", 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(name string, data []byte) {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, data, 0644); err != nil {
					t.Fatal(err)
				}
			}
			if tc.name == "code-review-github" {
				write("commands/_shared/code-review-github/post-inline-review.sh", []byte("# fixture only\n"))
			}
			for _, state := range []string{"red", "green"} {
				t.Run(state, func(t *testing.T) {
					data, err := os.ReadFile(filepath.Join("../../testdata/regressions", tc.name, state+".md"))
					if err != nil {
						t.Fatal(err)
					}
					write("skills/"+tc.name+"/SKILL.md", data)
					wantCode, wantCount := 1, tc.count
					if state == "green" {
						wantCode, wantCount = 0, 0
					}
					want := model.Summary{Skills: 1, Errors: wantCount}
					if tc.rule == "QUALITY_SCRIPT_PIN" {
						want.Errors = 0
						want.Warnings = wantCount
					}
					result := checkFixture(t, root, wantCode, want)
					if len(result.Findings) != wantCount {
						t.Fatal(result.Findings)
					}
					for _, f := range result.Findings {
						if f.ID != tc.rule || f.Path != filepath.Base(root)+"/skills/"+tc.name+"/SKILL.md" || f.Line != tc.line || f.Reason != "" {
							t.Fatal(f)
						}
					}
				})
			}
		})
	}
}

func checkFixture(t *testing.T, root string, wantCode int, want model.Summary) model.Report {
	t.Helper()
	var result model.Report
	for _, format := range []string{"agent", "json"} {
		var out, diag bytes.Buffer
		code := Run([]string{"check", "--format", format, "--fail-on", "warning", root}, &out, &diag)
		var got model.Report
		if code != wantCode || diag.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil || !got.Complete || got.Summary != want {
			t.Fatalf("%s exit %d: %s %s", format, code, &diag, &out)
		}
		if format == "json" {
			result = got
		}
	}
	return result
}
