package rules

import (
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// Additional evidence for the lexical scanner. Never execute or expand a word.
// Unsupported syntax and large scripts retain the ordinary line-level checks.
type shellLine struct {
	test, data, cleanup, reclaim bool
}

var testFunction = regexp.MustCompile(`(^|_)(self_?test|tests?|fixtures?)(_|$)`)
var quotedVariable = regexp.MustCompile(`^"\$([a-zA-Z_]\w*)"$`)
var timeoutTest = regexp.MustCompile(`^(?:\[\[?|\(\()\s*"?\$?[a-zA-Z_]\w*"?\s*(?:-gt|-ge|>=?)\s*\d+\s*(?:\]\]?|\)\))$`)
var escapedExample = regexp.MustCompile(`\\\x60[^\x60]*\\\x60`)

func cleanupLine(line, name string) bool {
	v := `"$` + name + `"`
	line = strings.TrimPrefix(line, "[[ -n "+v+" ]] && ")
	line = strings.TrimPrefix(line, "[[ -z "+v+" ]] || ")
	return line == "rm -rf "+v || line == "rm -rf -- "+v
}

// Keep warnings for pipelines and commands nested in arbitrary consumers.
func dataContext(stack []syntax.Node) bool {
	for _, parent := range stack[:len(stack)-1] {
		switch n := parent.(type) {
		case *syntax.BinaryCmd:
			if n.Op == syntax.Pipe || n.Op == syntax.PipeAll {
				return false
			}
		case *syntax.CallExpr:
			if len(n.Args) == 0 || n.Args[0].Lit() != "report" {
				return false
			}
		case *syntax.ProcSubst:
			return false
		}
	}
	return true
}

func escapedFixture(call *syntax.CallExpr, line string) bool {
	if len(call.Args) != 0 || len(call.Assigns) != 1 || call.Pos().Line() != call.End().Line() {
		return false
	}
	value := call.Assigns[0].Value
	if value == nil || len(value.Parts) != 1 {
		return false
	}
	q, ok := value.Parts[0].(*syntax.DblQuoted)
	if !ok {
		return false
	}
	for _, part := range q.Parts {
		switch n := part.(type) {
		case *syntax.Lit:
		case *syntax.ParamExp:
			if n.Exp != nil || n.Index != nil || n.Repl != nil || n.Slice != nil {
				return false
			}
		default:
			return false
		}
	}
	return scriptRisk.Pattern.MatchString(escapedExample.FindString(line)) && len(scriptRisk.Pattern.FindAllStringIndex(line, 2)) == 1
}

func shellEvidence(src string) map[int]shellLine {
	if len(src) > 1<<20 || strings.Count(src, "\n") > 65535 {
		return nil
	}
	lines := strings.Split(src, "\n")
	for _, line := range lines {
		if len(line) > 16384 {
			return nil
		}
	}
	tree, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(src), "")
	if err != nil {
		return nil
	}
	result := map[int]shellLine{}
	type cleanupSite struct {
		fn, name string
		line     int
	}
	var sites []cleanupSite
	traps := map[string]string{}
	writes := map[string]int{}
	definitions := map[string]int{}
	var functions []string
	var stack []syntax.Node
	truncated := false
	text := func(n syntax.Node) string {
		start, end := n.Pos().Offset(), n.End().Offset()
		if end < start || int(end) > len(src) {
			return ""
		}
		return src[start:end]
	}
	syntax.Walk(tree, func(node syntax.Node) bool {
		if node == nil {
			if _, ok := stack[len(stack)-1].(*syntax.FuncDecl); ok {
				functions = functions[:len(functions)-1]
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 256 {
			truncated = true
			return false
		}
		stack = append(stack, node)
		switch n := node.(type) {
		case *syntax.FuncDecl:
			functions = append(functions, n.Name.Value)
			definitions[n.Name.Value]++
		case *syntax.Assign:
			if n.Name != nil && !n.Naked && !emptyAssignment(n) {
				writes[n.Name.Value]++
			}
		case *syntax.WhileClause:
			for _, line := range lockReclaims(n, text) {
				ctx := result[line]
				ctx.reclaim = true
				result[line] = ctx
			}
		case *syntax.CallExpr:
			line := int(n.Pos().Line())
			ctx := result[line]
			for _, fn := range functions {
				if testFunction.MatchString(fn) {
					ctx.test = true
					break
				}
			}
			if len(n.Args) == 0 {
				if ctx.test && dataContext(stack) && text(n) == strings.TrimSpace(lines[line-1]) && escapedFixture(n, lines[line-1]) {
					ctx.data = true
				}
				result[line] = ctx
				break
			}
			result[line] = ctx
			cmd := n.Args[0].Lit()
			if cmd == "trap" && len(n.Args) == 3 && line > 1 && (n.Args[2].Lit() == "EXIT" || n.Args[2].Lit() == "RETURN") {
				prev := strings.TrimSpace(lines[line-2])
				if m := tempAssignment.FindStringSubmatch(prev); m != nil && !strings.HasPrefix(prev, "local ") {
					traps[n.Args[1].Lit()] = m[1]
				}
			}
			if cmd == "rm" && len(functions) > 0 {
				if m := quotedVariable.FindStringSubmatch(text(n.Args[len(n.Args)-1])); m != nil && cleanupLine(strings.TrimSpace(lines[line-1]), m[1]) {
					sites = append(sites, cleanupSite{functions[len(functions)-1], m[1], line})
				}
			}
			if ctx.test && dataContext(stack) && (cmd == "printf" || cmd == "echo" || cmd == "report" || cmd == "finding" || cmd == "jq" || strings.HasPrefix(cmd, "assert") || strings.HasPrefix(cmd, "expect")) {
				for _, arg := range n.Args[1:] {
					for _, part := range arg.Parts {
						q, ok := part.(*syntax.SglQuoted)
						if !ok || q.Pos().Line() != q.End().Line() || !scriptRisk.Pattern.MatchString(q.Value) {
							continue
						}
						i := int(q.Pos().Line())
						if len(scriptRisk.Pattern.FindAllStringIndex(lines[i-1], 2)) == 1 {
							item := result[i]
							item.data = true
							result[i] = item
						}
					}
				}
			}
		}
		return true
	})
	if truncated {
		return nil
	}
	for _, site := range sites {
		if definitions[site.fn] == 1 && writes[site.name] == 1 && traps[site.fn] == site.name {
			ctx := result[site.line]
			ctx.cleanup = true
			result[site.line] = ctx
		}
	}
	return result
}

func emptyAssignment(a *syntax.Assign) bool {
	if a.Array != nil || a.Append {
		return false
	}
	if a.Value == nil {
		return true
	}
	if len(a.Value.Parts) != 1 {
		return false
	}
	switch q := a.Value.Parts[0].(type) {
	case *syntax.SglQuoted:
		return q.Value == ""
	case *syntax.DblQuoted:
		return len(q.Parts) == 0
	}
	return false
}

// Only the same literal operand in a mkdir retry loop and a direct,
// numeric-only removal branch warrants the more specific diagnostic.
func lockReclaims(loop *syntax.WhileClause, text func(syntax.Node) string) []int {
	if len(loop.Cond) != 1 || loop.Until == loop.Cond[0].Negated {
		return nil
	}
	acquire, ok := loop.Cond[0].Cmd.(*syntax.CallExpr)
	if !ok || len(acquire.Args) < 2 || acquire.Args[0].Lit() != "mkdir" {
		return nil
	}
	lock := text(acquire.Args[len(acquire.Args)-1])
	var hits []int
	for _, stmt := range loop.Do {
		var guard, action *syntax.Stmt
		switch n := stmt.Cmd.(type) {
		case *syntax.BinaryCmd:
			if n.Op != syntax.AndStmt {
				continue
			}
			guard, action = n.X, n.Y
		case *syntax.IfClause:
			if len(n.Cond) != 1 || len(n.Then) != 1 {
				continue
			}
			guard, action = n.Cond[0], n.Then[0]
		default:
			continue
		}
		remove, ok := action.Cmd.(*syntax.CallExpr)
		if !ok || len(remove.Args) < 3 || remove.Args[0].Lit() != "rm" || text(remove.Args[len(remove.Args)-1]) != lock {
			continue
		}
		if guard.Cmd != nil && !guard.Negated && timeoutTest.MatchString(text(guard.Cmd)) && scriptRisk.Pattern.MatchString(text(remove)) {
			hits = append(hits, int(remove.Pos().Line()))
		}
	}
	return hits
}
