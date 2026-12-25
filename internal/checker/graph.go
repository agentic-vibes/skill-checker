package checker

import (
	"errors"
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
type graph struct {
	s            *scan
	seen, active map[string]bool
	m            *model.Metrics
}

var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*:`)

func (g graph) follow(from, base string, links []model.Link, depth int) {
	emit := g.s.emit(from)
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
		if strings.ContainsAny(target, "${}*?[]<>\x60") || strings.HasPrefix(target, "~") || strings.Contains(target, "…") || strings.HasSuffix(target, "_URL") {
			emit("REF_DYNAMIC", link.Line, 0, "")
			continue
		}
		p := filepath.Join(base, target)
		if link.Script {
			// Script declarations are relative to the owning skill, including in its reference documents.
			for d := base; ; d = filepath.Dir(d) {
				if _, err := g.s.tree.StatLocal(filepath.Join(d, "SKILL.md")); err == nil {
					p = filepath.Join(d, target)
					break
				}
				if d == "." {
					break
				}
			}
		}
		for _, k := range g.s.aliases {
			if tail, ok := strings.CutPrefix(target, k); ok {
				p = filepath.Join(g.s.c.Aliases[k], tail)
				break
			}
		}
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
		if g.active[p] {
			emit("REF_CYCLE", link.Line, 0, filepath.ToSlash(p))
			continue
		}
		if !g.s.c.FollowSkills && strings.EqualFold(filepath.Base(p), "SKILL.md") {
			continue
		}
		if g.seen[p] {
			continue
		}
		g.seen[p] = true
		if depth > g.s.c.Max("REF_DEPTH", 3) {
			emit("REF_DEPTH", link.Line, 0, "")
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
			rules.Signals(data, g.s.emit(p))
			if ext == ".md" || ext == ".markdown" {
				cached.links = parser.Markdown(data, 1, g.s.aliases, g.s.emit(p))
			}
			g.s.cache[p] = cached
		}
		g.m.Resources += cached.tokens
		if len(cached.links) > 0 {
			g.active[p] = true
			g.follow(p, filepath.Dir(p), cached.links, depth+1)
			delete(g.active, p)
		}
	}
}

func (g graph) manifest(dir string) {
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
	g.follow(p, dir, rules.Codex(data, g.s.emit(p)), 1)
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
			g.s.emit(p)("RESOURCE_ORPHAN", 0, 0, "")
		}
	}
}
