// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"fmt"

	"github.com/jwriteclub/prudence/internal/semantic"
)

// Override records one resolved `CONSTANT Name <- Definition` substitution.
// Target is the replaced constant or definition node and Definition the root
// definition every former use of Target now references.
type Override struct {
	Name       string `json:"name"`
	Override   string `json:"override"`
	Target     uint64 `json:"target"`
	Definition uint64 `json:"definition"`
	// Module and Scope name the module M of a `CONSTANT Name <-[M] Override`
	// and its module node; both are empty for a root override. A scoped
	// override yields one record per definition it replaces (see
	// scopedTargets), each with that definition's own name.
	Module string              `json:"module,omitempty"`
	Scope  uint64              `json:"scope,omitempty"`
	Span   semantic.SourceSpan `json:"span"`
}

func overrideError(d Directive, why string) error {
	return fmt.Errorf("%s:%d:%d: cfg override %s <- %s: %s", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name, d.Override, why)
}

func nodeArity(n *semantic.ResolvedNode) int {
	if n.Arity != nil {
		return *n.Arity
	}
	return len(n.Params)
}

// resolveOverrides applies TLC's cfg substitutions to the graph and splits
// the directives a consumer must not see from the rest.
//
// TLC (SpecProcessor) attaches the root definition D to the node of C and
// rebinds the root name C to D, so every use of that node evaluates D. The
// graph gets the same effect by retargeting each operator reference from C
// to D and the root symbol C to D; a consumer then sees an ordinary
// definition. Shapes whose TLC meaning depends on evaluation details are
// refused: chained or repeated overrides, an arity change, and a replacement
// that can raise the level of a use of its target (node levels would become
// stale).
//
// With apply false the overrides are validated and recorded the same way but
// the graph and the root symbols are left as parsed, apart from the recursive
// mark of a cycle through an override. A consumer that applies the overrides
// itself reads an INSTANCE substitution before the override, as TLC does.
func resolveOverrides(graph *semantic.ResolvedGraph, directives []Directive, apply bool) (kept []Directive, overrides []Override, ignored []Directive, err error) {
	kept = []Directive{}
	nodes := make(map[uint64]*semantic.ResolvedNode, len(graph.Nodes))
	for i := range graph.Nodes {
		nodes[graph.Nodes[i].ID] = &graph.Nodes[i]
	}
	root := nodes[graph.Root]
	assigned := map[string]bool{}
	replaced := map[string]bool{}
	for _, d := range directives {
		if d.Kind != "CONSTANT" || d.Module != "" {
			continue
		}
		if d.Override == "" {
			assigned[d.Name] = true
		} else if replaced[d.Name] {
			return nil, nil, nil, overrideError(d, "repeated override")
		} else {
			replaced[d.Name] = true
		}
	}
	if root != nil {
		for _, d := range directives {
			names := []string{d.Name, d.Override}
			if d.Module != "" {
				// The left side of <-[M] names a definition of M, not of the root.
				names = names[1:]
			}
			for _, name := range names {
				if n := nodes[root.Symbols[name]]; name != "" && n != nil && n.Kind == "theoremDefinition" {
					return nil, nil, nil, fmt.Errorf("%s:%d:%d: cfg names theorem %s, whose statement is not exported", d.Span.Source, d.Span.Start[0], d.Span.Start[1], name)
				}
			}
		}
	}
	retarget := map[uint64]uint64{}
	scoped := map[uint64]bool{}
	var pending []Directive // module-scoped overrides, resolved after the root ones
	for _, d := range directives {
		switch {
		case d.Kind == "CONSTANT" && d.Override != "" && d.Module != "":
			pending = append(pending, d)
		case d.Kind == "ALIAS":
			// ALIAS only reshapes the states of a printed error trace.
			if root == nil || nodes[root.Symbols[d.Name]] == nil || nodes[root.Symbols[d.Name]].Kind != "definition" {
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: ALIAS %s is not a root definition", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			}
			ignored = append(ignored, d)
		case d.Kind == "CONSTANT" && d.Override != "":
			if root == nil {
				return nil, nil, nil, overrideError(d, "graph has no root module")
			}
			if assigned[d.Name] {
				return nil, nil, nil, overrideError(d, "name also has a value assignment")
			}
			if d.Name == d.Override || replaced[d.Override] {
				return nil, nil, nil, overrideError(d, "chained overrides are unsupported")
			}
			target, definition := nodes[root.Symbols[d.Name]], nodes[root.Symbols[d.Override]]
			if target == nil || (target.Kind != "constant" && target.Kind != "definition") {
				return nil, nil, nil, overrideError(d, "left side is not a constant or definition of the root module")
			}
			if definition == nil || definition.Kind != "definition" {
				return nil, nil, nil, overrideError(d, "right side is not a definition of the root module")
			}
			if nodeArity(target) != nodeArity(definition) {
				return nil, nil, nil, overrideError(d, fmt.Sprintf("arity %d replaced by arity %d", nodeArity(target), nodeArity(definition)))
			}
			if err := levelCheck(d, target, definition); err != nil {
				return nil, nil, nil, err
			}
			if _, dup := retarget[target.ID]; dup {
				return nil, nil, nil, overrideError(d, "repeated override")
			}
			retarget[target.ID] = definition.ID
			overrides = append(overrides, Override{Name: d.Name, Override: d.Override, Target: target.ID, Definition: definition.ID, Span: d.Span})
		default:
			kept = append(kept, d)
		}
	}
	// A root override sets the tool object of the definition node itself, which TLC's lookup reads before the
	// body's, so it wins over a scoped override for that node; the scoped one still reaches the other copies.
	rootTargets := make(map[uint64]bool, len(retarget))
	for id := range retarget {
		rootTargets[id] = true
	}
	for _, d := range pending {
		records, err := scopedOverride(graph, nodes, root, d, rootTargets)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, o := range records {
			if _, dup := retarget[o.Target]; dup {
				return nil, nil, nil, overrideError(d, fmt.Sprintf("definition %s is replaced twice", o.Name))
			}
			retarget[o.Target] = o.Definition
			scoped[o.Target] = true
		}
		overrides = append(overrides, records...)
	}
	for _, o := range overrides {
		if _, chained := retarget[o.Definition]; chained {
			return nil, nil, nil, fmt.Errorf("%s:%d:%d: cfg override %s <- %s: chained overrides are unsupported", o.Span.Source, o.Span.Start[0], o.Span.Start[1], o.Name, o.Override)
		}
	}
	if len(retarget) == 0 {
		return kept, overrides, ignored, nil
	}
	markRecursive(nodes, retarget, overrides)
	if !apply {
		return kept, overrides, ignored, nil
	}
	if err := checkInstanceScope(graph, nodes, retarget, overrides); err != nil {
		return nil, nil, nil, err
	}
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		for j := range n.Substitutions {
			if to, ok := retarget[n.Substitutions[j].Target]; ok && !forwards(nodes, n.Substitutions[j]) {
				n.Substitutions[j].Target = to
			}
		}
	}
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		if to, ok := retarget[n.Operator]; ok {
			n.Operator = to
		}
	}
	for _, o := range overrides {
		if o.Module == "" {
			root.Symbols[o.Name] = o.Definition
		}
	}
	for name, id := range root.Symbols {
		if scoped[id] {
			root.Symbols[name] = retarget[id]
		}
	}
	return kept, overrides, ignored, nil
}

