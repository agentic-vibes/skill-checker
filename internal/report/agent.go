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
	Category string       `json:"category,omitempty"`
	Source   string       `json:"source,omitempty"`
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

func writeAgent(w io.Writer, r model.Report, verbose bool) error {
	out := agentReport{Complete: r.Complete, Reason: Clean(r.Reason), Summary: r.Summary}
	if len(r.Findings) > 0 {
		out.Columns = []string{"line", "column"}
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
			if verbose {
				g.Category = f.Category
				g.Source = Clean(f.Source)
			}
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
		row := []any{f.Line, f.Column}
		if f.Reason != "" {
			row = append(row, f.Reason)
		}
		files[f.Path] = append(files[f.Path], row)
	}
	// Show blocking findings before lower-priority groups in truncated contexts.
	rank := map[string]int{"error": 0, "warning": 1, "info": 2}
	slices.SortStableFunc(out.Groups, func(a, b agentGroup) int { return rank[a.Severity] - rank[b.Severity] })
	return json.NewEncoder(w).Encode(out)
}
