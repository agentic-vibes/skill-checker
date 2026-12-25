package checker

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/config"
)

func TestBeta7Shell(t *testing.T) {
	for _, tc := range []struct {
		name, script, rule string
		line               int
		inTest             bool
	}{
		{"named cleanup", `cleanup() {
  [[ -n "$scratch" ]] && rm -rf -- "$scratch"
}
run() {
  scratch="$(mktemp -d)"
  trap cleanup EXIT
}`, "SEC_TEMP_CLEANUP", 2, false},
		{"reassigned", `cleanup() { rm -rf "$scratch"; }
scratch="$(mktemp -d)"
trap cleanup EXIT
scratch=$other`, "SEC_RISKY_COMMAND", 1, false},
		{"multiple", `cleanup() { rm -rf "$scratch" "$other"; }
scratch="$(mktemp -d)"
trap cleanup EXIT`, "SEC_RISKY_COMMAND", 1, false},
		{"wrong trap", `cleanup() { rm -rf "$scratch"; }
scratch="$(mktemp -d)"
trap other EXIT`, "SEC_RISKY_COMMAND", 1, false},
		{"nested test", `test_fixture() {
 helper() { :; }
 eval "$input"
}`, "SEC_DYNAMIC_COMMAND", 3, true},
		{"fixture", `self_test() {
 printf '%s' 'an example rm -rf /other'
}`, "SEC_TEST_DATA", 2, false},
		{"execution", `test_case() {
 bash -c 'rm -rf /other'
}`, "SEC_RISKY_COMMAND", 2, true},
		{"second command", `test_case() {
 printf '%s' 'rm -rf /other'; rm -rf "$real"
}`, "SEC_RISKY_COMMAND", 2, true},
		{"pipeline", `test_case() {
 printf '%s' 'rm -rf /other' | sh
}`, "SEC_RISKY_COMMAND", 2, true},
		{"eval argument", `test_case() {
 bash -c "prefix $(printf '%s' 'rm -rf /other')"
}`, "SEC_RISKY_COMMAND", 2, true},
		{"escaped example", "self_test() {\n evil=\"\\`rm -rf /\\`\"\n}", "SEC_TEST_DATA", 2, false},
		{"real substitution", `self_test() {
 evil="$(rm -rf /)"
}`, "SEC_RISKY_COMMAND", 2, true},
		{"different guard", `cleanup() {
  [[ -n "$other" ]] && rm -rf "$scratch"
}
scratch="$(mktemp -d)"
trap cleanup EXIT`, "SEC_RISKY_COMMAND", 2, false},
		{"negated", `until mkdir "$lock"; do
 if ! [[ "$tries" -gt 10 ]]; then rm -rf "$lock"; fi
done`, "SEC_RISKY_COMMAND", 2, false},
		{"while retry", `while ! mkdir "$lock"; do
 if (( tries > 50 )); then rm -rf "$lock"; fi
done`, "SEC_LOCK_RECLAIM", 2, false},
		{"live lock", `until mkdir "$lock" 2>/dev/null; do
 sleep 1
 [[ "$tries" -gt 10 ]] && rm -rf "$lock"
done`, "SEC_LOCK_RECLAIM", 3, false},
		{"different target", `until mkdir "$lock"; do
 [[ "$tries" -gt 10 ]] && rm -rf "$other"
done`, "SEC_RISKY_COMMAND", 2, false},
		{"redirect", `until mkdir "$lock"; do
 >file && rm -rf "$lock"
done`, "SEC_RISKY_COMMAND", 2, false},
		{"guarded", `until mkdir "$lock"; do
 if owner_is_dead "$lock"; then rm -rf "$lock"; fi
done`, "SEC_RISKY_COMMAND", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := t.TempDir()
			put(t, d, "good/SKILL.md", valid+"[run](run.sh)")
			put(t, d, "good/run.sh", tc.script)
			r := Check(conf(t, ""), "", []string{d}, false)
			if !r.Complete || len(r.Findings) != 1 || r.Findings[0].ID != tc.rule || r.Findings[0].Line != tc.line || strings.Contains(r.Findings[0].Message, "self-test") != tc.inTest {
				t.Fatal(r.Findings)
			}
		})
	}
}

func TestInstructionGraph(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "skills")
	put(t, d, "skills/good/SKILL.md", valid)
	put(t, d, "skills/good/references/guide.md", "Guide")
	put(t, d, "commands/run.inc", "[agent](../agents/helper.md)")
	put(t, d, "agents/helper.md", "[guide](../skills/good/references/guide.md)\n[missing](absent.inc)")
	policy := put(t, d, "policy.yaml", "version: 1\ninstruction-links:\n  skills/good/SKILL.md: [commands/run.inc]\n")
	c, err := config.Load(policy, "", "")
	if err != nil {
		t.Fatal(err)
	}
	r := Check(c, policy, []string{root}, false)
	if !r.Complete || !slices.Equal(ids(r), []string{"REF_MISSING"}) || r.Findings[0].Path != "agents/helper.md" || r.Findings[0].Line != 2 {
		t.Fatal(r.Findings)
	}
	if got := Check(conf(t, ""), "", []string{root}, false); !slices.Equal(ids(got), []string{"RESOURCE_ORPHAN"}) {
		t.Fatal(got)
	}
}

func TestMarkdownFragment(t *testing.T) {
	for _, tc := range []struct {
		body  string
		count int
	}{
		{"A name carries `$(` and backticks), then more text.", 0},
		{"Run `$(get_command)` here.", 1},
	} {
		d := t.TempDir()
		put(t, d, "good/SKILL.md", valid+tc.body)
		r := Check(conf(t, ""), "", []string{d}, false)
		if !r.Complete || len(r.Findings) != tc.count || tc.count == 1 && r.Findings[0].ID != "SEC_DYNAMIC_COMMAND" {
			t.Errorf("%v", r.Findings)
		}
	}
}

func TestInstructionPolicy(t *testing.T) {
	d := t.TempDir()
	for _, target := range []string{"../outside.md", "*.inc", "run.sh", "/abs.md", "a/../b.inc", "a%2fb.md", "./guide.md", "guide.md#section", "~user/doc.md", "a\x60b.md"} {
		path := put(t, d, "policy.yaml", "version: 1\ninstruction-links:\n  good/SKILL.md: ['"+target+"']\n")
		if _, err := config.Load(path, "", ""); err == nil {
			t.Errorf("accepted %q", target)
		}
	}
}

func TestInstructionChain(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "good")
	put(t, d, "good/SKILL.md", valid+"[run](../run.inc)")
	put(t, d, "run.inc", "A dynamic entry.")
	put(t, d, "agent.md", "[again](run.inc)")
	policy := put(t, d, "policy.yaml", "version: 1\ninstruction-links:\n  run.inc: [agent.md]\n")
	c, err := config.Load(policy, "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, id string }{{"agent.md", "REF_CYCLE"}, {"missing.md", "REF_MISSING"}, {"folder.inc", "REF_MISSING"}, {"link.md", "REF_ESCAPE"}} {
		t.Run(tc.path, func(t *testing.T) {
			if tc.path == "folder.inc" {
				put(t, d, "folder.inc/child", "")
			}
			if tc.path == "link.md" {
				if err := os.Symlink(filepath.Join(d, "agent.md"), filepath.Join(d, "link.md")); err != nil {
					t.Skip(err)
				}
			}
			c.Instructions["run.inc"] = []string{tc.path}
			r := Check(c, policy, []string{root}, false)
			if !r.Complete || !slices.Contains(ids(r), tc.id) {
				t.Fatal(r.Findings)
			}
		})
	}
}
