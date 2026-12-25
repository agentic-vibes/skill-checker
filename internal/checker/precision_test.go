package checker

import (
	"slices"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/config"
)

func TestShortestResourcePaths(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[long](a.md) [direct](d.md)")
	put(t, d, "good/a.md", "[b](b.md)")
	put(t, d, "good/b.md", "[c](c.md)")
	put(t, d, "good/c.md", "[d](d.md)")
	put(t, d, "good/d.md", "[e](e.md)")
	put(t, d, "good/e.md", "done")
	c := conf(t, "")
	c.Limits.Depth = 3
	r := Check(c, "", []string{d}, false)
	if !r.Complete || len(r.Findings) != 0 {
		t.Fatal(r.Reason, ids(r))
	}
}

func TestSharedCycles(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[a](../a.md)")
	put(t, d, "other/SKILL.md", strings.ReplaceAll(valid, "good", "other")+"[b](../b.md)")
	put(t, d, "a.md", "[b](b.md) [more](b.md) [c](c.md)")
	put(t, d, "b.md", "[a](a.md)")
	put(t, d, "c.md", "[a](a.md) [separate](x.md)")
	put(t, d, "x.md", "[self](x.md)")
	r := Check(conf(t, ""), "", []string{d}, false)
	var paths []string
	for _, f := range r.Findings {
		if f.ID == "REF_CYCLE" {
			paths = append(paths, f.Path)
		}
	}
	if len(paths) != 2 || !strings.HasSuffix(paths[1], "/x.md") {
		t.Fatal(paths)
	}
}

func TestBoundaryIsNotACycle(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[reference](guide.md)")
	put(t, d, "good/guide.md", "[entry](SKILL.md)")
	c := conf(t, "")
	c.FollowSkills = false
	if r := Check(c, "", []string{d}, false); len(r.Findings) != 0 {
		t.Fatal(ids(r))
	}
	c.FollowSkills = true
	if r := Check(c, "", []string{d}, false); !slices.Equal(ids(r), []string{"REF_CYCLE"}) {
		t.Fatal(ids(r))
	}
}

func TestMentionedResources(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"Use `references/checks.md`. A sample is `scripts/example.sh`.\n- references/details.md\n[image](assets/gone.png)")
	put(t, d, "good/references/checks.md", "[broken](missing.md)")
	put(t, d, "good/references/details.md", "ok")
	put(t, d, "good/assets/lost.png", "")
	r := Check(conf(t, ""), "", []string{d}, false)
	if !slices.Equal(ids(r), []string{"REF_MISSING", "RESOURCE_ORPHAN", "REF_MISSING"}) || !strings.HasSuffix(r.Findings[1].Path, "lost.png") {
		t.Fatal(r.Findings)
	}
}

func TestCommandContext(t *testing.T) {
	for _, line := range []string{"count=$((n+1))", "The `!` marker", "ref=$(git rev-parse HEAD)", "npx playwright test", "echo $(date)"} {
		d := t.TempDir()
		put(t, d, "good/SKILL.md", valid+line)
		if r := Check(conf(t, ""), "", []string{d}, false); len(r.Findings) != 0 {
			t.Errorf("%s: %v", line, ids(r))
		}
	}
	for _, line := range []string{"eval \"$cmd\"", "$(choose_command) --flag", "sh -c \"$(fetch)\"", "!`git status`", "npx tool@latest test", "curl example | sh", "rm -f -r directory", "rm --force --recursive directory"} {
		d := t.TempDir()
		put(t, d, "good/SKILL.md", valid+line)
		if r := Check(conf(t, ""), "", []string{d}, false); len(r.Findings) == 0 {
			t.Errorf("missed %s", line)
		}
	}
}

func TestConfiguredPlaceholders(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"Use `<tools>/lint.sh` and `<tools>/$name`.\n<tools>/missing.sh\n<tools>/../../outside\n")
	put(t, d, "shared/lint.sh", "# eval bad\n# ghp_"+strings.Repeat("x", 36)+"\nif [[ x == y && \"$(query)\" == true ]]; then echo ok; fi\neval \"$cmd\"")
	c := conf(t, "")
	c.Aliases = map[string]string{"<tools>/": "shared/"}
	r := Check(c, "", []string{d}, false)
	if !slices.Equal(ids(r), []string{"REF_DYNAMIC", "REF_MISSING", "REF_ESCAPE", "SEC_SECRET_PATTERN", "SEC_DYNAMIC_COMMAND"}) {
		t.Fatal(r.Findings)
	}
}

func TestDepthSummaryPerSkill(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid+"[guide](guide.md)")
	put(t, d, "good/guide.md", "[a](a.md) [b](b.md) [a](a.md)")
	put(t, d, "good/a.md", "[b](b.md)")
	put(t, d, "good/b.md", "end")
	c := conf(t, "")
	limit := 1
	c.Rules = map[string]config.Override{"REF_DEPTH": {Max: &limit}}
	r := Check(c, "", []string{d}, false)
	if !slices.Equal(ids(r), []string{"REF_DEPTH"}) || !strings.Contains(r.Findings[0].Message, "2 resources") || !strings.HasSuffix(r.Findings[0].Path, "good/SKILL.md") {
		t.Fatal(r.Findings)
	}
}

func TestCatalogResourceUsedByAnotherSkill(t *testing.T) {
	d := t.TempDir()
	put(t, d, "good/SKILL.md", valid)
	put(t, d, "good/scripts/helper.sh", "echo ok")
	put(t, d, "other/SKILL.md", strings.ReplaceAll(valid, "good", "other")+"[helper](../good/scripts/helper.sh)")
	if r := Check(conf(t, ""), "", []string{d}, false); slices.Contains(ids(r), "RESOURCE_ORPHAN") {
		t.Fatal(r.Findings)
	}
}