// scopedOverride resolves `CONSTANT Name <-[M] Override` as TLC does
// (SpecProcessor.processConstantDefns): Name is looked up among the
// definitions of module M's context, its EXTENDS and INSTANCE imports
// included, Override among the root's, and the replacement is attached to
// the body of Name's definition, not to the definition node. TLC's lookup
// (SymbolNodeValueLookupProvider.lookup) descends a definition's body through
// SubstIn wrappers to find it, so every INSTANCE copy of the definition, in
// any module or LET, evaluates Override too. The graph therefore replaces
// each definition whose body reaches that body through substIn nodes, and
// the export records one override per replaced definition. A definition in
// shadowed (a root override's target) keeps its root override.
func scopedOverride(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, root *semantic.ResolvedNode, d Directive, shadowed map[uint64]bool) ([]Override, error) {
	if root == nil {
		return nil, overrideError(d, "graph has no root module")
	}
	var module *semantic.ResolvedNode
	for _, id := range append([]uint64{graph.Root}, graph.Modules...) {
		if m := nodes[id]; m != nil && m.Kind == "module" && m.Name == d.Module {
			module = m
			break
		}
	}
	if module == nil {
		return nil, overrideError(d, fmt.Sprintf("module %s is not in the specification", d.Module))
	}
	target := nodes[module.Symbols[d.Name]]
	if target == nil || target.Kind != "definition" || target.Body == 0 {
		// TLC replaces only operator definitions this way, never a declaration.
		return nil, overrideError(d, fmt.Sprintf("left side is not a definition of module %s", d.Module))
	}
	definition := nodes[root.Symbols[d.Override]]
	if definition == nil || definition.Kind != "definition" {
		return nil, overrideError(d, "right side is not a definition of the root module")
	}
	var records []Override
	for _, id := range scopedTargets(graph, nodes, target.Body) {
		if shadowed[id] {
			continue
		}
		n := nodes[id]
		if n.ID == definition.ID {
			return nil, overrideError(d, "the replacement is itself replaced")
		}
		if nodeArity(n) != nodeArity(definition) {
			return nil, overrideError(d, fmt.Sprintf("%s has arity %d, replaced by arity %d", n.Name, nodeArity(n), nodeArity(definition)))
		}
		if err := levelCheck(d, n, definition); err != nil {
			return nil, err
		}
		records = append(records, Override{Name: n.Name, Override: d.Override, Target: n.ID, Definition: definition.ID, Module: d.Module, Scope: module.ID, Span: d.Span})
	}
	return records, nil
}

