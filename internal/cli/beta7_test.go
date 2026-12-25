package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestLockReclaimExit(t *testing.T) {
	root := t.TempDir()
	d := filepath.Join(root, "demo")
	if err := os.Mkdir(d, 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"SKILL.md": "---\nname: demo\ndescription: Check a sample deployment.\n---\n[run](run.sh)",
		"run.sh": `until mkdir "${file}.lock"; do
  [[ "$tries" -gt 50 ]] && rm -rf "${file}.lock"
done`,
	} {
		if err := os.WriteFile(filepath.Join(d, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r := checkFixture(t, root, 1, model.Summary{Skills: 1, Warnings: 1})
	if f := r.Findings[0]; f.ID != "SEC_LOCK_RECLAIM" || f.Line != 2 || f.Column != 28 {
		t.Fatal(f)
	}
}
