package parser

import (
	"errors"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

var ErrInvalid = errors.New("invalid or unsupported YAML")

func Mapping(s string) (*yaml.Node, error) {
	if len(s) > 65536 {
		return nil, ErrInvalid
	}
	var n, extra yaml.Node
	d := yaml.NewDecoder(strings.NewReader(s))
	if d.Decode(&n) != nil || d.Decode(&extra) != io.EOF || len(n.Content) != 1 || n.Content[0].Kind != yaml.MappingNode || !safe(&n, 0) {
		return nil, ErrInvalid
	}
	return n.Content[0], nil
}

func safe(n *yaml.Node, depth int) bool {
	if depth > 20 || n.Anchor != "" || n.Kind == yaml.AliasNode || n.Style&yaml.TaggedStyle != 0 {
		return false
	}
	seen := map[string]bool{}
	for i, v := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			if v.Tag != "!!str" || seen[v.Value] {
				return false
			}
			seen[v.Value] = true
		}
		if !safe(v, depth+1) {
			return false
		}
	}
	return true
}

func Fields(n *yaml.Node) map[string]*yaml.Node {
	m := map[string]*yaml.Node{}
	if n != nil && n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			m[n.Content[i].Value] = n.Content[i+1]
		}
	}
	return m
}

type Document struct {
	Header, Body string
	Start        int
	Meta         *yaml.Node
}

func Parse(s string) Document {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if strings.HasPrefix(s, "---\n") {
		offset, lineNo := 4, 2
		for line := range strings.SplitAfterSeq(s[4:], "\n") {
			if strings.TrimSuffix(line, "\n") == "---" {
				end := offset + len(line)
				m, _ := Mapping(s[4:offset])
				return Document{Header: s[:end], Body: s[end:], Start: lineNo + 1, Meta: m}
			}
			lineNo++
			offset += len(line)
		}
	}
	return Document{Body: s, Start: 1}
}
