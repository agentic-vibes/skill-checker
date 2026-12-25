package parser

import (
	"regexp"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

// These are hints about existing local siblings, not a module resolver.
// Never search PATH, package directories or the host's runtime environment.
var (
	pythonJQ     = regexp.MustCompile(`["']jq["'].*["']-L["']\s*,\s*str\((?:HERE|SCRIPT_DIR|Path\(__file__\)\.resolve\(\)\.parent)\)`)
	pythonImport = regexp.MustCompile(`^(?:from\s+\.?([A-Za-z_]\w*)\s+import\s+|import\s+([A-Za-z_]\w*)(?:\s|,|$))`)
	phpImport    = regexp.MustCompile(`\b__DIR__\s*\.\s*['"]/([a-zA-Z0-9_./-]+\.(?:php(?:\.fixture)?|py|sh|jq))['"]`)
	jqModule     = regexp.MustCompile(`\b(?:include|import)\s+"([a-zA-Z0-9_./+-]+)"\s*(?:;|as\s)`)
	shellPath    = regexp.MustCompile(`"(?:\$\{?([A-Za-z_]\w*)\}?|\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)|\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\))/([a-zA-Z0-9_./-]+\.(?:sh|py|php|jq))"`)
	jsImport     = regexp.MustCompile(`^(?:(?:import|export)\s+(?:[^;'"]+\s+from\s+)?|(?:[^\s;]+\s+[\w$]+\s*=\s*)?require\(\s*)['"](\.\.?/[a-zA-Z0-9_./-]+\.(?:js|ts|mjs|cjs))['"]`)
	shellDir     = regexp.MustCompile(`^([A-Za-z_]\w*)="\$\(cd "\$\(dirname "\$\{BASH_SOURCE\[0\]\}"\)" && pwd\)"$`)
)

func Imports(data, ext string) []model.Link {
	var links []model.Link
	var dir string
	n := 0
	for line := range strings.SplitSeq(data, "\n") {
		n++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		add := func(target string) {
			links = append(links, model.Link{Target: target, Line: n, Mention: true, Import: true})
		}
		addModules := func() {
			for _, m := range jqModule.FindAllStringSubmatch(line, -1) {
				add(m[1] + ".jq")
			}
		}
		var target string
		switch ext {
		case ".py":
			if strings.Contains(line, "-L") && pythonJQ.MatchString(line) {
				addModules()
			}
			if m := pythonImport.FindStringSubmatch(line); m != nil {
				target = m[1] + m[2] + ".py"
			}
		case ".php":
			for _, m := range phpImport.FindAllStringSubmatch(line, -1) {
				add(m[1])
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
			for _, m := range shellPath.FindAllStringSubmatch(line, -1) {
				if m[1] == "" || m[1] == dir {
					add(m[2])
				}
			}
			if dir != "" && strings.Contains(line, "jq ") && strings.Contains(line, `-L "$`+dir+`"`) {
				addModules()
			}
		case ".jq":
			addModules()
		default:
			return nil
		}
		if target != "" {
			add(target)
		}
	}
	return links
}
