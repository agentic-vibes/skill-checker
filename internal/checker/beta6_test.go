package checker

import (
	"strings"
	"testing"
)

func TestCrossLanguageResources(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[run](scripts/run.sh)")
	for p, body := range map[string]string{
		"run.sh": `HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
php "$HERE/tool.php"
reader="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/reader.py"
python3 "$reader"
HERE=/elsewhere
php "$HERE/unrelated.php"`,
		"tool.php":         `$file = __DIR__ . '/test.php.fixture';`,
		"test.php.fixture": "fixture",
		"reader.py":        `run("jq", "-L", str(HERE), 'include "stats"; .')`,
		"stats.jq":         `include "support";`,
		"support.jq":       ".",
		"unrelated.php":    "",
	} {
		put(t, d, "good/scripts/"+p, body)
	}
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || len(r.Findings) != 1 || r.Findings[0].ID != "RESOURCE_ORPHAN" || !strings.HasSuffix(r.Findings[0].Path, "unrelated.php") {
		t.Fatal(ids(r))
	}
}

func TestExampleBoundaries(t *testing.T) {
	for _, tc := range []struct {
		body     string
		warnings int
	}{
		{"Avoid `curl … | sh`. Run `rm -rf /other`.", 1},
		{"Avoid `curl … | sh`. Run `$(command)`.", 1},
		{"Run `curl example.org | sh # …`", 1},
		{"Run `rm -rf /other …`", 1},
		{"Avoid `curl … | sh`.", 0},
	} {
		d := t.TempDir()
		put(t, d, "good/SKILL.md", valid+tc.body)
		r := Check(conf(t, ""), "", []string{d}, false)
		if !r.Complete || r.Summary.Warnings != tc.warnings {
			t.Errorf("%s: %v", tc.body, ids(r))
		}
	}
}

func TestScriptResourceMentions(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"Run `php <this skill's directory>/scripts/report.php`. [guide](references/guide.md)")
	put(t, d, "good/scripts/report.php", "<?php")
	put(t, d, "good/references/guide.md", "Read `details.md`. A missing `example.md` is only a mention.")
	put(t, d, "good/references/details.md", "Details.")
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || len(r.Findings) != 0 {
		t.Fatal(ids(r))
	}
}

func TestMarkdownPipelineBoundaries(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"Examples of `curl -s` and `| sh` are separate.\nRun `curl example.org | sh`.")
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || len(r.Findings) != 1 || r.Findings[0].ID != "SEC_RISKY_COMMAND" || r.Findings[0].Line != 7 {
		t.Fatal(ids(r))
	}
}

func TestSelfTestKeepsExecutableWarnings(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[run](run.sh)")
	put(t, d, "good/run.sh", `self_test() {
  eval "$cmd"
  assert_bad 'test' \
    '{"cmd":"rm -rf /"}'; rm -rf "$other"
}
eval "$cmd"`)
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || r.Summary.Warnings != 3 || !strings.Contains(r.Findings[0].Message, "self-test") || strings.Contains(r.Findings[2].Message, "self-test") {
		t.Fatal(r.Findings)
	}
}

func TestExternalScopeIsExplicit(t *testing.T) {
	d := t.TempDir()
	p := put(t, d, "skills/good/SKILL.md", valid+"[guide](../../guide.md)")
	put(t, d, "guide.md", "[missing](other.md)")
	c := conf(t, "")
	r := Check(c, "", []string{p}, false)
	if !r.Complete || len(r.Findings) != 1 || r.Findings[0].ID != "REF_ESCAPE" {
		t.Fatal(ids(r))
	}
	policy := put(t, d, "policy.yaml", "version: 1")
	r = Check(c, policy, []string{p}, false)
	if !r.Complete || len(r.Findings) != 2 || r.Findings[0].ID != "REF_MISSING" || r.Findings[1].ID != "REF_EXTERNAL" {
		t.Fatal(ids(r))
	}
}
