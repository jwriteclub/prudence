// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jwriteclub/prudence/internal/semantic"
)

// relevelFunc level-checks the specification again with every reference to
// each key definition redirected to its value (semantic.Releveler.Relevel).
type relevelFunc func(redirect map[uint64]uint64) (*semantic.Relevelled, error)

// levelBounds holds, per cfg directive, the highest level at which TLC can
// evaluate the definition it names: INIT, an invariant, a state constraint
// and VIEW are evaluated on one state, NEXT and an action constraint on a
// pair of states, SYMMETRY, a postcondition and a _PERIODIC hook with no
// state at all.
var levelBounds = map[string]int{
	"INIT": 1, "INVARIANT": 1, "CONSTRAINT": 1, "VIEW": 1,
	"NEXT": 2, "ACTION_CONSTRAINT": 2,
	"SYMMETRY": 0, "POSTCONDITION": 0, // TLC 2026.11.15 evaluates a postcondition with no state
	"_PERIODIC": 0, // ModelChecker.doPeriodicWork and Simulator evaluate it with Tool.eval(expr): no state
	// TLC tracks a _POSSIBLE predicate as a state constraint or, from action level up as written, an action
	// constraint (SpecProcessor.processConfigPossible), so an override must not move it out of the state class.
	"_POSSIBLE": 1,
}

// relevelOverrides level-checks the specification again with the overrides
// of definitions applied, since a replacement can pass a parameter's level
// through where its target ignores it (raising the level of a call) or allow
// a lower level for an argument, and with every override that raises a
// declaration's level applied, since the declaration then has the
// replacement's level at every use (an INSTANCE substitution of it
// included), never its declared one.
//
// TLC itself never level-checks the replacement: it evaluates it at every
// use of the target. Its static decisions still read SANY's levels of the
// specification as written, and evaluation fails where a primed variable or
// a variable is read without the state that binds it. So the override is
// refused when the redirected specification fails SANY's level check, when
// a raised level exceeds what a cfg directive's context can evaluate (F(x')
// in INIT, TestOverrideParameterLevels cases Lv2, W4, W10; F(x') in an invariant, W7), when an ASSUME
// stops being constant, and when a raised level moves a conjunct of a
// SPECIFICATION or PROPERTY to another class (state, action, temporal; case
// W11), since TLC splits those by the levels as written. A raised level
// anywhere else changes nothing TLC decides (W3, W6, W8, W9, W12, Lv).
//
// Raising a declaration's level is itself accepted, as TLC accepts it: the
// redirected check skips SANY's rule that a substitution for a declaration
// stays within the declaration's level (semantic.Releveler.Relevel), so an
// instance whose parameter forwards the overridden declaration follows the
// replacement. Every check above still applies to the result: a use that the
// raised level makes ill-formed (a prime of an action, an action in an
// ASSUME of the root module's context, an action in INIT) is refused.
//
// Nothing changes when each replacement has its target's level, parameter
// weights and maximum argument levels; a replacement of a declaration that
// does not raise its level keeps the declaration's level at its uses. SANY's checker cannot level a
// replacement that reaches its target's uses again: on a cycle through the
// override (markRecursive marked the replacement RECURSIVE) the levels stay
// as written, as a consumer reads a RECURSIVE definition's level, and
// through a LET INSTANCE of the target's module the override is refused.
//
// The graph takes the new levels when the overrides are applied, so they
// match the references; unapplied, it keeps SANY's levels as written.
func relevelOverrides(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, root *semantic.ResolvedNode, kept []Directive, overrides []Override, retarget map[uint64]uint64, apply bool, relevel relevelFunc) error {
	redirect := map[uint64]uint64{}
	var names []string
	for _, o := range overrides {
		t, def := nodes[o.Target], nodes[o.Definition]
		if t == nil {
			continue
		}
		raises := t.Kind != "definition" && t.Level != nil && def != nil && def.Level != nil && *def.Level > *t.Level
		if t.Kind == "definition" || raises {
			redirect[o.Target] = o.Definition
			names = append(names, o.Name+" <- "+o.Override)
		}
	}
	if len(redirect) == 0 {
		return nil
	}
	refuse := func(why string) error {
		return fmt.Errorf("cfg override %s: %s", strings.Join(names, ", "), why)
	}
	if relevel == nil {
		return refuse("the levels with the override applied cannot be checked")
	}
	r, err := relevel(redirect)
	if err != nil {
		return refuse(fmt.Sprintf("level check with the override applied: %v", err))
	}
	// A declaration's replacement can itself rise through another redirect;
	// the declaration then rises with it, so redirect it too and check again.
	for !r.Unchanged && len(r.Errors) == 0 {
		grew := false
		for _, o := range overrides {
			t := nodes[o.Target]
			if _, done := redirect[o.Target]; done || t == nil || t.Kind == "definition" || t.Level == nil {
				continue
			}
			if now, ok := r.Levels[o.Definition]; ok && now > *t.Level {
				redirect[o.Target] = o.Definition
				names = append(names, o.Name+" <- "+o.Override)
				grew = true
			}
		}
		if !grew {
			break
		}
		if r, err = relevel(redirect); err != nil {
			return refuse(fmt.Sprintf("level check with the override applied: %v", err))
		}
	}
	if r.Unchanged {
		return nil
	}
	if len(r.Errors) > 0 {
		return refuse("the specification with the override applied fails SANY's level check: " + r.Errors[0])
	}
	levels := func(id uint64) (old, now int, ok bool) {
		n := nodes[id]
		if n == nil || n.Level == nil {
			return 0, 0, false
		}
		now, ok = r.Levels[id]
		return *n.Level, now, ok
	}
	if root != nil {
		for _, d := range kept {
			id := root.Symbols[d.Name]
			if to, ok := retarget[id]; ok {
				id = to
			}
			if bound, ok := levelBounds[d.Kind]; ok {
				if old, now, ok := levels(id); ok && now > old && now > bound {
					return refuse(fmt.Sprintf("it raises the level of %s %s from %s to %s, above what TLC evaluates there", d.Kind, d.Name, levelName(old), levelName(now)))
				}
			}
			if d.Kind == "SPECIFICATION" || d.Kind == "PROPERTY" {
				if at, old, now, moved := movedConjunct(nodes, retarget, levels, id); moved {
					return refuse(fmt.Sprintf("it moves a conjunct of %s %s%s from %s to %s level, but TLC splits it by the levels as written", d.Kind, d.Name, at, levelName(old), levelName(now)))
				}
			}
		}
	}
	for i := range graph.Nodes {
		for _, a := range graph.Nodes[i].Assumptions {
			if old, now, ok := levels(a); ok && now > old && now > 0 {
				return refuse(fmt.Sprintf("it makes an ASSUME%s %s level", spanText(nodes[a].Span), levelName(now)))
			}
		}
	}
	if r.Reentered {
		// SANY's checker read an unfinished definition as constant, so the new
		// levels are too low where they are not exact: the checks above can
		// miss a raise but never invent one. Keep the levels as written when
		// every re-entry is a cycle through an override, whose replacement
		// markRecursive made RECURSIVE (a consumer takes a RECURSIVE
		// definition's level as written, every argument raising its
		// application's); otherwise refuse.
		plain := map[uint64]uint64{}
		for from, to := range redirect {
			if !nodes[to].Recursive {
				plain[from] = to
			}
		}
		if len(plain) > 0 {
			again, err := relevel(plain)
			if err != nil {
				return refuse(fmt.Sprintf("level check with the override applied: %v", err))
			}
			if again.Reentered {
				return refuse("the replacement changes parameter levels and reaches the target's uses again, so the levels with the override applied cannot be computed")
			}
		}
		return nil
	}
	if !apply {
		return nil
	}
	ids := make([]uint64, 0, len(r.Levels))
	for id := range r.Levels {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if n := nodes[id]; n != nil && n.Level != nil && *n.Level != r.Levels[id] {
			level := r.Levels[id]
			n.Level = &level
		}
	}
	return nil
}

