package report

import (
	"encoding/json"
	"io"
	"slices"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

// Group identical diagnostics, including their detail. Two missing targets at
// the same position must never collapse into a single finding.
type agentGroup struct {
	Rule     string       `json:"rule"`
	Severity string       `json:"severity"`
	Status   string       `json:"status"`
	Matches  []agentMatch `json:"matches"`
	Fix      string       `json:"fix"`
}

type agentMatch struct {
	Message string             `json:"message"`
	Files   map[string][][]any `json:"files"`
}

type agentReport struct {
	Complete bool          `json:"complete"`
	Reason   string        `json:"reason,omitempty"`
	Summary  model.Summary `json:"summary"`
	Columns  []string      `json:"columns,omitempty"`
	Groups   []agentGroup  `json:"groups,omitempty"`
}

var severityRank = map[string]int{"error": 0, "warning": 1, "info": 2}

func shortID(fp string) string { return fp[:min(len(fp), 8)] }

func writeAgent(w io.Writer, r model.Report) error {
	counts := map[string]int{}
	for _, f := range r.Findings {
		counts[shortID(f.Fingerprint)]++
	}
	out := agentReport{Complete: r.Complete, Reason: Clean(r.Reason), Summary: r.Summary}
	if len(r.Findings) > 0 {
		out.Columns = []string{"line", "column", "fingerprint"}
		if r.Summary.Suppressed > 0 {
			out.Columns = append(out.Columns, "suppressionReason?")
		}
	}
	// Keep input order for ties. Never iterate over the lookup maps.
	type key struct{ id, status string }
	type groupIndex struct {
		group    int
		messages map[string]int
	}
	indices := map[key]groupIndex{}
	for _, f := range r.Findings {
		k := key{f.ID, f.Status}
		idx, ok := indices[k]
		if !ok {
			idx = groupIndex{len(out.Groups), map[string]int{}}
			indices[k] = idx
			g := agentGroup{Rule: f.ID, Severity: f.Severity, Status: f.Status, Fix: Clean(f.Suggestion)}
			out.Groups = append(out.Groups, g)
		}
		group := &out.Groups[idx.group]
		i, ok := idx.messages[f.Message]
		if !ok {
			i = len(group.Matches)
			idx.messages[f.Message] = i
			group.Matches = append(group.Matches, agentMatch{Message: f.Message, Files: map[string][][]any{}})
		}
		files := group.Matches[i].Files
		id := shortID(f.Fingerprint)
		if counts[id] > 1 {
			id = f.Fingerprint
		}
		row := []any{f.Line, f.Column, id}
		if f.Reason != "" {
			row = append(row, f.Reason)
		}
		files[f.Path] = append(files[f.Path], row)
	}
	// Show blocking findings before lower-priority groups in truncated contexts.

	slices.SortStableFunc(out.Groups, func(a, b agentGroup) int { return severityRank[a.Severity] - severityRank[b.Severity] })
	return json.NewEncoder(w).Encode(out)
}
