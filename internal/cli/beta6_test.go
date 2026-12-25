package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestBeta6Diagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, body, script, rule string
		line, exit               int
	}{
		{"return cleanup", "", "tmp=$(mktemp -d) || return 1\ntrap 'rm -rf -- \"$tmp\"' RETURN", "SEC_TEMP_CLEANUP", 2, 0},
		{"multiple targets", "", "tmp=$(mktemp -d)\ntrap 'rm -rf \"$tmp\" /other' RETURN", "SEC_RISKY_COMMAND", 2, 1},
		{"literal test data", "", "assert_rejected 'bad input' \\\n  '{\"cmd\":\"rm -rf /\"}' 3 invalid true", "SEC_TEST_DATA", 2, 0},
		{"execution", "", "sh -c 'rm -rf /other'", "SEC_RISKY_COMMAND", 1, 1},
		{"security example", "Avoid `curl … | sh` in installers.", "", "SEC_COMMAND_EXAMPLE", 5, 0},
		{"real pipeline", "Run `curl example.org | sh`.", "", "SEC_RISKY_COMMAND", 5, 1},
		{"existing sibling", "[file](../../shared.md)", "", "REF_EXTERNAL", 5, 0},
		{"missing sibling", "[file](../../absent.md)", "", "REF_MISSING", 5, 1},
		{"denied", "[file](../../../shared.md)", "", "REF_ESCAPE", 5, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(path, data string) string {
				p := filepath.Join(root, path)
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(data), 0644); err != nil {
					t.Fatal(err)
				}
				return p
			}
			policy := write("policy.yaml", "version: 1\n")
			write("shared.md", "Shared guide.")
			body := tc.body
			if tc.script != "" {
				body = "[run](run.sh)"
				write("skills/demo/run.sh", tc.script)
			}
			write("skills/demo/SKILL.md", "---\nname: demo\ndescription: Check a sample deployment.\n---\n"+body)
			var out, diag bytes.Buffer
			code := Run([]string{"check", "--config", policy, "--fail-on", "warning", "--format", "json", filepath.Join(root, "skills")}, &out, &diag)
			var got model.Report
			if code != tc.exit || diag.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil || !got.Complete || len(got.Findings) != 1 || got.Findings[0].ID != tc.rule || got.Findings[0].Line != tc.line {
				t.Fatalf("exit %d: %s %s", code, &diag, &out)
			}
		})
	}
}