// movedConjunct walks the conjuncts of the formula a SPECIFICATION or
// PROPERTY names as TLC splits it: through conjunctions, labels, the
// argument of [] and definitions without parameters. It reports the first
// one whose level class (constant or state, action, temporal) changed.
func movedConjunct(nodes map[uint64]*semantic.ResolvedNode, retarget map[uint64]uint64, levels func(uint64) (int, int, bool), from uint64) (at string, old, now int, moved bool) {
	class := func(l int) int { return max(l, 1) }
	seen := map[uint64]bool{}
	stack := []uint64{from}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := nodes[id]
		if n == nil || seen[id] {
			continue
		}
		seen[id] = true
		if o, c, ok := levels(id); ok && class(o) != class(c) {
			return spanText(n.Span), o, c, true
		}
		switch n.Kind {
		case "definition":
			if nodeArity(n) == 0 && !n.Recursive {
				stack = append(stack, n.Body)
			}
		case "label", "let", "substIn":
			stack = append(stack, n.Body)
		case "apply":
			op := n.Operator
			if to, ok := retarget[op]; ok {
				op = to
			}
			switch o := nodes[op]; {
			case o == nil:
			case o.Kind == "builtin" && (o.Name == "\\land" || o.Name == "$ConjList" || o.Name == "[]"):
				stack = append(stack, n.Args...)
			case o.Kind == "definition" && len(n.Args) == 0:
				stack = append(stack, op)
			}
		}
	}
	return "", 0, 0, false
}

func levelName(l int) string {
	switch l {
	case 0:
		return "constant"
	case 1:
		return "state"
	case 2:
		return "action"
	default:
		return "temporal"
	}
}

func spanText(s *semantic.SourceSpan) string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf(" at %s:%d:%d", s.Source, s.Start[0], s.Start[1])
}
