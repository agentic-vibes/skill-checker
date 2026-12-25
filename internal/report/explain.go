package report

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

type explanation struct {
	Rule        string `json:"rule"`
	Severity    string `json:"severity"`
	Status      string `json:"status"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Fingerprint string `json:"fingerprint"`
	Suppression string `json:"suppressionReason,omitempty"`
	model.Advice
	Category string `json:"category"`
	Source   string `json:"source"`
}

func cleanList(values []string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = Clean(v)
	}
	return out
}

func describe(f model.Finding) explanation {
	a := model.Advice{Actual: f.Message, Expected: f.Suggestion, Fix: f.Suggestion, Confidence: "medium"}
	if f.Advice != nil {
		a = *f.Advice
	}
	a.Actual = Clean(a.Actual)
	a.Expected = Clean(a.Expected)
	a.Fix = Clean(a.Fix)
	a.Candidates = cleanList(a.Candidates)
	a.RelatedTests = cleanList(a.RelatedTests)
	return explanation{Rule: Clean(f.ID), Severity: f.Severity, Status: f.Status, File: Clean(f.Path), Line: f.Line, Column: f.Column, Fingerprint: f.Fingerprint, Suppression: Clean(f.Reason), Advice: a, Category: f.Category, Source: Clean(f.Source)}
}

func writeDetails(w io.Writer, r model.Report) error {
	out := struct {
		Complete bool          `json:"complete"`
		Reason   string        `json:"reason,omitempty"`
		Summary  model.Summary `json:"summary"`
		Findings []explanation `json:"findings"`
	}{r.Complete, Clean(r.Reason), r.Summary, make([]explanation, 0, len(r.Findings))}
	for _, f := range r.Findings {
		out.Findings = append(out.Findings, describe(f))
	}
	slices.SortStableFunc(out.Findings, func(a, b explanation) int { return severityRank[a.Severity] - severityRank[b.Severity] })
	return json.NewEncoder(w).Encode(out)
}

func Explain(w io.Writer, r model.Report, prefix string) error {
	if !r.Complete {
		return errors.New("incomplete scan: " + Clean(r.Reason))
	}
	var match *model.Finding
	for i := range r.Findings {
		if strings.HasPrefix(r.Findings[i].Fingerprint, prefix) {
			if match != nil {
				return errors.New("ambiguous fingerprint. Use the full fingerprint from check --verbose")
			}
			match = &r.Findings[i]
		}
	}
	if match == nil {
		return errors.New("finding not found. Repeat check with the same paths, profile and config")
	}
	if err := json.NewEncoder(w).Encode(describe(*match)); err != nil {
		return errors.New("cannot write explanation")
	}
	return nil
}
