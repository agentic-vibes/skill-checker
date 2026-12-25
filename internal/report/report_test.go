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
	for _, format := range []string{"agent", "text", "github", "json"} {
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

func TestAgentLocations(t *testing.T) {
	rule := model.Rule{ID: "REF_MISSING", Severity: "error", Message: "Missing first.md", Suggestion: "Fix path", Source: "https://example.com", Category: "references"}
	r := model.Report{Complete: true, Summary: model.Summary{Errors: 2, Suppressed: 1}, Findings: []model.Finding{
		{Rule: rule, Status: "checked", Path: "x.md", Line: 7, Column: 3},
		{Rule: rule, Status: "checked", Path: "x.md", Line: 9, Reason: "generated"},
		{Rule: rule, Status: "checked", Path: "x.md", Line: 7, Column: 3},
	}}
	r.Findings[2].Message = "Missing second.md"
	for _, verbose := range []bool{false, true} {
		var b strings.Builder
		if err := Write(&b, r, "agent", verbose); err != nil {
			t.Fatal(err)
		}
		var got agentReport
		if err := json.Unmarshal([]byte(b.String()), &got); err != nil || len(got.Groups) != 1 || len(got.Groups[0].Matches) != 2 || got.Groups[0].Matches[0].Message == got.Groups[0].Matches[1].Message || got.Summary != r.Summary {
			t.Fatal(b.String())
		}
		g := got.Groups[0]
		rows := g.Matches[0].Files["x.md"]
		if len(rows) != 2 || len(rows[0]) != 2 || rows[0][0] != float64(7) || rows[0][1] != float64(3) || len(rows[1]) != 3 || rows[1][2] != "generated" || g.Fix != rule.Suggestion || (g.Source != "") != verbose {
			t.Fatal(b.String())
		}
	}
}

func TestAgentCleanReport(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, model.Report{Complete: true}, "agent", false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "groups") || strings.Contains(b.String(), "columns") || !json.Valid([]byte(b.String())) {
		t.Fatal(b.String())
	}
}
