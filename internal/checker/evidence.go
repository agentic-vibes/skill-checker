package checker

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/discovery"
)

// Only index requested basenames and literal test references. Bound both
// traversal and the number of suggestions returned for any one finding.
const evidenceLimit = 5

type evidenceIndex struct {
	files, tests map[string][]string
}

func newEvidenceIndex() evidenceIndex {
	return evidenceIndex{map[string][]string{}, map[string][]string{}}
}

var testSource = regexp.MustCompile(`(?i)(?:^|/)(?:(?:tests?|specs?|__tests__)/.*|(?:test_.*|.*(?:test|[._-]spec)))\.(?:php|py|go|rs|js|ts|jsx|tsx|mjs|cjs|java|rb|sh|cs|ps1)$`)
var literalPath = regexp.MustCompile(`[\pL\pN_./-]+`)

func (idx evidenceIndex) walk(tree discovery.Tree, dir string, depth int, display func(string) string) error {
	entries, err := tree.EntriesAt(dir, depth)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		p := filepath.Join(dir, name)
		slash := filepath.ToSlash(p)
		if name == ".git" || strings.HasPrefix(strings.ToLower(name), ".env") || entry.Type()&os.ModeSymlink != 0 || tree.Config.Skip(slash) {
			continue
		}
		if entry.IsDir() {
			if err := idx.walk(tree, p, depth+1, display); err != nil {
				return err
			}
			continue
		}
		if !entry.Type().IsRegular() {
			continue
		}
		if list, ok := idx.files[name]; ok && len(list) < evidenceLimit {
			if info, e := tree.StatLocal(p); e == nil && info.Mode().IsRegular() {
				idx.files[name] = append(list, display(p))
			}
		}
		if !testSource.MatchString(slash) {
			continue
		}
		data, err := tree.Read(p)
		if err != nil {
			return err
		}
		line := 0
		for text := range strings.SplitSeq(data, "\n") {
			line++
			for _, token := range literalPath.FindAllString(text, -1) {
				matches, wanted := idx.tests[token]
				if !wanted || len(matches) >= evidenceLimit {
					continue
				}
				loc := display(p) + ":" + strconv.Itoa(line)
				if len(matches) == 0 || matches[len(matches)-1] != loc {
					idx.tests[token] = append(matches, loc)
				}
			}
		}
	}
	return nil
}
