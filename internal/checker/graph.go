package checker

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/discovery"
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
	"github.com/agentic-vibes/skill-checker/internal/rules"
)

type resource struct {
	tokens int
	links  []model.Link
}
type document struct {
	path, base string
	links      []model.Link
	depth      int
}

type graph struct {
	s                  *scan
	seen               map[string]bool
	m                  *model.Metrics
	queue              []document
	deepCount, deepest int
	example            string
}

// Breadth-first traversal makes the first visit the shortest path from
// the current skill. A direct link takes precedence over any longer chain.
func (g *graph) walk() {
	for i := 0; i < len(g.queue); i++ {
		d := g.queue[i]
		g.follow(d.path, d.base, d.links, d.depth)
	}
	if g.deepCount > 0 {
		g.s.emit(g.queue[0].path)("REF_DEPTH", 0, 0, fmt.Sprintf("%d resources beyond %d links. Shortest path to %s takes %d links.", g.deepCount, g.s.c.Max("REF_DEPTH", 3), filepath.ToSlash(g.example), g.deepest))
	}
}

var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*:`)

func (g *graph) follow(from, base string, links []model.Link, depth int) {
	emit := g.s.emit(from)
	_, recorded := g.s.edges[from]
	if !recorded {
		g.s.edges[from] = nil
	}
	for _, link := range links {
		g.s.work++
		if g.s.work > 2000000 {
			g.s.fail("Link limit exceeded.")
			return
		}
		raw, _, _ := strings.Cut(link.Target, "#")
		if raw == "" {
			continue
		}
		lower := strings.ToLower(raw)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") {
			if g.s.c.Profile == "codex" && filepath.Base(from) == "openai.yaml" {
				emit("CODEX_MANIFEST", link.Line, 0, "Icons must be local.")
			} else {
				g.m.Remote++
			}
			continue
		}
		target, e := url.PathUnescape(raw)
		if e != nil {
			emit("REF_DYNAMIC", link.Line, 0, "")
			continue
		}
		target = strings.ReplaceAll(target, "\\", "/")
		if strings.HasPrefix(target, "/") || scheme.MatchString(target) {
			emit("REF_ESCAPE", link.Line, 0, "")
			continue
		}
		// A configured literal prefix may itself use placeholder syntax.
		// Only the remaining suffix can be dynamic.
		root := base
		mapped := false
		for _, k := range g.s.aliases {
			if tail, ok := strings.CutPrefix(target, k); ok {
				root, target, mapped = g.s.c.Aliases[k], tail, true
				break
			}
		}
		if strings.ContainsAny(target, "${}*?[]<>\x60") || strings.HasPrefix(target, "~") || strings.Contains(target, "…") || strings.HasSuffix(target, "_URL") {
			emit("REF_DYNAMIC", link.Line, 0, "")
			continue
		}
		if link.SkillRelative && !mapped {
			for d := base; ; d = filepath.Dir(d) {
				if _, err := g.s.tree.StatLocal(filepath.Join(d, "SKILL.md")); err == nil {
					root = d
					break
				}
				if d == "." {
					break
				}
			}
		}
		p := filepath.Join(root, target)
		if !config.Local(p) {
			emit("REF_ESCAPE", link.Line, 0, "")
			continue
		}
		cached, ok := g.s.cache[p]
		if !ok {
			info, e := g.s.tree.StatLocal(p)
			if errors.Is(e, discovery.ErrUnsafe) {
				emit("REF_ESCAPE", link.Line, 0, "")
				continue
			}
			if errors.Is(e, os.ErrNotExist) {
				if link.Mention {
					continue
				}
				emit("REF_MISSING", link.Line, 0, filepath.ToSlash(p))
				continue
			}
			if e != nil {
				g.s.fail("Cannot inspect reference.")
				continue
			}
			if info.IsDir() {
				continue
			}
		}
		if !g.s.c.FollowSkills && strings.EqualFold(filepath.Base(p), "SKILL.md") {
			continue
		}
		if !recorded {
			g.s.edges[from] = append(g.s.edges[from], edge{p, link.Line})
		}
		if g.seen[p] {
			continue
		}
		g.seen[p] = true
		if depth > g.s.c.Max("REF_DEPTH", 3) {
			g.deepCount++
			if depth > g.deepest {
				g.deepest = depth
				g.example = p
			}
		}
		if depth > g.s.c.Limits.Depth {
			g.s.fail("Reference depth limit reached.")
			continue
		}
		ext := strings.ToLower(filepath.Ext(p))
		switch ext {
		case ".md", ".markdown", ".txt", ".py", ".js", ".ts", ".sh", ".yaml", ".yml", ".json", ".rb", ".go", ".php":
		default:
			continue
		}
		if !ok {
			data, e := g.s.tree.Read(p)
			if e != nil {
				g.s.fail("Cannot read reference or scan limit reached.")
				continue
			}
			cached.tokens = rules.Tokens(data)
			if ext == ".sh" {
				rules.ShellSignals(data, g.s.emit(p))
			} else {
				rules.Signals(data, g.s.emit(p))
			}
			if ext == ".md" || ext == ".markdown" {
				cached.links = parser.Markdown(data, 1, g.s.aliases, g.s.emit(p))
			}
			g.s.cache[p] = cached
		}
		g.m.Resources += cached.tokens
		if len(cached.links) > 0 {
			g.queue = append(g.queue, document{p, filepath.Dir(p), cached.links, depth + 1})
		}
	}
}

func (g *graph) manifest(dir string) {
	p := filepath.Join(dir, "agents", "openai.yaml")
	data, e := g.s.tree.Read(p)
	if errors.Is(e, os.ErrNotExist) {
		return
	}
	if e != nil {
		if errors.Is(e, discovery.ErrUnsafe) {
			g.s.unsafe(p)
		}
		g.s.fail("Cannot read Codex manifest.")
		return
	}
	g.m.Resources += rules.Tokens(data)
	rules.Signals(data, g.s.emit(p))
	g.queue = append(g.queue, document{p, dir, rules.Codex(data, g.s.emit(p)), 1})
}

func (g graph) orphans(dir string, depth int) {
	if g.s.c.Skip(filepath.ToSlash(dir)) {
		return
	}
	entries, e := g.s.tree.EntriesAt(dir, depth)
	if errors.Is(e, os.ErrNotExist) {
		return
	}
	if e != nil {
		if errors.Is(e, discovery.ErrUnsafe) {
			g.s.unsafe(dir)
		}
		g.s.fail("Resource directory unreadable or limit reached.")
		return
	}
	for _, v := range entries {
		p := filepath.Join(dir, v.Name())
		if g.s.c.Skip(filepath.ToSlash(p)) || strings.HasPrefix(strings.ToLower(v.Name()), ".env") {
			continue
		}
		if v.Type()&os.ModeSymlink != 0 {
			g.s.unsafe(p)
		} else if v.IsDir() {
			g.orphans(p, depth+1)
		} else if !g.seen[p] {
			g.s.orphanCandidates = append(g.s.orphanCandidates, p)
		}
	}
}

// Another skill in the same input can use the resource even when its
// owner never references it. Wait until discovery has visited all skills.
func (s *scan) reportOrphans() {
	reached := map[string]bool{}
	for _, links := range s.edges {
		for _, e := range links {
			reached[e.target] = true
		}
	}
	for _, p := range s.orphanCandidates {
		if !reached[p] {
			s.emit(p)("RESOURCE_ORPHAN", 0, 0, "")
		}
	}
}