// scopedTargets returns, in node ID order, every definition whose body is
// body or a chain of substIn nodes ending at it.
func scopedTargets(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, body uint64) []uint64 {
	var out []uint64
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		if n.Kind != "definition" {
			continue
		}
		for at := n.Body; at != 0; {
			if at == body {
				out = append(out, n.ID)
				break
			}
			wrap := nodes[at]
			if wrap == nil || wrap.Kind != "substIn" {
				break
			}
			at = wrap.Body
		}
	}
	return out
}

// levelCheck refuses a replacement that can raise the level of an expression
// that uses its target, and one whose levels the level checker did not record.
// The level of an application is the larger of the operator's own level and
// the levels of the arguments whose parameters have weight 1. TLC evaluates
// the replacement at every call site without checking levels again, so a
// higher level, or a weight of 1 where the target's is 0, would leave the
// exported levels of those call sites too low. An application of a declared
// constant operator already takes every argument's level, so only a
// definition target has weights to compare.
func levelCheck(d Directive, target, definition *semantic.ResolvedNode) error {
	for _, n := range []*semantic.ResolvedNode{target, definition} {
		if n.Level == nil {
			return overrideError(d, fmt.Sprintf("no level for %s, so the replacement's level cannot be compared", n.Name))
		}
	}
	if *definition.Level > *target.Level {
		return overrideError(d, "replacement has a higher level than its target")
	}
	if target.Kind != "definition" {
		return nil
	}
	arity := nodeArity(target)
	for _, n := range []*semantic.ResolvedNode{target, definition} {
		if len(n.Weights) != arity {
			return overrideError(d, fmt.Sprintf("no level weights for %s, so the replacement's parameter levels cannot be compared", n.Name))
		}
	}
	for i := range arity {
		if definition.Weights[i] > target.Weights[i] {
			return overrideError(d, fmt.Sprintf("replacement passes the level of parameter %d through where its target does not, so it can raise the level of a call", i+1))
		}
	}
	return nil
}

// forwards reports whether an INSTANCE substitution binds its target to the
// instantiating context's declaration of the same name (an implicit N <- N).
func forwards(nodes map[uint64]*semantic.ResolvedNode, sub semantic.Substitution) bool {
	v := nodes[sub.Value]
	return v != nil && v.Operator == sub.Target && len(v.Args) == 0 && (v.Kind == "apply" || v.Kind == "opArg")
}

// checkInstanceScope refuses an override whose target an INSTANCE substitution
// binds when the graph cannot keep the two apart.
//
// A cfg override replaces the root module's declaration; an INSTANCE
// substitution binds the instantiated copy's declaration and wins inside the
// instance (TLC binds it in the evaluation context, which its lookup reads
// before the override). The graph shares the instantiated body between the
// module's own definition and its copies, so resolveOverrides retargets every
// reference and moves the substitution onto the replacement: inside the
// instance the replacement then stands for the substituted value. That is
// exact unless the replacement stands for more than this one declaration
// there: when the instantiated module can name the replacement itself, or
// when another override target has the same replacement. Both are refused.
//
// A substitution of the target for itself (an implicit N <- N) only forwards
// the overridden value and is left as it is, so the replacement is evaluated
// inside the instance. TLC evaluates it outside, which differs when the
// replacement reads a declaration that the same instance substitutes; that
// is refused too.
func checkInstanceScope(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, retarget map[uint64]uint64, overrides []Override) error {
	byTarget := make(map[uint64]Override, len(overrides))
	shared := map[uint64]int{} // overrides per replacement
	for _, o := range overrides {
		byTarget[o.Target] = o
		shared[o.Definition]++
	}
	instantiates := map[uint64][]uint64{} // substIn edges by instantiating module
	for i := range graph.Nodes {
		if n := &graph.Nodes[i]; n.Kind == "substIn" {
			instantiates[n.FromModule] = append(instantiates[n.FromModule], n.ToModule)
		}
	}
	visible := map[uint64]map[uint64]bool{}
	reads := map[uint64]map[uint64]bool{}
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		for _, sub := range n.Substitutions {
			o, ok := byTarget[sub.Target]
			if !ok {
				continue
			}
			at := ""
			if sub.Span != nil {
				at = fmt.Sprintf(" at %s:%d:%d", sub.Span.Source, sub.Span.Start[0], sub.Span.Start[1])
			}
			refuse := func(why string) error {
				return fmt.Errorf("%s:%d:%d: cfg override %s <- %s: %s", o.Span.Source, o.Span.Start[0], o.Span.Start[1], o.Name, o.Override, why)
			}
			if forwards(nodes, sub) {
				r, done := reads[o.Definition]
				if !done {
					r = map[uint64]bool{}
					reaches(nodes, retarget, o.Definition, ^uint64(0), r) // collects every operator it references
					reads[o.Definition] = r
				}
				for _, other := range n.Substitutions {
					if other.Target != sub.Target && r[other.Target] && !forwards(nodes, other) {
						name := ""
						if t := nodes[other.Target]; t != nil {
							name = t.Name
						}
						return refuse(fmt.Sprintf("%s reads %s, which the instance%s substitutes, but TLC evaluates the forwarded %s outside the instance", o.Override, name, at, o.Name))
					}
				}
				continue
			}
			if shared[o.Definition] > 1 {
				return refuse(fmt.Sprintf("%s also replaces another target, so the substitution of %s%s cannot bind it alone", o.Override, o.Name, at))
			}
			if _, done := visible[n.ToModule]; !done {
				visible[n.ToModule] = visibleModules(nodes, instantiates, n.ToModule)
			}
			if def := nodes[o.Definition]; def != nil && visible[n.ToModule][def.Module] {
				return refuse(fmt.Sprintf("%s is visible inside the instance that substitutes %s%s, so the graph cannot keep the substitution apart from the override", o.Override, o.Name, at))
			}
		}
	}
	return nil
}

