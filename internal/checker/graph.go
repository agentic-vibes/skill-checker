package checker

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
		g.m.DeepResources, g.m.Deepest, g.m.Example = g.deepCount, g.deepest, g.s.path(g.example)
		g.s.depths[g.example] = append(g.s.depths[g.example], depthSample{g.queue[0].path, g.deepCount, g.deepest})
	}
}

type depthSample struct {
	skill        string
	count, depth int
}

func (s *scan) reportDepths() {
	for _, p := range slices.Sorted(maps.Keys(s.depths)) {
		group := s.depths[p]
		first := group[0]
		if len(group) == 1 {
			s.emit(first.skill)("REF_DEPTH", 0, 0, fmt.Sprintf("%d resources beyond %d links. Shortest path to %s takes %d links.", first.count, s.c.Max("REF_DEPTH", 3), filepath.ToSlash(p), first.depth))
			continue
		}
		longest := first.depth
		for _, sample := range group[1:] {
			longest = max(longest, sample.depth)
		}
		s.emitTarget(p, fmt.Sprintf("%#v", group))("REF_DEPTH", 0, 0, fmt.Sprintf("Shared Markdown example for %d skills beyond %d links. Up to %d links on the shortest route. First skill: %s.", len(group), s.c.Max("REF_DEPTH", 3), longest, filepath.ToSlash(first.skill)))
	}
}

var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*:`)

func (g *graph) follow(from, base string, links []model.Link, depth int) {
	_, recorded := g.s.edges[from]
	if !recorded {
		g.s.edges[from] = nil
	}
	links = slices.Clip(links)
	for _, target := range g.s.c.Instructions[filepath.ToSlash(from)] {
		links = append(links, model.Link{Target: target, Policy: true})
	}
	for _, link := range links {
		emit := g.s.emitTarget(from, link.Target)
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
		mapped := link.Policy
		if mapped {
			root = "."
		}
		for _, k := range g.s.aliases {
			if link.Import || link.Policy {
				break
			}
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
		// Bare Markdown filenames only suggest siblings in a reference guide.
		sibling := link.Mention && !link.SkillRelative && !link.Import
		if sibling && (filepath.Base(base) != "references" || p == from || strings.EqualFold(target, "SKILL.md")) {
			continue
		}
		cached, ok := g.s.cache[p]
		if !ok {
			info, e := g.s.tree.StatLocal(p)
			// Nested guides sometimes run ./scripts from their own directory.
			// Prefer the skill root and never retry an unsafe or mapped path.
			if errors.Is(e, os.ErrNotExist) && link.SkillRelative && !mapped && root != base &&
				strings.HasPrefix(target, "./scripts/") && !slices.Contains(strings.Split(target, "/"), "..") {
				local := filepath.Join(base, target)
				if candidate, err := g.s.tree.StatLocal(local); !errors.Is(err, os.ErrNotExist) {
					p, info, e = local, candidate, err
					cached, ok = g.s.cache[p]
				}
			}
			if errors.Is(e, discovery.ErrUnsafe) {
				emit("REF_ESCAPE", link.Line, 0, "")
				continue
			}
			if errors.Is(e, os.ErrNotExist) {
				if raw == "URL" && !mapped && !link.SkillRelative && filepath.Base(from) != "openai.yaml" {
					emit("REF_DYNAMIC", link.Line, 0, "")
					continue
				}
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
				if link.Policy {
					emit("REF_MISSING", link.Line, 0, filepath.ToSlash(p))
				}
				continue
			}
		}
		// An explicit policy can authorize a wider tree than the input.
		// Report only direct crossings, after the regular-file check.
		if g.s.inputDir != "." && !mapped && !link.Import && !link.Mention &&
			strings.HasPrefix(from, g.s.inputDir+string(filepath.Separator)) &&
			!strings.HasPrefix(p, g.s.inputDir+string(filepath.Separator)) {
			emit("REF_EXTERNAL", link.Line, 0, filepath.ToSlash(p))
		}
		if !g.s.c.FollowSkills && strings.EqualFold(filepath.Base(p), "SKILL.md") {
			continue
		}
		if link.Import || sibling {
			g.s.imported[p] = true
		} else if !recorded {
			g.s.edges[from] = append(g.s.edges[from], edge{p, link.Line})
		}
		if g.seen[p] {
			continue
		}
		g.seen[p] = true
		ext := strings.ToLower(filepath.Ext(p))
		if (ext == ".md" || ext == ".markdown" || ext == ".inc") && depth > g.s.c.Max("REF_DEPTH", 3) {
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
		switch ext {
		case ".md", ".markdown", ".inc", ".txt", ".py", ".js", ".mjs", ".cjs", ".ts", ".sh", ".yaml", ".yml", ".json", ".rb", ".go", ".php", ".jq":
		default:
			continue
		}
		if !ok {
			data, e := g.s.tree.Read(p)
			if e != nil {
				g.s.fail("Cannot read reference or scan limit reached.")
				continue
			}
			g.s.sources[p] = sourceHash(data)
			cached.tokens = rules.Tokens(data)
			report := g.s.emit(p)
			switch ext {
			case ".md", ".markdown", ".inc":
				rules.MarkdownSignals(data, report)
				cached.links = parser.Markdown(data, 1, g.s.aliases, report)
			case ".sh":
				rules.ShellSignals(data, report)
				cached.links = parser.Imports(data, ext)
			default:
				rules.Signals(data, report)
				cached.links = parser.Imports(data, ext)
			}
			g.s.cache[p] = cached
		}
		g.m.Resources += cached.tokens
		if len(cached.links) > 0 || len(g.s.c.Instructions[filepath.ToSlash(p)]) > 0 {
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
	g.s.sources[p] = sourceHash(data)
	g.m.Resources += rules.Tokens(data)
	rules.Signals(data, g.s.emit(p))
	g.queue = append(g.queue, document{p, dir, rules.Codex(data, g.s.emit(p)), 1})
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
		if !reached[p] && !s.imported[p] {
			s.emit(p)("RESOURCE_ORPHAN", 0, 0, "")
		}
	}
}
