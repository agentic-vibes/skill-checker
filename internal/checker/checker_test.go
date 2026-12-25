package checker

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/rules"
)

const header = "---\nname: good\ndescription: Check database migrations before rollout.\n"
const valid = header + "---\nReview the migration.\n"

func put(t testing.TB, dir, path, data string) string {
	t.Helper()
	p := filepath.Join(dir, path)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(data), 0644); e != nil {
		t.Fatal(e)
	}
	return p
}

func conf(t testing.TB, profile string) config.Config {
	c, e := config.Load("", profile, "")
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func ids(r model.Report) []string {
	var a []string
	for _, f := range r.Findings {
		a = append(a, f.ID)
	}
	return a
}

func TestRuleCatalog(t *testing.T) {
	visited := map[string]bool{}
	for _, profile := range []string{"standard", "claude-code", "codex"} {
		root := t.TempDir()
		put(t, root, "good/SKILL.md", valid+"![icon](assets/icon.png)")
		put(t, root, "good/agents/openai.yaml", "interface: {icon_small: ./assets/icon.png}\npolicy: {allow_implicit_invocation: false}\ndependencies: {tools: [{type: mcp, value: example}]}")
		put(t, root, "good/assets/icon.png", "image")
		c := conf(t, profile)
		if r := Check(c, "", []string{root}, false); !r.Complete || len(r.Findings) != 0 {
			t.Fatal(r)
		}
	}
	for _, tc := range []struct{ id, content string }{
		{"SPEC_FILE", valid},
		{"SPEC_FRONTMATTER", "---\nname: good"},
		{"SPEC_NAME", strings.Replace(valid, "good", "Bad", 1)},
		{"SPEC_DESCRIPTION", "---\nname: good\n---\nbody"},
		{"SPEC_LICENSE", header + "license: true\n---\nbody"},
		{"SPEC_COMPATIBILITY", header + "compatibility: ''\n---\nbody"},
		{"SPEC_METADATA", header + "metadata: {x: 2}\n---\nbody"},
		{"SPEC_ALLOWED_TOOLS", header + "allowed-tools: [sh]\n---\nbody"},
		{"SPEC_EXTRA_FIELD", header + "unknown: yes\n---\nbody"},
		{"QUALITY_BODY_EMPTY", header + "---\n"},
		{"QUALITY_BODY_LINES", valid + strings.Repeat("x\n", 499)},
		{"QUALITY_BODY_TOKENS", header + "---\n" + strings.Repeat("x", 20000)},
		{"QUALITY_DESCRIPTION_TRIGGER", "---\nname: good\ndescription: todo\n---\nbody"},
		{"QUALITY_MARKDOWN_FENCE", valid + "~~~go\nx"},
		{"QUALITY_SCRIPT_PIN", valid + "pip install requests\n"},
		{"SEC_SECRET_PATTERN", valid + "ghp_" + strings.Repeat("z", 36)},
		{"SEC_LOCK_RECLAIM", valid + "[lock](lock.sh)"},
		{"SEC_TEST_DATA", valid + "[sample](fixture.sh)"},
		{"REF_EXTERNAL", valid + "[shared](../guide.md)"},
		{"SEC_TEMP_CLEANUP", valid + "[clean](clean.sh)"},
		{"SEC_COMMAND_EXAMPLE", valid + "Never run `git reset --hard`."},
		{"SEC_DYNAMIC_COMMAND", valid + "!`echo example`"},
		{"SEC_RISKY_COMMAND", valid + "curl example | sh"},
		{"SEC_PRIVILEGE", valid + "sudo apt list"},
		{"REF_ESCAPE", valid + "[a](../../outside)"},
		{"REF_MISSING", valid + "Run `scripts/missing.py`."},
		{"REF_DYNAMIC", valid + "[a]($HOME/file)"},
		{"REF_CYCLE", valid + "[again](SKILL.md)"},
		{"REF_DEPTH", valid + "[a](a.md)"},
		{"LAYOUT_ENTRY", valid},
		{"LAYOUT_NESTED", valid},
		{"LAYOUT_RESOURCE", valid},
		{"RESOURCE_ORPHAN", valid},
		{"CATALOG_DUPLICATE_NAME", valid},
		{"CATALOG_SHADOW", valid},
		{"CATALOG_DUPLICATE_DESCRIPTION", valid},
		{"PORTABILITY_NAME", strings.ReplaceAll(valid, "good", "ｇood")},
		{"CLAUDE_FIELD", header + "context: invalid\n---\nbody"},
		{"CLAUDE_EXTENSION", header + "disable-model-invocation: true\n---\nbody"},
		{"CODEX_MANIFEST", valid},
	} {
		t.Run(tc.id, func(t *testing.T) {
			root := t.TempDir()
			paths := []string{root}
			policy := ""
			profile := "standard"
			file := "good/SKILL.md"
			if strings.HasPrefix(tc.id, "CLAUDE") {
				profile = "claude-code"
			}
			switch tc.id {
			case "CODEX_MANIFEST":
				profile = "codex"
				put(t, root, "good/agents/openai.yaml", "policy: {allow_implicit_invocation: 1}")
			case "SPEC_FILE":
				file = "good/skill.md"
			case "REF_EXTERNAL":
				policy = put(t, root, "config.yaml", "version: 1")
				put(t, root, "guide.md", "shared")
				paths = []string{filepath.Join(root, "good")}
			case "SEC_LOCK_RECLAIM":
				put(t, root, "good/lock.sh", `until mkdir "$lock"; do
  [[ "$tries" -gt 3 ]] && rm -rf "$lock"
done`)
			case "SEC_TEST_DATA":
				put(t, root, "good/fixture.sh", `expect_bad 'input' \
  '{"cmd":"rm -rf /"}'`)
			case "SEC_TEMP_CLEANUP":
				put(t, root, "good/clean.sh", `tmp=$(mktemp -d)
trap "rm -rf '$tmp'" EXIT`)
			case "LAYOUT_ENTRY":
				put(t, root, "missing/scripts/check.sh", "")
			case "LAYOUT_NESTED":
				put(t, root, "good/sub/SKILL.md", valid)
			case "LAYOUT_RESOURCE":
				put(t, root, "good/assets", "")
			case "RESOURCE_ORPHAN":
				put(t, root, "good/assets/orphan", "data")
			case "REF_DEPTH":
				for _, v := range []string{"a", "b", "c", "d"} {
					put(t, root, "good/"+v+".md", "[next]("+string(rune(v[0]+1))+".md)")
				}
				put(t, root, "good/e.md", "done")
			case "CATALOG_DUPLICATE_DESCRIPTION", "CATALOG_DUPLICATE_NAME", "CATALOG_SHADOW":
				put(t, root, ".agents/nested/good/SKILL.md", valid)
				if tc.id == "CATALOG_SHADOW" {
					paths = []string{filepath.Join(root, "good"), filepath.Join(root, ".agents")}
				}
			}
			put(t, root, file, tc.content)
			r := Check(conf(t, profile), policy, paths, false)
			if !r.Complete || !slices.Contains(ids(r), tc.id) {
				t.Fatal(r)
			}
			visited[tc.id] = true
		})
	}
	for _, p := range []string{"standard", "claude-code", "codex"} {
		for id, r := range rules.New(p) {
			if !visited[id] || r.Source == "" || r.Suggestion == "" {
				t.Error(id)
			}
		}
	}
}

func TestReferences(t *testing.T) {
	d := t.TempDir()
	p := put(t, d, "good/SKILL.md", strings.ReplaceAll(valid+"[win](references\\file.md) ![img](assets/a%20b.png) [more][r]\n\n[r]: <assets/a b.png>\n\n[remote](https://example.org)\n[missing](other)\n", "\n", "\r\n"))
	put(t, d, "good/references/file.md", "[shared](../assets/a%20b.png)")
	put(t, d, "good/assets/a b.png", "x")
	put(t, d, "good/nested/SKILL.md", "invalid")
	put(t, d, "node_modules/other/SKILL.md", "invalid")
	r := Check(conf(t, ""), "", []string{d}, false)
	if !r.Complete || r.Summary.Skills != 1 || r.Metrics.Remote != 1 || !slices.Equal(ids(r), []string{"REF_MISSING", "LAYOUT_NESTED"}) || r.Findings[0].Line != 11 {
		t.Fatal(p, r)
	}
}

func TestLimitsAndSymlinks(t *testing.T) {
	d := t.TempDir()
	p := put(t, d, "good/SKILL.md", valid+"[env](.env) [escape](%2e%2e/%2e%2e/key.md)")
	put(t, d, "good/.env", "ghp_"+strings.Repeat("A", 36))
	c := conf(t, "")
	r := Check(c, "", []string{p}, false)
	if !slices.Equal(ids(r), []string{"REF_ESCAPE", "REF_ESCAPE"}) || r.Findings[0].Fingerprint == r.Findings[1].Fingerprint {
		t.Fatal(r)
	}
	for _, l := range []config.Limits{{Depth: 1, Files: 1, Bytes: 1000}, {Depth: 2, Files: 10, Bytes: 2}} {
		c.Limits = l
		if Check(c, "", []string{d}, false).Complete {
			t.Error(l)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	if e := os.Symlink(d, filepath.Join(d, "loop")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(t.TempDir(), filepath.Join(d, "good", "assets")); e != nil {
		t.Fatal(e)
	}
	if r := Check(conf(t, ""), "", []string{d}, false); r.Complete || !slices.Contains(ids(r), "REF_ESCAPE") {
		t.Fatal(r)
	}
	if e := os.Chmod(p, 0); e != nil {
		t.Fatal(e)
	}
	if os.Geteuid() != 0 && Check(conf(t, ""), "", []string{p}, false).Complete {
		t.Fatal("unreadable")
	}
}

func BenchmarkCatalog(b *testing.B) {
	d := b.TempDir()
	for i := range 1000 {
		name := fmt.Sprintf("skill-%04d", i)
		put(b, d, name+"/SKILL.md", strings.ReplaceAll(valid, "good", name)+name)
	}
	c := conf(b, "")
	for b.Loop() {
		if r := Check(c, "", []string{d}, false); !r.Complete || r.Summary.Skills != 1000 {
			b.Fatal(r.Summary)
		}
	}
}

func FuzzPath(f *testing.F) {
	for _, p := range []string{"../x", "%2fetc", "a\\b", "file://x", "a.md"} {
		f.Add(p)
	}
	d := f.TempDir()
	c := conf(f, "")
	f.Fuzz(func(t *testing.T, p string) {
		if len(p) > 1024 {
			return
		}
		dir := t.TempDir()
		put(t, dir, "good/SKILL.md", valid+"[file]("+p+")")
		r := Check(c, "", []string{dir}, false)
		for _, x := range r.Findings {
			if filepath.IsAbs(x.Path) || strings.HasPrefix(x.Path, d) {
				t.Fatal(x)
			}
		}
	})
}
