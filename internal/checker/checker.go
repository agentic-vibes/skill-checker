package checker

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/config"
	"github.com/agentic-vibes/skill-checker/internal/discovery"
	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
	"github.com/agentic-vibes/skill-checker/internal/rules"
)

type scan struct {
	inspect          bool
	selector         string
	depths           map[string][]depthSample
	imported         map[string]bool
	sources          map[string][32]byte
	orphanCandidates []string
	edges            map[string][]edge
	emitted          map[model.Finding]bool
	cache            map[string]resource
	work             int
	c                config.Config
	r                model.Report
	budget           discovery.Budget
	names            map[string]int
	descriptions     map[string]bool
	scope            int
	tree             discovery.Tree
	prefix           string
	inputDir         string
	aliases          []string
}

func Check(c config.Config, file string, paths []string, single bool) model.Report {
	return analyze(c, file, paths, single, false, "")
}

// Inspect performs the same scan with bounded local evidence for matching findings.
func Inspect(c config.Config, file string, paths []string, single bool, selector string) model.Report {
	return analyze(c, file, paths, single, true, selector)
}

func analyze(c config.Config, file string, paths []string, single, inspect bool, selector string) model.Report {
	s := scan{inspect: inspect, selector: selector, emitted: map[model.Finding]bool{}, c: c, names: map[string]int{}, descriptions: map[string]bool{}}
	s.r = model.Report{SchemaVersion: 1, ToolVersion: model.Version, Complete: true, Profiles: []string{c.Profile}, Findings: []model.Finding{}, Skills: map[string]model.Metrics{}}
	s.r.Metrics.Method = "estimated: ceil(unicode-code-points/4)"
	for k := range c.Aliases {
		s.aliases = append(s.aliases, k)
	}
	slices.Sort(s.aliases)
	slices.Reverse(s.aliases)
	for i, p := range paths {
		s.scope = i
		s.input(file, p, single)
	}
	if s.r.Summary.Skills == 0 {
		s.fail("No skills found. Expected SKILL.md.")
	}
	slices.SortFunc(s.r.Findings, func(a, b model.Finding) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column), strings.Compare(a.ID, b.ID), strings.Compare(a.Message, b.Message), strings.Compare(a.Fingerprint, b.Fingerprint))
	})

	for _, f := range s.r.Findings {
		if f.Reason != "" {
			s.r.Summary.Suppressed++
			continue
		}
		switch f.Severity {
		case "error":
			s.r.Summary.Errors++
		case "warning":
			s.r.Summary.Warnings++
		case "info":
			s.r.Summary.Info++
		}
	}
	return s.r
}

func (s *scan) fail(msg string) {
	if s.r.Complete {
		s.r.Reason = msg
		s.r.Complete = false
	}
}

func (s *scan) path(p string) string { return filepath.ToSlash(filepath.Join(s.prefix, p)) }

func sourceHash(data string) [32]byte {
	return sha256.Sum256([]byte(strings.ReplaceAll(data, "\r\n", "\n")))
}

func (s *scan) emit(p string) model.Emit {
	return s.emitTarget(p, "")
}

func (s *scan) emitTarget(p, target string) model.Emit {
	return func(id string, line, col int, detail string) {
		if len(s.r.Findings) >= 100000 {
			s.fail("Finding limit exceeded.")
			return
		}
		r := s.c.Registry[id]
		if detail != "" {
			r.Message += " " + detail
		}
		f := model.Finding{Rule: r, Path: s.path(p), Line: line, Column: col, Status: "checked"}
		if id == "REF_DYNAMIC" || id == "REF_ESCAPE" {
			f.Status = "not_checked"
		}
		// Include the resolved diagnostic and source revision without printing source text.
		key := fmt.Sprintf("v1 %q %q %d %d %q %q %x", id, f.Path, line, col, detail, target, s.sources[p])
		f.Fingerprint = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
		for _, x := range s.c.Suppress {
			if x.ID == id && x.Path == f.Path && x.Line == line && x.Fingerprint == f.Fingerprint {
				f.Reason = x.Reason
				break
			}
		}
		if s.emitted[f] {
			return
		}
		s.emitted[f] = true
		if s.inspect && strings.HasPrefix(f.Fingerprint, s.selector) {
			f.Advice = advice(s.c, f, target, detail)
		}
		s.r.Findings = append(s.r.Findings, f)
	}
}

func (s *scan) unsafe(p string) {
	s.emit(p)("REF_ESCAPE", 0, 0, "")
	s.fail("Unsafe input or symbolic link skipped.")
}

