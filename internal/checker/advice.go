package checker

import (
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
)

func advice(c config.Config, f model.Finding, target, detail string) *model.Advice {
	a := &model.Advice{
		Actual: f.Message, Expected: f.Suggestion, Fix: f.Suggestion,
		Confidence: "medium", Candidates: []string{}, RelatedTests: []string{},
		Verification: "Repeat the same check and confirm the finding is resolved without new findings.",
	}
	if f.Category == "spec" || f.Category == "project" {
		a.Confidence = "high"
	}
	switch f.ID {
	case "REF_MISSING":
		raw, _, _ := strings.Cut(target, "#")
		a.Actual = raw
		a.Expected = "An existing local resource inside the scan root."
		a.Fix = "Correct the reference or supply the missing resource. Check whether it is generated."
	case "REF_EXTERNAL":
		a.Actual = detail
		a.Expected = "The shared resource must remain available when the skill is installed."
		a.Confidence = "high"
	case "REF_ESCAPE":
		a.Expected = "A regular file inside the authorized root, without symbolic links."
		a.Fix = "Check the link base. Use a project-relative file or an explicit web URL for a remote page."
	case "REF_DYNAMIC", "RESOURCE_ORPHAN":
		a.Confidence = "low"
		a.Expected = "A statically verifiable local reference."
	case "REF_DEPTH":
		a.Expected = fmt.Sprintf("Markdown reachable in at most %d links.", c.Max(f.ID, 3))
	case "REF_CYCLE":
		a.Expected = "No circular document references."
	case "QUALITY_BODY_LINES", "QUALITY_BODY_TOKENS":
		limit, unit := 500, "lines"
		if f.ID == "QUALITY_BODY_TOKENS" {
			limit, unit = 5000, "estimated tokens"
		}
		a.Actual = detail
		a.Expected = fmt.Sprintf("Fewer than %d %s.", c.Max(f.ID, limit), unit)
		a.Confidence = "high"
	case "SPEC_DESCRIPTION":
		a.Expected = "Nonblank text of at most 1024 Unicode characters."
	case "SPEC_EXTRA_FIELD":
		a.Actual = detail
		a.Expected = "A supported frontmatter field for profile " + c.Profile + "."
	case "SPEC_FILE", "LAYOUT_ENTRY":
		a.Expected = "A regular file named SKILL.md at the skill root."
	case "LAYOUT_NESTED":
		a.Expected = "Independent skill directories with no enclosing skill."
		a.Confidence = "high"
	case "LAYOUT_RESOURCE":
		a.Expected = "A directory named " + strings.ToLower(path.Base(f.Path)) + "/."
		a.Confidence = "high"
	case "QUALITY_SCRIPT_PIN":
		a.Expected = "Pinned dependencies and noninteractive steps."
	case "SEC_LOCK_RECLAIM":
		a.Expected = "A live holder retains exclusive access even when acquisition is delayed."
		a.Verification = "Test two writers with the first paused beyond the retry threshold. Confirm the second cannot enter while the first holds the lock."
	case "SEC_RISKY_COMMAND":
		a.Expected = "Explicitly scoped destructive operations and reviewed code before execution."
	case "SEC_DYNAMIC_COMMAND":
		a.Expected = "A known command with reviewed arguments."
	case "SEC_PRIVILEGE":
		a.Expected = "The minimum privileges needed for this operation."
	case "SEC_SECRET_PATTERN":
		a.Expected = "No embedded credentials."
		a.Verification = "Verify removal without printing credentials. Review rotation separately."
	case "SEC_TEST_DATA", "SEC_TEMP_CLEANUP", "SEC_COMMAND_EXAMPLE", "CLAUDE_EXTENSION":
		a.Verification = "Review the context before changing an intentional construct."
	}
	return a
}

// Include structural evidence without echoing free-form descriptions or script text.
func (s *scan) metadataEvidence(d parser.Document, start int, dir string) {
	fields := parser.Fields(d.Meta)
	for _, f := range s.r.Findings[start:] {
		a := f.Advice
		if a == nil {
			continue
		}
		switch f.ID {
		case "SPEC_NAME":
			a.Expected = "A valid skill name matching " + dir + "."
			a.Actual = "Missing name."
			if n := fields["name"]; n != nil {
				a.Actual = "Invalid name or type."
				if n.Tag == "!!str" && n.Value != "" && len(n.Value) <= 128 {
					a.Actual = n.Value
				}
			}
		case "SPEC_DESCRIPTION":
			a.Actual = "Missing or non-text description."
			if n := fields["description"]; n != nil && n.Tag == "!!str" {
				a.Actual = fmt.Sprintf("Description length: %d characters.", utf8.RuneCountInString(n.Value))
			}
		}
	}
}

func baseName(raw string) string {
	decoded, _ := url.PathUnescape(raw)
	return path.Base(strings.ReplaceAll(decoded, `\`, "/"))
}

// Prefer a configured project alias. Otherwise suggest a relative Markdown
// link, which has a defined base even when a script's runtime directory varies.
func (s *scan) reference(from, to string) string {
	for _, alias := range s.aliases {
		prefix := filepath.ToSlash(filepath.Clean(s.c.Aliases[alias])) + "/"
		if suffix, ok := strings.CutPrefix(to, prefix); ok {
			return alias + suffix
		}
	}
	rel, err := filepath.Rel(filepath.Dir(filepath.FromSlash(from)), filepath.FromSlash(to))
	if err != nil {
		return to
	}
	return filepath.ToSlash(rel)
}

func (s *scan) enrich(findings []model.Finding) {
	idx := newEvidenceIndex()
	for _, f := range findings {
		if f.Advice == nil {
			continue
		}
		idx.tests[f.Path] = nil
		if f.ID == "REF_MISSING" {
			raw := f.Advice.Actual
			idx.files[baseName(raw)] = nil
			idx.tests[raw] = nil
		}
	}
	if len(idx.tests) == 0 {
		return
	}
	if err := idx.walk(s.tree, ".", 0, s.path); err != nil {
		s.fail("Cannot complete local evidence search within scan limits.")
		return
	}
	for _, f := range findings {
		a := f.Advice
		if a == nil {
			continue
		}
		a.RelatedTests = append(a.RelatedTests, idx.tests[f.Path]...)
		if f.ID == "REF_MISSING" {
			a.Candidates = append(a.Candidates, idx.files[baseName(a.Actual)]...)
			if direct := idx.tests[a.Actual]; len(direct) > 0 {
				a.RelatedTests = direct
			}
			switch len(a.Candidates) {
			case 0:
			case 1:
				a.Fix = fmt.Sprintf("Verify the candidate and update the reference. Suggested Markdown target: %q.", s.reference(f.Path, a.Candidates[0]))
				if len(idx.tests[a.Actual]) > 0 {
					a.Confidence = "high"
				}
			default:
				a.Fix = "Compare the matching filenames and verify the intended resource before updating the reference."
				a.Confidence = "low"
			}
		}
		if len(a.RelatedTests) > 0 {
			a.Verification += " Review and run the related tests."
		}
	}
}
