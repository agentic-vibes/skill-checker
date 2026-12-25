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

func TestPopularSkillDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, body, guide, rule string
		line                    int
	}{
		{"code label", "[`guide`](missing.md)", "", "REF_MISSING", 5},
		{"bold label", "Intro\n[**guide**](missing.md)", "", "REF_MISSING", 6},
		{"local command", "[guide](notes/guide.md)", "./scripts/check.sh", "", 0},
		{"missing command", "[guide](notes/guide.md)", "./scripts/absent.sh", "REF_MISSING", 1},
		{"script argument", "[tool](example.py)", "", "", 0},
		{"eval subcommand", "Use `eval run` to compare scores.\n--name my-ft-eval \\", "", "", 0},
		{"eval substitution", "eval $(tool env)", "", "SEC_DYNAMIC_COMMAND", 5},
		{"eval prose", "Compare eval results and run `tool eval grade`.", "", "", 0},
		{"eval execution", "Compare eval results. Then run `eval \"$cmd\"`.", "", "SEC_DYNAMIC_COMMAND", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(path, body string) {
				p := filepath.Join(root, "demo", path)
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			write("SKILL.md", "---\nname: demo\ndescription: Check documentation when reviewing examples.\n---\n"+tc.body)
			if tc.guide != "" {
				write("notes/guide.md", tc.guide)
			}
			if tc.name == "script argument" {
				write("example.py", "--name my-ft-eval \\")
			}
			if tc.name == "local command" {
				write("notes/scripts/check.sh", "echo ok")
			}
			want := model.Summary{Skills: 1}
			switch tc.rule {
			case "REF_MISSING":
				want.Errors = 1
			case "SEC_DYNAMIC_COMMAND":
				want.Warnings = 1
			}
			result := checkFixture(t, root, want.Errors+want.Warnings, want)
			if tc.rule != "" {
				f := result.Findings[0]
				if f.ID != tc.rule || f.Line != tc.line || (tc.name == "eval execution" && f.Column != 33) {
					t.Fatal(f)
				}
			}
		})
	}
}

func TestMetadataDiagnosticLocation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value  string
		errors int
	}{
		{"\n    tools: [example]", 1},
		{" 123", 1},
		{" \"123\"", 0},
	} {
		body := "---\nname: demo\ndescription: Check documentation when reviewing examples.\nmetadata:\n  author: Example\n  requires:" + tc.value + "\n---\nCheck the sample."
		if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		result := checkFixture(t, root, tc.errors, model.Summary{Skills: 1, Errors: tc.errors})
		if tc.errors == 1 {
			f := result.Findings[0]
			if f.ID != "SPEC_METADATA" || f.Line != 6 || f.Column != 3 {
				t.Errorf("%q: %v", tc.value, f)
			}
		}
	}
}
