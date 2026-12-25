package parser

import (
	"regexp"
	"slices"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var fence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
var command = regexp.MustCompile("(?i)(?:^|[ \x60])(?:run|execute|through|via|bash|sh|node|python3?|ruby|php) +[\x60'\"]?$")

// Plain resource paths in prose can be illustrative. Follow existing
// files, but require an explicit command before reporting a missing script.
var resourcePath = regexp.MustCompile(`(^|[ \t\x60'"]|<this skill\x27s directory>/)((?:\./)?(scripts|references|assets)[/\\][^\s\x60'"()]+)`)

var siblingDocument = regexp.MustCompile(`\x60([A-Za-z0-9_-]+\.md)\x60`)

func Markdown(s string, start int, aliases []string, emit model.Emit) []model.Link {
	b := []byte(s)
	root := goldmark.New().Parser().Parse(text.NewReader(b))
	var out []model.Link
	var offsets []int
	var marker string
	var opening int
	for l := range strings.SplitAfterSeq(s, "\n") {
		line := start + len(offsets)
		off := 0
		if len(offsets) > 0 {
			off = offsets[len(offsets)-1]
		}
		offsets = append(offsets, off+len(l))
		l = strings.TrimRight(l, "\r\n")
		if m := fence.FindStringSubmatch(l); m != nil {
			if marker == "" && (m[1][0] != '`' || !strings.Contains(m[2], "`")) {
				marker = m[1]
				opening = line
			} else if strings.HasPrefix(m[1], marker) && strings.TrimSpace(m[2]) == "" {
				marker = ""
			}
			continue
		}
		for _, m := range resourcePath.FindAllStringSubmatchIndex(l, -1) {
			before := l[:m[4]]
			target := strings.TrimRight(l[m[4]:m[5]], ".,;:")
			explicit := l[m[6]:m[7]] == "scripts" && (command.MatchString(before) || strings.TrimSpace(before) == "" || marker != "")
			out = append(out, model.Link{SkillRelative: true, Mention: !explicit, Target: target, Line: line})
		}
		if marker == "" {
			for _, m := range siblingDocument.FindAllStringSubmatch(l, -1) {
				out = append(out, model.Link{Target: m[1], Line: line, Mention: true})
			}
		}
		for _, prefix := range aliases {
			rest := l
			for {
				a, z, ok := strings.Cut(rest, prefix)
				if !ok {
					break
				}
				rest = z
				if a != "" && !strings.ContainsRune(" \t`(>[\"'*", rune(a[len(a)-1])) {
					continue
				}
				end := strings.IndexAny(z, " \t`)]\"',;|")
				if end >= 0 {
					z = z[:end]
				}
				if z != "" {
					out = append(out, model.Link{Target: prefix + strings.TrimRight(z, ".:"), Line: line})
				}
			}
		}
	}
	if marker != "" {
		emit("QUALITY_MARKDOWN_FENCE", opening, 0, "")
	}
	_ = ast.Walk(root, func(n ast.Node, in bool) (ast.WalkStatus, error) {
		if !in {
			return ast.WalkContinue, nil
		}
		var target string
		switch x := n.(type) {
		case *ast.Link:
			target = string(x.Destination)
		case *ast.Image:
			target = string(x.Destination)
		case *ast.AutoLink:
			target = string(x.URL(b))
		default:
			return ast.WalkContinue, nil
		}
		line := 0
		// Code spans and emphasis wrap the text carrying the source offset.
		child := n.FirstChild()
		for child != nil && child.FirstChild() != nil {
			child = child.FirstChild()
		}
		if child, ok := child.(*ast.Text); ok {
			idx, _ := slices.BinarySearch(offsets, child.Segment.Start+1)
			line = start + idx
		}
		out = append(out, model.Link{Target: target, Line: line})
		return ast.WalkContinue, nil
	})
	return out
}
