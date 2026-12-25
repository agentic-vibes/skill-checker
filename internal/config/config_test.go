package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidConfig(t *testing.T) {
	for _, s := range []string{"unknown: true", "version: 2", "profile: unknown", "fail-on: never", "limits: {depth: 0}", "exclude: ['[']", "rules: {DELETED: {max: 2}}", "rules: {SPEC_FILE: {severity: warning}}", "rules: {REF_ESCAPE: {max: 1}}", "custom-rules: [{id: SPEC_NAME}]", "reference-aliases: {'@x/': ../outside}", "suppress: [{id: REF_MISSING, path: file}]", "rules: {REF_ESCAPE: {severity: typo}}", "custom-rules: [{id: TEST, command: touch}]"} {
		p := filepath.Join(t.TempDir(), "c.yaml")
		if err := os.WriteFile(p, []byte("version: 1\n"+s), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p, "", ""); err == nil {
			t.Error(s)
		}
	}
}
