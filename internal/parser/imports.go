package parser

import (
	"regexp"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

// These are hints about existing local siblings, not a module resolver.
// Never search PATH, package directories or the host's runtime environment.
var (
	pythonImport = regexp.MustCompile(`^(?:from\s+\.?([A-Za-z_]\w*)\s+import\s+|import\s+([A-Za-z_]\w*)(?:\s|,|$))`)
	phpImport    = regexp.MustCompile(`^(?:require|include)(?:_once)?[\s(]+__DIR__\s*\.\s*['"]/([a-zA-Z0-9_./-]+\.php)['"]`)
	jsImport     = regexp.MustCompile(`^(?:(?:import|export)\s+(?:[^;'"]+\s+from\s+)?|(?:[^\s;]+\s+[\w$]+\s*=\s*)?require\(\s*)['"](\.\.?/[a-zA-Z0-9_./-]+\.(?:js|ts|mjs|cjs))['"]`)
	shellDir     = regexp.MustCompile(`^([A-Za-z_]\w*)="\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\)"$`)
	shellImport  = regexp.MustCompile(`^(?:source|\.)\s+"(?:\$\{?([A-Za-z_]\w*)\}?|\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)|\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\))/([a-zA-Z0-9_./-]+\.sh)"(?:\s|$)`)
)

func Imports(data, ext string) []model.Link {
	var links []model.Link
	var dir string
	n := 0
	for line := range strings.SplitSeq(data, "\n") {
		n++
		line = strings.TrimSpace(line)
		var target string
		switch ext {
		case ".py":
			if m := pythonImport.FindStringSubmatch(line); m != nil {
				target = m[1] + m[2] + ".py"
			}
		case ".php":
			if m := phpImport.FindStringSubmatch(line); m != nil {
				target = m[1]
			}
		case ".js", ".ts", ".mjs", ".cjs":
			if m := jsImport.FindStringSubmatch(line); m != nil {
				target = m[1]
			}
		case ".sh":
			if m := shellDir.FindStringSubmatch(line); m != nil {
				dir = m[1]
			} else if dir != "" && strings.HasPrefix(line, dir+"=") {
				dir = ""
			}
			if m := shellImport.FindStringSubmatch(line); m != nil && (m[1] == "" || m[1] == dir) {
				target = m[2]
			}
		default:
			return nil
		}
		if target != "" {
			links = append(links, model.Link{Target: target, Line: n, Mention: true, Import: true})
		}
	}
	return links
}
