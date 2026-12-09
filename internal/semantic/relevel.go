// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	stdcontext "context"
	"fmt"
	"slices"
)

// nodeLevel is the level the resolved graph records for node: a declaration's
// own level, else the level checker's, else a builtin's precomputed level.
func nodeLevel(checker *levelChecker, node levelNode) (*int, error) {
	if v, ok := node.(*opDeclNode); ok {
		level := v.levels.level
		return &level, nil
	}
	if s := checker.states[node]; s != nil && s.checked > 0 {
		v := s.level
		switch node.(type) {
		case *labelNode, *assumeNode:
			// tla2sany's LabelNode and AssumeNode take their level from
			// their body; the checker keeps it there, not on the node.
			d, err := checker.data(node)
			if err != nil {
				return nil, err
			}
			v = d.level
		}
		return &v, nil
	}
	if v, ok := node.(*builtinOpDefNode); ok && v.levels.checked > 0 {
		level := v.levels.level
		return &level, nil
	}
	return nil, nil
}

// Releveler level-checks the semantic tree behind a resolved graph again
// with operator references redirected, as a cfg override redirects them.
type Releveler struct {
	ctx      stdcontext.Context
	maxDepth int
	graph    checkedGraph
	queue    []levelNode
}

// Relevelled is the outcome of Releveler.Relevel.
type Relevelled struct {
	// Levels holds the level of every graph node that has one, by node ID.
	Levels map[uint64]int
	// Errors holds the level errors SANY's level checker reports for the
	// redirected tree, rendered as "module:line:column: message".
	Errors []string
	// Unchanged is true when every redirected pair has the same level, the
	// same parameter weights and the same maximum argument levels, so the
	// levels cannot change; Levels and Errors are then empty.
	Unchanged bool
	// Reentered is true when the redirect made the level checker re-enter a
	// definition that is not RECURSIVE (a replacement that reaches its
	// target's uses again, possibly through a LET INSTANCE of their module).
	// SANY's checker then reads the unfinished definition as constant, so
	// Levels is not reliable.
	Reentered bool
}

// Relevel runs SANY's level checker over every module again, in dependency
// order, with each application of and operator argument naming a definition
// or declaration whose node ID is a key of redirect naming the definition
// redirect maps it to instead. The key must be a user definition or a
// declaration, the value a user definition of equal arity. As SANY does, it
// stops after the first module that reports an error. The tree is restored
// before Relevel returns, so it may be called more than once.
//
// A redirected declaration takes the level of its replacement wherever it is
// used, an INSTANCE substitution of it included: SANY's check that an
// expression substituted for a declaration of a non-constant module is of at
// most the declaration's level is skipped for an expression whose level as
// written met it, so only a level the redirect raised passes. Every other
// check stays, among them the levels a substituted parameter's uses allow
// (a prime, ENABLED, an operator argument), so the levels of the
// instantiated definitions follow the replacement and a use the raised level
// makes ill-formed is still reported.
func (r *Releveler) Relevel(redirect map[uint64]uint64) (*Relevelled, error) {
	if r == nil || r.graph.identity == nil {
		return nil, fmt.Errorf("no semantic tree to level-check")
	}
	defs := map[uint64]*userOpDefNode{}
	decls := map[uint64]*opDeclNode{}
	for _, n := range r.queue {
		switch d := n.(type) {
		case *userOpDefNode:
			defs[d.levelHeader().identity] = d
		case *opDeclNode:
			decls[d.levelHeader().identity] = d
		}
	}
	to := make(map[uint64]*userOpDefNode, len(redirect))
	same := true
	for from, id := range redirect {
		dst := defs[id]
		var src leafNode
		if d := defs[from]; d != nil {
			src = d
		} else if d := decls[from]; d != nil {
			src = d
			same = false // a declaration has no checked state to compare; level the redirect fully
		}
		if src == nil || dst == nil {
			return nil, fmt.Errorf("redirect %d -> %d does not join a definition or declaration to a definition", from, id)
		}
		if nodeArity(src) != nodeArity(dst) {
			return nil, fmt.Errorf("redirect %d -> %d changes the arity", from, id)
		}
		to[from] = dst
	}
	for from, dst := range to {
		if d := defs[from]; d != nil {
			same = same && sameLevels(r.graph.checker.states[d], r.graph.checker.states[dst])
		}
	}
	if same {
		return &Relevelled{Unchanged: true}, nil
	}
	type swap struct {
		at  *leafNode
		was leafNode
	}
	var undo []swap
	defer func() {
		for _, s := range undo {
			*s.at = s.was
		}
	}()
	retarget := func(at *leafNode) {
		var id uint64
		switch d := (*at).(type) {
		case *userOpDefNode:
			id = d.levelHeader().identity
		case *opDeclNode:
			id = d.levelHeader().identity
		default:
			return
		}
		if dst := to[id]; dst != nil {
			undo = append(undo, swap{at, *at})
			*at = dst
		}
	}
	for _, n := range r.queue {
		switch v := n.(type) {
		case *opApplNode:
			retarget(&v.operator)
		case *opArgNode:
			retarget(&v.operator)
		}
	}
	checker, err := newLevelChecker(r.ctx, r.graph.identity, r.maxDepth, checkWorkLimit)
	if err != nil {
		return nil, err
	}
	checker.active = map[any]bool{}
	checker.asWritten = r.graph.checker
	out := &Relevelled{Levels: map[uint64]int{}}
	for _, m := range r.graph.modules {
		if _, err := checker.check(m, 1); err != nil {
			return nil, err
		}
		if !checker.errors.Success() {
			break
		}
	}
	out.Reentered = checker.reentered
	for _, d := range checker.errors.Messages() {
		if d.Code.Severity != Error {
			continue
		}
		msg, err := d.Render()
		if err != nil {
			return nil, err
		}
		out.Errors = append(out.Errors, fmt.Sprintf("%s:%d:%d: %s", d.Location.Name, d.Location.BeginLine, d.Location.BeginColumn, msg))
	}
	for _, n := range r.queue {
		level, err := nodeLevel(checker, n)
		if err != nil {
			return nil, err
		}
		if level != nil {
			out.Levels[n.levelHeader().identity] = *level
		}
	}
	return out, nil
}

// sameLevels reports whether two checked definitions level every application
// alike: the same level, parameter weights, maximum argument levels,
// operator-argument bounds and operator-argument conditions.
func sameLevels(a, b *levelState) bool {
	if a == nil || b == nil || a.checked == 0 || b.checked == 0 {
		return false
	}
	return a.level == b.level && slices.Equal(a.weights, b.weights) && slices.Equal(a.maxLevels, b.maxLevels) &&
		slices.EqualFunc(a.minMax, b.minMax, slices.Equal[[]int]) &&
		slices.EqualFunc(a.conditions, b.conditions, func(x, y [][]bool) bool { return slices.EqualFunc(x, y, slices.Equal[[]bool]) })
}
