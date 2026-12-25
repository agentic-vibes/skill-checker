package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

func TestBinary(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "checker.exe")
	cmd := exec.Command("go", "build", "-o", exe, "../../cmd/skill-checker")
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	run := func(code int, args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		cmd.Dir = root
		var out, diag bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &diag
		_ = cmd.Run()
		if cmd.ProcessState.ExitCode() != code || code != 2 && diag.Len() != 0 {
			t.Fatal(args, cmd.ProcessState, out.String(), diag.String())
		}
		return out.String()
	}
	run(0, "--version")
	run(0, "--help")
	short := run(0, "rules", "list")
	full := run(0, "rules", "list", "--verbose")
	if len(short) >= len(full) || strings.Contains(short, "https://") || !strings.Contains(full, "https://") {
		t.Fatal(short)
	}
	run(0, "rules", "explain", "SPEC_NAME")
	run(2, "fix")
	var partial struct {
		Complete bool
		Reason   string
	}
	if json.Unmarshal([]byte(run(2, "check", ".")), &partial) != nil || partial.Complete || partial.Reason == "" {
		t.Fatal(partial)
	}
	run(2, "check", "--mode", "skill", ".")
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for i, prefix := range []string{"@rules/", "lib/"} {
		dir := fmt.Sprintf("project %d", i)
		policy := dir + "/config.yaml"
		write(policy, "version: 1\nreference-aliases: {'"+prefix+"': 'shared/'}\nfail-on: warning\ncustom-rules:\n  - {id: TEAM_RULE, severity: warning, target: body, match: required, pattern: Workflow, message: Add workflow}\n")
		write(dir+"/shared/file.md", "review")
		file := dir + "/good/SKILL.md"
		data := "---\nname: good\ndescription: Review a change before merging.\n---\nRead " + prefix + "file.md"
		write(file, data)
		run(1, "check", "--config", policy, file)
		run(0, "check", "--config", policy, "--fail-on", "error", file)
		write(file, data+"\nWorkflow")
		run(0, "check", "--config", policy, file)
		write(dir+"/shared/file.md", "[missing](other.md)")
		run(1, "check", "--config", policy, file)
	}
	key := "ghp_" + strings.Repeat("Z", 36)
	data := "---\nname: good\ndescription: Review a change before merging.\n---\n" + key + "\n[doc](bad%0A%3A%3Aerror%3A%3A" + key + ".md)"
	write("good/SKILL.md", data)
	compact := run(1, "check", "good")
	if compact != run(1, "check", "--format", "agent", "good") || strings.Contains(compact, key) || strings.Contains(compact, "::error::") {
		t.Fatal(compact)
	}
	var agent struct {
		Complete bool
		Summary  model.Summary
		Groups   []struct{ Severity, Status, Rule string }
	}
	if json.Unmarshal([]byte(compact), &agent) != nil || !agent.Complete || agent.Summary.Errors != 1 || agent.Summary.Warnings != 2 || len(agent.Groups) != 2 || agent.Groups[0].Severity != "error" || agent.Groups[0].Rule != "REF_ESCAPE" || agent.Groups[0].Status != "not_checked" {
		t.Fatal(compact)
	}
	for _, format := range []string{"text", "github", "json"} {
		out := run(1, "check", "--format", format, "good")
		if strings.Contains(out, key) || strings.Contains(out, "::error::") || strings.Contains(out, root) {
			t.Fatal(out)
		}
		if format == "json" {
			var r model.Report
			if json.Unmarshal([]byte(out), &r) != nil || r.Summary.Errors != 1 || r.Summary.Warnings != 2 || run(1, "check", "--format", "json", "good") != out {
				t.Fatal(out)
			}
		} else if !strings.Contains(out, "1 errors, 2 warnings") {
			t.Fatal(out)
		}
	}
	b, e := os.ReadFile(filepath.Join(root, "good/SKILL.md"))
	if e != nil || string(b) != data {
		t.Fatal("modified input")
	}
	write("good/SKILL.md", "---\nname: good\ndescription: Review a change.\ndisable-model-invocation: true\n---\nRun")
	run(1, "check", "good")
	run(0, "check", "--profile", "claude-code", "good")
	write("good/SKILL.md", "---\nname: good\ndescription: Review a change.\n---\nsudo echo example")
	run(0, "check", "good")
	run(1, "check", "--fail-on", "warning", "good")
	write("good/agents/openai.yaml", "interface: {icon_small: missing.png}")
	run(1, "check", "--profile", "codex", "good")
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		args string
		code int
	}{
		{"", 2}, {"--version", 0}, {"--help", 0}, {"check --help", 0}, {"check --bad", 2}, {"check --profile typo .", 2}, {"check", 2}, {"check --format wrong .", 2}, {"check ../../testdata/good", 0}, {"check --format github ../../testdata/good", 0}, {"check --format json missing", 2}, {"rules", 2}, {"rules list", 0}, {"rules explain BAD", 2}, {"rules other", 2}, {"fix", 2},
	} {
		var b bytes.Buffer
		if n := Run(strings.Fields(tc.args), &b, &b); n != tc.code {
			t.Fatal(tc.args, n)
		}
	}
}
