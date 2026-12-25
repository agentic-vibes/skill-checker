package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestUntrustedOutput(t *testing.T) {
	token := "ghp_" + strings.Repeat("x", 36)
	path := "a:b,%\n:::error::\x1b[31m" + token
	r := model.Report{Findings: []model.Finding{
		{Rule: model.Rule{ID: "TEST", Message: token, Severity: "info"}, Line: 2, Column: 3, Path: path},
		{Rule: model.Rule{ID: "TEST"}, Reason: token},
	}, Skills: map[string]model.Metrics{path: {}, Clean(path): {}}}
	for _, format := range []string{"text", "github", "json"} {
		var b strings.Builder
		if e := Write(&b, r, format, true); e != nil {
			t.Fatal(e)
		}
		out := b.String()
		if strings.Contains(out, token) || strings.Contains(out, "::error") || strings.Contains(out, "\x1b") {
			t.Fatal(out)
		}
		if format == "github" && !strings.HasPrefix(out, "::notice file=a%3Ab%2C%25") {
			t.Fatal(out)
		}
		if format == "json" {
			var got model.Report
			if json.Unmarshal([]byte(out), &got) != nil || len(got.Skills) != 2 {
				t.Fatal(out)
			}
		}
	}
}
