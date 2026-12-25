package report

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/rules"
)

func Clean(s string) string {
	s = rules.Secret.ReplaceAllString(s, "[REDACTED]")
	s = strings.ReplaceAll(s, "##[", "# #[")
	for strings.Contains(s, "::") {
		s = strings.ReplaceAll(s, "::", ": :")
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return ' '
		}
		return r
	}, s)
}

func property(s string) string {
	return strings.NewReplacer("%", "%25", ":", "%3A", ",", "%2C").Replace(s)
}

func Write(w io.Writer, r model.Report, format string, verbose bool) error {
	if format == "agent" && verbose {
		return writeDetails(w, r)
	}
	r.Findings = slices.Clone(r.Findings)
	for i := range r.Findings {
		f := &r.Findings[i]
		f.Path = Clean(f.Path)
		f.Message = Clean(f.Message)
		f.Reason = Clean(f.Reason)
		f.ID = Clean(f.ID)
	}
	if format == "agent" {
		return writeAgent(w, r)
	}
	safe := map[string]model.Metrics{}
	for _, p := range slices.Sorted(maps.Keys(r.Skills)) {
		key := Clean(p)
		for i := 2; ; i++ {
			if _, ok := safe[key]; !ok {
				break
			}
			key = fmt.Sprintf("%s (%d)", Clean(p), i)
		}
		m := r.Skills[p]
		m.Example = Clean(m.Example)
		safe[key] = m
	}
	r.Skills = safe
	if format == "json" {
		return json.NewEncoder(w).Encode(r)
	}
	var b strings.Builder
	for _, f := range r.Findings {
		loc := f.Path
		if f.Line > 0 {
			loc += fmt.Sprintf(":%d", f.Line)
			if f.Column > 0 {
				loc += fmt.Sprintf(":%d", f.Column)
			}
		}
		msg := f.Message + " " + f.Suggestion
		if verbose {
			msg += " [" + f.Category + " " + f.Status + " " + f.Source + "]"
		}
		if f.Reason != "" {
			fmt.Fprintf(&b, "suppressed %s %s (%s)\n", loc, f.ID, f.Reason)
			continue
		}
		if format == "github" {
			level := f.Severity
			if level == "info" {
				level = "notice"
			}
			fmt.Fprintf(&b, "::%s file=%s,title=%s", level, property(f.Path), property(f.ID))
			if f.Line > 0 {
				fmt.Fprintf(&b, ",line=%d", f.Line)
				if f.Column > 0 {
					fmt.Fprintf(&b, ",col=%d", f.Column)
				}
			}
			fmt.Fprintf(&b, "::%s\n", strings.ReplaceAll(msg, "%", "%25"))
		} else {
			fmt.Fprintf(&b, "%s %s %s %s\n", loc, f.Severity, f.ID, msg)
		}
	}
	if !r.Complete {
		fmt.Fprintln(&b, "Incomplete:", r.Reason)
	}
	a, m := r.Summary, r.Metrics
	fmt.Fprintf(&b, "%d skills, %d errors, %d warnings, %d info, %d suppressed | estimated tokens: %d metadata, %d body, %d resources, %d total\n", a.Skills, a.Errors, a.Warnings, a.Info, a.Suppressed, m.Metadata, m.Body, m.Resources, m.Total)
	_, e := io.WriteString(w, b.String())
	return e
}