// visibleModules returns the modules whose definitions an instance of module
// can evaluate: the module, what it extends and, transitively, what those
// modules instantiate.
func visibleModules(nodes map[uint64]*semantic.ResolvedNode, instantiates map[uint64][]uint64, module uint64) map[uint64]bool {
	seen := map[uint64]bool{}
	stack := []uint64{module}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		if m := nodes[id]; m != nil {
			stack = append(stack, m.Extends...)
			stack = append(stack, m.Modules...)
		}
		stack = append(stack, instantiates[id]...)
	}
	return seen
}

// markRecursive marks every definition on a cycle through an override as
// recursive, as SANY marks a RECURSIVE group. TLC attaches the replacement to
// the target's node, so a replacement that reaches its own target recurses.
// TLC 2026.11.15 overflows the JVM stack when it precomputes such a constant,
// even an unused one, but evaluates a recursion that stops (a branch never
// taken, an operator argument counting down). The graph keeps the override
// and the mark lets the consumer evaluate the definitions lazily and bound a
// recursion that does not stop.
func markRecursive(nodes map[uint64]*semantic.ResolvedNode, retarget map[uint64]uint64, overrides []Override) {
	for _, o := range overrides {
		if !reaches(nodes, retarget, o.Definition, o.Target, nil) {
			continue
		}
		nodes[o.Definition].Recursive = true
		read := map[uint64]bool{}
		reaches(nodes, retarget, o.Definition, ^uint64(0), read) // collects every operator it references
		for op := range read {
			n := nodes[op]
			if n == nil || n.Kind != "definition" || n.Recursive {
				continue
			}
			if reaches(nodes, retarget, op, o.Target, nil) {
				n.Recursive = true
			}
		}
	}
}

// reaches reports whether evaluating definition from can reference target,
// following operator references through definition bodies, with each
// override target standing for its replacement. An INSTANCE substitution's
// value counts only once something reads the parameter it binds, so an
// unused implicit substitution of the target does not count as a use.
//
// read, when not nil, collects the operators referenced on the way.
func reaches(nodes map[uint64]*semantic.ResolvedNode, retarget map[uint64]uint64, from, target uint64, read map[uint64]bool) bool {
	seen := map[uint64]bool{}
	if read == nil {
		read = map[uint64]bool{} // operators referenced so far
	}
	bound := map[uint64][]uint64{} // substitution values by parameter, not yet read
	stack := []uint64{from}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		n := nodes[id]
		if n == nil {
			continue
		}
		op := n.Operator
		if op == target {
			return true
		}
		if op != 0 && !read[op] {
			read[op] = true
			stack = append(stack, bound[op]...)
			delete(bound, op)
		}
		if to, ok := retarget[op]; ok {
			op = to
		}
		stack = append(stack, n.Body, op, n.Except, n.Component)
		stack = append(stack, n.Args...)
		for _, b := range n.Binders {
			stack = append(stack, b.Domain)
		}
		for _, sub := range n.Substitutions {
			if read[sub.Target] {
				stack = append(stack, sub.Value)
			} else {
				bound[sub.Target] = append(bound[sub.Target], sub.Value)
			}
		}
	}
	return false
}
