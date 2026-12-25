package checker

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
)

type edge struct {
	target string
	line   int
}

// Tarjan's algorithm groups mutually reachable documents once per input.
// A group's representative edge always belongs to a cycle.
func (s *scan) reportCycles() {
	type state struct {
		index, low int
		stacked    bool
	}
	states := make(map[string]*state)
	var stack []string
	var visit func(string)
	visit = func(p string) {
		i := len(states)
		v := &state{i, i, true}
		states[p] = v
		stack = append(stack, p)
		for _, e := range s.edges[p] {
			w := states[e.target]
			if w == nil {
				visit(e.target)
				v.low = min(v.low, states[e.target].low)
			} else if w.stacked {
				v.low = min(v.low, w.index)
			}
		}
		if v.low != i {
			return
		}
		size := 0
		for {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			states[n].stacked = false
			states[n].low = i
			size++
			if n == p {
				break
			}
		}
		for _, e := range s.edges[p] {
			if states[e.target].low == i {
				s.emit(p)("REF_CYCLE", e.line, 0, fmt.Sprintf("Group size: %d. This link leads to %s.", size, filepath.ToSlash(e.target)))
				break
			}
		}
	}
	for _, p := range slices.Sorted(maps.Keys(s.edges)) {
		if states[p] == nil {
			visit(p)
		}
	}
}
