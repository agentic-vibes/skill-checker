package checker

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/config"
)

func TestSuppressionIdentity(t *testing.T) {
	d := t.TempDir()
	body := valid + "[generated](generated.md) [broken](broken.md)"
	p := put(t, d, "good/SKILL.md", body)
	policy := put(t, d, "policy.yaml", "version: 1\n")
	c := conf(t, "")
	findings := Check(c, policy, []string{p}, false).Findings
	if len(findings) != 2 || findings[0].Fingerprint == findings[1].Fingerprint {
		t.Fatal(findings)
	}
	entry := fmt.Sprintf("  - {id: REF_MISSING, path: good/SKILL.md, line: 6, reason: Generated, fingerprint: %s}\n", findings[1].Fingerprint)
	for _, bad := range []string{entry + entry, strings.Replace(entry, findings[1].Fingerprint, "invalid", 1), "  - {id: REF_MISSING, path: good/SKILL.md, line: 6, reason: Legacy}"} {
		put(t, d, "policy.yaml", "version: 1\nsuppress:\n"+bad)
		if _, err := config.Load(policy, "", ""); err != config.ErrFingerprint {
			t.Fatal(err)
		}
	}
	put(t, d, "policy.yaml", "version: 1\nsuppress:\n"+entry)
	c, err := config.Load(policy, "", "")
	if err != nil {
		t.Fatal(err)
	}
	put(t, d, "good/SKILL.md", strings.ReplaceAll(body, "\n", "\r\n"))
	r := Check(c, policy, []string{p}, false)
	if !r.Complete || r.Summary.Errors != 1 || r.Summary.Suppressed != 1 || r.Findings[0].Reason != "" || r.Findings[1].Reason != "Generated" {
		t.Fatal(r)
	}
	put(t, d, "good/SKILL.md", strings.Replace(body, "generated.md", "replacement.md", 1))
	if r := Check(c, policy, []string{p}, false); r.Summary.Errors != 2 || r.Summary.Suppressed != 0 {
		t.Fatal(r)
	}
}

func TestSharedDepth(t *testing.T) {
	d := t.TempDir()
	for _, name := range []string{"good", "other"} {
		put(t, d, name+"/SKILL.md", strings.Replace(strings.Replace(valid, "good", name, 1), "database", name, 1)+"[a](../a.md)")
	}
	put(t, d, "a.md", "[b](b.md) [script](tool.py)")
	put(t, d, "b.md", "done")
	put(t, d, "tool.py", "import helper")
	put(t, d, "helper.py", "import tool")
	c := conf(t, "")
	limit := 1
	c.Rules = map[string]config.Override{"REF_DEPTH": {Max: &limit}}
	r := Check(c, "", []string{d}, false)
	if !r.Complete || len(r.Skills) != 2 || !slices.Equal(ids(r), []string{"REF_DEPTH"}) || !strings.Contains(r.Findings[0].Message, "2 skills") {
		t.Fatal(r)
	}
	for _, m := range r.Skills {
		if m.DeepResources != 1 || m.Deepest != 2 || !strings.HasSuffix(m.Example, "/b.md") {
			t.Fatal(m)
		}
	}
	c.Limits.Depth = 2
	if Check(c, "", []string{d}, false).Complete {
		t.Error("import chain bypassed depth limit")
	}
}

func TestSiblingScripts(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[run](scripts/run.py) [node](scripts/run.js) [php](scripts/run.php) [shell](scripts/run.sh)")
	for file, body := range map[string]string{
		"run.py":    "from helper import run\nimport external\n# import unused",
		"helper.py": "import run",
		"run.js":    "import {x} from './helper.js';\nconst y = require('./other.js')",
		"helper.js": "", "other.js": "",
		"run.php":    "require_once __DIR__ . '/helper.php';",
		"helper.php": "",
		"run.sh": `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/helper.sh"
source "$UNKNOWN/unused.sh"`,
		"helper.sh": "eval \"$cmd\"",
		"unused.sh": "", "unused.py": "",
	} {
		put(t, d, "good/scripts/"+file, body)
	}
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || !slices.Equal(ids(r), []string{"SEC_DYNAMIC_COMMAND", "RESOURCE_ORPHAN", "RESOURCE_ORPHAN"}) || !strings.HasSuffix(r.Findings[1].Path, "unused.py") || !strings.HasSuffix(r.Findings[2].Path, "unused.sh") {
		t.Fatal(r)
	}
}

func TestCleanupBoundaries(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[shell](cleanup.sh)\nNever run `git reset --hard`. Then run `rm -rf /other`.")
	put(t, d, "good/cleanup.sh", `tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
tmp=$(mktemp -d)
trap 'rm -rf "$other"' EXIT
tmp=$(mktemp -d)
tmp=$other
trap 'rm -rf "$tmp"' EXIT
tmp=$(mktemp -d)
trap 'rm -rf "$tmp" "$other"' EXIT
rm -rf "$tmp"`)
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || r.Summary.Warnings != 5 || r.Summary.Info != 1 {
		t.Fatal(r)
	}
}

func TestURLPlaceholder(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[Title](URL) [file](URL.md)")
	check := func() []string { return ids(Check(conf(t, ""), "", []string{d}, false)) }
	if got := check(); !slices.Equal(got, []string{"REF_DYNAMIC", "REF_MISSING"}) {
		t.Fatal(got)
	}
	put(t, d, "good/URL", "content")
	if got := check(); !slices.Equal(got, []string{"REF_MISSING"}) {
		t.Fatal(got)
	}
}