func (s *scan) input(file, p string, single bool) {
	abs, e := filepath.Abs(p)
	if e != nil {
		s.fail("Invalid input path.")
		return
	}
	root := abs
	if file != "" {
		root, e = filepath.Abs(filepath.Dir(file))
		if e != nil {
			s.fail("Invalid root.")
			return
		}
	}
	if file == "" {
		info, err := os.Lstat(abs)
		if err != nil {
			s.fail("Input missing or unreadable. Expected SKILL.md or directory.")
			return
		}
		if !info.IsDir() {
			root = filepath.Dir(abs)
		}
	}
	rel, e := filepath.Rel(root, abs)
	if e != nil || !config.Local(rel) {
		s.fail("Input outside config root.")
		return
	}
	t, e := os.OpenRoot(root)
	if e != nil {
		s.fail("Cannot open root.")
		return
	}
	defer t.Close()
	s.tree = discovery.Tree{Root: t, Config: s.c, Budget: &s.budget}
	s.sources = map[string][32]byte{}
	s.depths = map[string][]depthSample{}
	s.imported = map[string]bool{}
	s.cache = map[string]resource{}
	s.edges = map[string][]edge{}
	s.orphanCandidates = nil
	s.prefix = ""
	if file == "" {
		s.prefix = filepath.Base(root)
		if filepath.IsAbs(s.prefix) {
			s.prefix = ""
		}
	}
	info, e := s.tree.StatLocal(rel)
	if e != nil {
		s.fail("Input outside policy or unreadable.")
		return
	}
	if !info.IsDir() {
		if !strings.EqualFold(info.Name(), "SKILL.md") {
			s.fail("Expected SKILL.md as file input.")
			return
		}
		rel = filepath.Dir(rel)
		single = true
	}
	s.inputDir = rel
	start := len(s.r.Findings)
	count := s.r.Summary.Skills
	var rootEntries []os.DirEntry
	missing := func(dir string, entries []os.DirEntry) {
		if dir == rel {
			rootEntries = entries
			return
		}
		s.missingEntry(dir, entries)
	}
	if e = s.tree.Discover(rel, 0, single, s.skill, s.unsafe, missing); e != nil {
		s.fail("Directory unreadable or discovery limit exceeded.")
	}
	if count == s.r.Summary.Skills && rootEntries != nil {
		s.missingEntry(rel, rootEntries)
	}
	s.reportDepths()
	s.reportCycles()
	s.reportOrphans()
	if s.inspect && s.r.Complete {
		s.enrich(s.r.Findings[start:])
	}
	if count == s.r.Summary.Skills {
		s.fail("No skills found in input. Expected SKILL.md.")
	}
}

func (s *scan) skill(p string, entries []os.DirEntry) {
	emit := s.emit(p)
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name(), "SKILL.md") {
			continue
		}
		if entry.Name() != filepath.Base(p) {
			s.emit(filepath.Join(filepath.Dir(p), entry.Name()))("SPEC_FILE", 0, 0, "Duplicate skill entry.")
		} else if entry.IsDir() {
			emit("SPEC_FILE", 0, 0, "SKILL.md is a directory.")
			return
		}
	}
	if filepath.Base(p) != "SKILL.md" {
		emit("SPEC_FILE", 0, 0, "")
	}
	data, e := s.tree.Read(p)
	if e != nil {
		if errors.Is(e, os.ErrNotExist) {
			emit("SPEC_FILE", 0, 0, "")
		} else if errors.Is(e, discovery.ErrUnsafe) {
			s.unsafe(p)
		}
		s.fail("Missing or unreadable SKILL.md, invalid UTF-8 or scan limit exceeded.")
		return
	}
	s.sources[p] = sourceHash(data)
	s.r.Summary.Skills++
	dir := filepath.Dir(p)
	d := parser.Parse(data)
	if len(d.Header) > 65536+8 {
		s.fail("Frontmatter exceeds 64 KiB.")
	}
	folder := filepath.Base(filepath.Join(s.tree.Name(), dir))
	start := len(s.r.Findings)
	name, desc := rules.Spec(d, folder, s.c.Profile, emit)
	if s.inspect {
		s.metadataEvidence(d, start, folder)
	}
	if name != "" {
		if scope, found := s.names[name]; found {
			id := "CATALOG_DUPLICATE_NAME"
			if scope != s.scope {
				id = "CATALOG_SHADOW"
			}
			emit(id, 0, 0, "")
		}
		s.names[name] = s.scope
	}
	if desc != "" && s.descriptions[desc] {
		emit("CATALOG_DUPLICATE_DESCRIPTION", 0, 0, "")
	}
	s.descriptions[desc] = true
	rules.MarkdownSignals(data, emit)
	for _, r := range s.c.Custom {
		if strings.Contains(d.Body, r.Pattern) != (r.Match == "required") {
			emit(r.ID, 0, 0, "")
		}
	}
	if strings.TrimSpace(d.Body) == "" {
		emit("QUALITY_BODY_EMPTY", 0, 0, "")
	}
	m := model.Metrics{Method: s.r.Metrics.Method, Metadata: rules.Tokens(d.Header), Body: rules.Tokens(d.Body), Lines: strings.Count(d.Body, "\n")}
	if d.Body != "" && !strings.HasSuffix(d.Body, "\n") {
		m.Lines++
	}
	for id, n := range map[string]int{"QUALITY_BODY_LINES": m.Lines, "QUALITY_BODY_TOKENS": m.Body} {
		limit := 500
		if id == "QUALITY_BODY_TOKENS" {
			limit = 5000
		}
		if n >= s.c.Max(id, limit) {
			emit(id, 0, 0, fmt.Sprintf("Measured %d.", n))
		}
	}
	g := graph{s: s, seen: map[string]bool{p: true}, m: &m}
	g.queue = append(g.queue, document{p, dir, parser.Markdown(d.Body, d.Start, s.aliases, emit), 1})
	if s.c.Profile == "codex" {
		g.manifest(dir)
	}
	g.walk()
	g.layout(dir, entries, 0, false)
	m.Total = m.Metadata + m.Body + m.Resources
	key := s.path(p)
	if _, exists := s.r.Skills[key]; exists {
		key = fmt.Sprintf("scope-%d/%s", s.scope+1, key)
	}
	s.r.Skills[key] = m
	a := &s.r.Metrics
	a.Metadata += m.Metadata
	a.Body += m.Body
	a.Total += m.Total
	a.Resources += m.Resources
	a.Lines += m.Lines
	a.Remote += m.Remote
}
