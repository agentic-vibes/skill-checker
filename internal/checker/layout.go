package checker

import (
	"os"
	"path/filepath"
	"strings"
)

func resourceDir(name string) bool {
	switch strings.ToLower(name) {
	case "scripts", "assets", "references":
		return true
	}
	return false
}

// Only flag plausible skill roots, not arbitrary catalog containers.
func (s *scan) missingEntry(dir string, entries []os.DirEntry) {
	base := filepath.Base(filepath.Join(s.tree.Name(), dir))
	if strings.HasPrefix(base, "_") || strings.HasPrefix(base, ".") {
		return
	}
	for _, v := range entries {
		if v.IsDir() && resourceDir(v.Name()) && !s.c.Skip(filepath.ToSlash(filepath.Join(dir, v.Name()))) {
			s.emit(filepath.Join(dir, "SKILL.md"))("LAYOUT_ENTRY", 0, 0, "Found "+v.Name()+"/.")
			return
		}
	}
}

// Inspect descendants without registering nested skills as independent roots.
func (g *graph) layout(dir string, entries []os.DirEntry, depth int, resource bool) {
	for _, v := range entries {
		name := v.Name()
		p := filepath.Join(dir, name)
		if g.s.c.Skip(filepath.ToSlash(p)) || strings.HasPrefix(strings.ToLower(name), ".env") {
			continue
		}
		if v.Type()&os.ModeSymlink != 0 {
			g.s.unsafe(p)
			continue
		}
		if depth > 0 && strings.EqualFold(name, "SKILL.md") {
			g.s.emit(p)("LAYOUT_NESTED", 0, 0, "")
			continue
		}
		reserved := depth == 0 && resourceDir(name)
		if reserved && (!v.IsDir() || name != strings.ToLower(name)) {
			g.s.emit(p)("LAYOUT_RESOURCE", 0, 0, "Expected "+strings.ToLower(name)+"/.")
		}
		if v.IsDir() {
			children, err := g.s.tree.EntriesAt(p, depth+1)
			if err != nil {
				g.s.fail("Skill directory unreadable or limit reached.")
				continue
			}
			g.layout(p, children, depth+1, resource || reserved)
		} else if resource && !g.seen[p] {
			g.s.orphanCandidates = append(g.s.orphanCandidates, p)
		}
	}
}
