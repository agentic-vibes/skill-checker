package config

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/agentic-vibes/skill-checker/internal/parser"
	"github.com/agentic-vibes/skill-checker/internal/rules"
	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v3"
)

type Override struct {
	Severity string
	Max      *int
}
type Custom struct {
	ID                                        string `yaml:"id"`
	Target, Match, Pattern, Severity, Message string
}

var ErrFingerprint = errors.New("each suppression requires a unique fingerprint. Remove suppress and run check --format json to obtain it")
var fingerprint = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Exception struct {
	Fingerprint string
	ID          string `yaml:"id"`
	Path        string
	Line        int
	Reason      string
}
type Limits struct{ Depth, Files, Bytes int }
type Config struct {
	FollowSkills bool `yaml:"follow-skills"`
	Version      int
	Profile      string
	Fail         string              `yaml:"fail-on"`
	Instructions map[string][]string `yaml:"instruction-links"`
	Aliases      map[string]string   `yaml:"reference-aliases"`
	Exclude      []string
	Limits       Limits
	Rules        map[string]Override
	Custom       []Custom `yaml:"custom-rules"`
	Suppress     []Exception
	Registry     rules.Registry `yaml:"-"`
}

func Local(s string) bool {
	return s != "" && filepath.IsLocal(s) && !strings.ContainsAny(filepath.ToSlash(s), "\\:\x00")
}

var id = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,63}$`)

func level(s string) bool { return s == "error" || s == "warning" || s == "info" }

func Load(file, profile, fail string) (Config, error) {
	c := Config{FollowSkills: true, Profile: "standard", Fail: "error", Limits: Limits{32, 20000, 2 << 20}, Exclude: []string{"**/.git/**", "**/node_modules/**", "**/vendor/**"}}
	bad := parser.ErrInvalid
	if file != "" {
		info, e := os.Lstat(file)
		if e != nil || !info.Mode().IsRegular() || strings.HasPrefix(strings.ToLower(filepath.Base(file)), ".env") {
			return c, bad
		}
		f, e := os.Open(file)
		if e != nil {
			return c, bad
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 65537))
		if e != nil {
			return c, bad
		}
		if _, e = parser.Mapping(string(b)); e != nil {
			return c, bad
		}
		d := yaml.NewDecoder(strings.NewReader(string(b)))
		d.KnownFields(true)
		if d.Decode(&c) != nil || c.Version != 1 {
			return c, bad
		}
	}
	if profile != "" {
		c.Profile = profile
	}
	if fail != "" {
		c.Fail = fail
	}
	if c.Profile != "standard" && c.Profile != "claude-code" && c.Profile != "codex" || c.Fail != "error" && c.Fail != "warning" {
		return c, bad
	}
	l := c.Limits
	if l.Depth < 1 || l.Depth > 128 || l.Files < 1 || l.Files > 100000 || l.Bytes < 1 || l.Bytes > 8388608 {
		return c, bad
	}
	if len(c.Exclude) > 128 || len(c.Aliases) > 64 || len(c.Custom) > 128 {
		return c, bad
	}
	for _, g := range c.Exclude {
		if !doublestar.ValidatePattern(g) || g == "" || strings.ContainsAny(g, "{}") || len(g) > 512 {
			return c, bad
		}
	}
	for k, v := range c.Aliases {
		if len(k) < 2 || !strings.HasSuffix(k, "/") || !Local(k) || !Local(v) || strings.ContainsAny(k, " \n\t") {
			return c, bad
		}
	}
	// Only literal paths relative to the policy root. Never expand globs or aliases.
	validDoc := func(p string) bool {
		return Local(p) && filepath.ToSlash(filepath.Clean(p)) == p && !strings.HasPrefix(p, "~") && !strings.ContainsAny(p, "\\#%?*[]{}$<>`…\r\n") &&
			(strings.HasSuffix(p, ".md") || strings.HasSuffix(p, ".inc") || strings.HasSuffix(p, ".markdown"))
	}
	total := 0
	for source, targets := range c.Instructions {
		total += len(targets)
		if !validDoc(source) || len(targets) == 0 || total > 256 {
			return c, bad
		}
		for _, target := range targets {
			if !validDoc(target) {
				return c, bad
			}
		}
	}
	c.Registry = rules.New(c.Profile)
	codex, claude := rules.New("codex"), rules.New("claude-code")
	for _, r := range c.Custom {
		if !id.MatchString(r.ID) || c.Registry[r.ID].ID != "" || codex[r.ID].ID != "" || claude[r.ID].ID != "" || strings.HasPrefix(r.ID, "SPEC_") || r.Target != "body" || r.Match != "required" && r.Match != "forbidden" || r.Pattern == "" || !level(r.Severity) || r.Message == "" {
			return c, bad
		}
		c.Registry[r.ID] = model.Rule{ID: r.ID, Category: "project", Severity: r.Severity, Source: "project config", Message: r.Message, Suggestion: "Check the " + r.Match + " body literal in project policy."}
	}
	for k, v := range c.Rules {
		r, ok := c.Registry[k]
		if !ok || v.Severity == "" && v.Max == nil {
			return c, bad
		}
		if v.Severity != "" {
			if !level(v.Severity) || r.Category == "spec" && v.Severity != "error" {
				return c, bad
			}
			r.Severity = v.Severity
			c.Registry[k] = r
		}
		if v.Max != nil && (*v.Max < 1 || k != "QUALITY_BODY_LINES" && k != "QUALITY_BODY_TOKENS" && k != "REF_DEPTH") {
			return c, bad
		}
	}
	seen := map[string]bool{}
	for _, s := range c.Suppress {
		if !fingerprint.MatchString(s.Fingerprint) || seen[s.Fingerprint] {
			return c, ErrFingerprint
		}
		seen[s.Fingerprint] = true
		if c.Registry[s.ID].ID == "" || !Local(s.Path) || s.Line < 0 || strings.TrimSpace(s.Reason) == "" {
			return c, bad
		}
	}
	return c, nil
}

func (c Config) Max(k string, fallback int) int {
	if n := c.Rules[k].Max; n != nil {
		return *n
	}
	return fallback
}

func (c Config) Skip(path string) bool {
	for _, g := range c.Exclude {
		if doublestar.MatchUnvalidated(g, path) {
			return true
		}
	}
	return false
}
