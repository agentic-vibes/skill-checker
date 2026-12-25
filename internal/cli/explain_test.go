package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func invoke(t *testing.T, want int, args ...string) []byte {
	t.Helper()
	var out, diag bytes.Buffer
	if code := Run(args, &out, &diag); code != want || (code == 2) != (diag.Len() != 0) {
		t.Fatalf("%v: exit %d %s %s", args, code, &out, &diag)
	}
	return out.Bytes()
}

func fixtureFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestExplainAndRepair(t *testing.T) {
	red, err := os.ReadFile("../../testdata/regressions/code-review-github/red.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	const file = "skills/code-review-github/SKILL.md"
	const target = "scripts/post-inline-review.sh"
	const candidate = "commands/_shared/code-review-github/post-inline-review.sh"
	const testFile = "tests/Installer/InlineReviewCommentsTest.php"
	fixtureFile(t, file, string(red))
	fixtureFile(t, candidate, "# inert")
	fixtureFile(t, testFile, file+"\n"+target+"\n")
	fixtureFile(t, ".env.local/post-inline-review.sh", "")
	fixtureFile(t, "excluded/post-inline-review.sh", "")
	fixtureFile(t, "policy.yaml", "version: 1\nreference-aliases: {'<commands>/': commands/}\nexclude: ['excluded']\n")
	// An explicit catalog alone must not search parent directories.
	var local struct{ Findings []model.Advice }
	if json.Unmarshal(invoke(t, 1, "check", "--verbose", "skills"), &local) != nil || len(local.Findings) != 1 || len(local.Findings[0].Candidates) != 0 || len(local.Findings[0].RelatedTests) != 0 {
		t.Fatal(local)
	}

	var full struct{ Findings []json.RawMessage }
	if err := json.Unmarshal(invoke(t, 1, "check", "--config", "policy.yaml", "--verbose", "skills"), &full); err != nil || len(full.Findings) != 1 {
		t.Fatal(err, full)
	}
	var f struct {
		model.Advice
		Rule, File, Fingerprint string
		Line                    int
	}
	if err := json.Unmarshal(full.Findings[0], &f); err != nil {
		t.Fatal(err)
	}
	if f.Rule != "REF_MISSING" || f.File != file || f.Line != 5 || len(f.Fingerprint) != 64 || f.Actual != target || f.Confidence != "high" || f.Expected == "" || !strings.Contains(f.Verification, "tests") || !strings.Contains(f.Fix, "<commands>/_shared") || !slices.Equal(f.Candidates, []string{candidate}) || !slices.Equal(f.RelatedTests, []string{testFile + ":2"}) {
		t.Fatal(f)
	}
	compact := invoke(t, 1, "check", "--config", "policy.yaml", "skills")
	if !bytes.Contains(compact, []byte(f.Fingerprint[:8])) || bytes.Contains(compact, []byte(f.Fingerprint)) {
		t.Fatal(string(compact))
	}
	for _, fp := range []string{f.Fingerprint, f.Fingerprint[:8]} {
		got := invoke(t, 0, "explain", "--config", "policy.yaml", fp, "skills")
		if !bytes.Equal(bytes.TrimSpace(got), full.Findings[0]) {
			t.Fatal(string(got))
		}
	}
	for _, fp := range []string{"", "nope", "1234567", strings.Repeat("a", 65), "deadbeef"} {
		if out := invoke(t, 2, "explain", "--config", "policy.yaml", fp, "skills"); len(out) != 0 {
			t.Fatal(string(out))
		}
	}
	// Recheck the suggested path and reject the stale fingerprint.
	fixtureFile(t, file, strings.Replace(string(red), target, "<commands>/_shared/code-review-github/post-inline-review.sh", 1))
	invoke(t, 0, "check", "--config", "policy.yaml", "skills")
	invoke(t, 2, "explain", "--config", "policy.yaml", f.Fingerprint, "skills")
}

func TestExplainCurrentDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	fixtureFile(t, "sample/SKILL.md", "---\nname: other\ndescription: Check local links.\n---\nRead the guide.")
	var r model.Report
	if err := json.Unmarshal(invoke(t, 1, "check", "--format", "json", "."), &r); err != nil || len(r.Findings) != 1 {
		t.Fatal(err, r)
	}
	got := invoke(t, 0, "explain", r.Findings[0].Fingerprint)
	var a model.Advice
	if json.Unmarshal(got, &a) != nil || a.Actual != "other" || !strings.Contains(a.Expected, "sample") {
		t.Fatal(string(got))
	}
	invoke(t, 2, "explain", r.Findings[0].Fingerprint, "absent")
}

func TestEvidenceBoundaries(t *testing.T) {
	t.Chdir(t.TempDir())
	fixtureFile(t, "policy.yaml", "version: 1\n")
	fixtureFile(t, "skills/sample/SKILL.md", "---\nname: sample\ndescription: Review a script.\n---\n[script](missing/run.sh)")
	for _, name := range []string{"z", "a", "b", "c", "d", "e"} {
		fixtureFile(t, name+"/run.sh", "")
	}
	fixtureFile(t, "tests/test_script.py", "'missing/run.sh'\n")
	var r struct{ Findings []model.Advice }
	out := invoke(t, 1, "check", "--config", "policy.yaml", "--verbose", "skills")
	if json.Unmarshal(out, &r) != nil || len(r.Findings) != 1 || r.Findings[0].Confidence != "low" || !slices.Equal(r.Findings[0].Candidates, []string{"a/run.sh", "b/run.sh", "c/run.sh", "d/run.sh", "e/run.sh"}) {
		t.Fatal(string(out))
	}
	fixtureFile(t, "policy.yaml", "version: 1\nlimits: {files: 5}\n")
	invoke(t, 1, "check", "--config", "policy.yaml", "skills")
	if !bytes.Contains(invoke(t, 2, "check", "--verbose", "--config", "policy.yaml", "skills"), []byte(`"complete":false`)) {
		t.Fatal("evidence search bypassed file limit")
	}
}

func TestMalformedEntryPoints(t *testing.T) {
	t.Chdir(t.TempDir())
	fixtureFile(t, "bad/scripts/run.py", "")
	out := invoke(t, 2, "check", "bad")
	if !bytes.Contains(out, []byte("LAYOUT_ENTRY")) {
		t.Fatal(string(out))
	}
	fixtureFile(t, "good/SKILL.md", "---\nname: good\ndescription: Check the script.\n---\nReview it.")
	fixtureFile(t, "bad/SKILL.md/not-a-file", "")
	out = invoke(t, 1, "check", ".")
	if !bytes.Contains(out, []byte("SKILL.md is a directory.")) {
		t.Fatal(string(out))
	}
}
