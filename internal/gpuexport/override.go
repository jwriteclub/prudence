// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"encoding/json"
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
// refused: chained or repeated overrides and an arity change. A replacement
// may have a higher level than its target, as in TLC (tlaplus/Examples
// MCNano: CONSTANT CalculateHash(_,_,_) replaced by an action). The target
// then has the replacement's level everywhere, never the declared one: an
// override of a definition, and one that raises a declaration's level, is
// level-checked again with every use redirected (relevelOverrides). The
// graph takes the new levels, and an override that makes the specification
// ill-formed, or puts a level where TLC cannot evaluate it, is refused.
//
// With apply false the overrides are validated and recorded the same way but
// the graph and the root symbols are left as parsed, apart from the recursive
// mark of a cycle through an override. A consumer that applies the overrides
// itself reads an INSTANCE substitution before the override, as TLC does, and
// recomputes the levels itself.
func resolveOverrides(graph *semantic.ResolvedGraph, directives []Directive, apply bool, relevel relevelFunc) (kept []Directive, overrides []Override, ignored []Directive, err error) {
	kept = []Directive{}
	nodes := make(map[uint64]*semantic.ResolvedNode, len(graph.Nodes))
	for i := range graph.Nodes {
		nodes[graph.Nodes[i].ID] = &graph.Nodes[i]
	}
	root := nodes[graph.Root]
	directives, err = lastSetting(directives)
	if err != nil {
		return nil, nil, nil, err
	}
	assigned := map[string]bool{}
	replaced := map[string]bool{}
	for _, d := range directives {
		if d.Kind != "CONSTANT" || d.Module != "" {
			continue
		}
		if d.Override == "" {
			assigned[d.Name] = true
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
	var values []int        // indexes in kept of module-scoped assignments, resolved after every override
	for _, d := range directives {
		switch {
		case d.Kind == "CONSTANT" && d.Override != "" && d.Module != "":
			pending = append(pending, d)
		case d.Kind == "CONSTANT" && d.Module != "":
			values = append(values, len(kept))
			kept = append(kept, d)
		case d.Kind == "CONSTANT" && len(d.Args) > 0:
			// A line of a TLC operator table (OpRcdValue): every line of F
			// has F's arity (TLC_CONFIG_OP_ARITY_INCONSISTENT otherwise).
			var target *semantic.ResolvedNode
			if root != nil {
				target = nodes[root.Symbols[d.Name]]
			}
			if target == nil || (target.Kind != "constant" && target.Kind != "definition") {
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: cfg operator table %s is not a constant or definition of the root module", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			}
			if nodeArity(target) != len(d.Args) {
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: cfg operator table line of %s has %d arguments for arity %d", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name, len(d.Args), nodeArity(target))
			}
			kept = append(kept, d)
		case d.Kind == "ALIAS":
			// ALIAS only reshapes the states of a printed error trace.
			if root == nil || nodes[root.Symbols[d.Name]] == nil || nodes[root.Symbols[d.Name]].Kind != "definition" {
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: ALIAS %s is not a root definition", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			}
			ignored = append(ignored, d)
		case d.Kind == "_PERIODIC":
			// TLC evaluates the named definition with no state at wall-clock
			// progress intervals and stops the run when it is FALSE, so it is
			// kept for the consumer to decide. SpecProcessor.processPeriodic
			// looks the name up after the cfg overrides are applied (a
			// constant replaced by `<-` names its replacement) and requires
			// an operator of arity 0 (TLC_CONFIG_ID_REQUIRES_NO_ARG); a name
			// with a cfg value is a Value there, which it cannot cast.
			var n *semantic.ResolvedNode
			if root != nil {
				n = nodes[root.Symbols[d.Name]]
			}
			switch {
			case assigned[d.Name]:
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: _PERIODIC %s has a cfg value, not a definition", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			case n == nil || (n.Kind != "definition" && (n.Kind != "constant" || !replaced[d.Name])):
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: _PERIODIC %s is not a root definition", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			case nodeArity(n) != 0:
				return nil, nil, nil, fmt.Errorf("%s:%d:%d: _PERIODIC %s requires no argument", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			}
			kept = append(kept, d)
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
	if len(values) > 0 {
		if kept, err = scopedAssignments(graph, nodes, root, kept, values, retarget); err != nil {
			return nil, nil, nil, err
		}
	}
	if len(retarget) == 0 {
		return kept, overrides, ignored, nil
	}
	markRecursive(nodes, retarget, overrides)
	if err := relevelOverrides(graph, nodes, root, kept, overrides, retarget, apply, relevel); err != nil {
		return nil, nil, nil, err
	}
	if !apply {
		return kept, overrides, ignored, nil
	}
	proxied := instanceProxies(graph, nodes, retarget, overrides)
	refs := make(map[uint64]uint64, len(retarget)) // what each reference to a target now names
	for target, to := range retarget {
		refs[target] = to
	}
	var proxies []semantic.ResolvedNode
	next := graph.Nodes[len(graph.Nodes)-1].ID + 1 // the nodes are in ID order
	for _, o := range overrides {
		if proxied[o.Target] {
			var made []semantic.ResolvedNode
			made, next = proxyNodes(nodes, root, o, next)
			refs[o.Target] = made[0].ID
			proxies = append(proxies, made...)
		}
	}
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		for j := range n.Substitutions {
			sub := n.Substitutions[j]
			if to, ok := refs[sub.Target]; ok && (proxied[sub.Target] || !forwards(nodes, sub)) {
				n.Substitutions[j].Target = to
			}
		}
	}
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		if to, ok := refs[n.Operator]; ok {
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
	for _, p := range proxies {
		if p.Kind == "definition" {
			root.Definitions = append(root.Definitions, p.ID)
		}
	}
	graph.Nodes = append(graph.Nodes, proxies...) // root is not used after this: the append can move the nodes
	return kept, overrides, ignored, nil
}

// proxyNodes builds the definition that stands for the overridden constant
// of o where the graph cannot retarget its uses to the replacement directly
// (instanceProxies): N$override(p1, ..., pk) == Replacement(p1, ..., pk) in
// the root module (a name no TLA+ identifier has, so it never clashes with N), with node IDs from next on. It returns the nodes, the definition
// first, and the next free ID. TLC attaches the replacement to the
// constant's own node in the same way, so an INSTANCE substitution of the
// constant binds this definition alone: inside the instance it stands for
// the substituted value, elsewhere for the replacement.
func proxyNodes(nodes map[uint64]*semantic.ResolvedNode, root *semantic.ResolvedNode, o Override, next uint64) ([]semantic.ResolvedNode, uint64) {
	target, definition := nodes[o.Target], nodes[o.Definition]
	arity := nodeArity(target)
	def := semantic.ResolvedNode{ID: next, Kind: "definition", Name: target.Name + "$override", Level: definition.Level, Module: root.ID, Arity: &arity}
	next++
	body := semantic.ResolvedNode{ID: next, Kind: "apply", Operator: definition.ID, Level: definition.Level}
	next++
	def.Body = body.ID
	var rest []semantic.ResolvedNode // each formal then its reference, in ID order
	zero, constant := 0, 0
	for i := range arity {
		formal := semantic.ResolvedNode{ID: next, Kind: "formal", Name: fmt.Sprintf("p%d", i+1), Module: root.ID, Arity: &zero}
		next++
		ref := semantic.ResolvedNode{ID: next, Kind: "apply", Operator: formal.ID, Level: &constant}
		next++
		def.Params = append(def.Params, formal.ID)
		body.Args = append(body.Args, ref.ID)
		rest = append(rest, formal, ref)
	}
	return append([]semantic.ResolvedNode{def, body}, rest...), next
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

// levelCheck refuses a replacement or target whose level the level checker
// did not record. TLC evaluates the replacement at every use of the target
// without checking levels again; a higher level, parameter weights and
// maximum argument levels are checked in context by relevelOverrides.
func levelCheck(d Directive, target, definition *semantic.ResolvedNode) error {
	for _, n := range []*semantic.ResolvedNode{target, definition} {
		if n.Level == nil {
			return overrideError(d, fmt.Sprintf("no level for %s, so the replacement's level cannot be compared", n.Name))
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

// instanceProxies returns the override targets that an INSTANCE substitution
// binds where retargeting their uses to the replacement would merge the two.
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
// when another override target has the same replacement.
//
// A substitution of the target for itself (an implicit N <- N) only forwards
// the overridden value and is left as it is, so the replacement is evaluated
// inside the instance. TLC evaluates it outside, which differs when the
// replacement reads a declaration that the same instance substitutes.
//
// Each of these three targets gets a definition of its own that calls the
// replacement (proxyNodes), and its uses and substitutions, forwarding ones
// included, move to that definition: the substitution then binds the target
// alone, and a forwarded value is the definition read outside the instance.
// Other targets keep the plain rewrite, so their exports are unchanged.
func instanceProxies(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, retarget map[uint64]uint64, overrides []Override) map[uint64]bool {
	proxied := map[uint64]bool{}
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
			if !ok || proxied[o.Target] {
				continue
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
						proxied[o.Target] = true
					}
				}
				continue
			}
			if shared[o.Definition] > 1 {
				proxied[o.Target] = true
				continue
			}
			if _, done := visible[n.ToModule]; !done {
				visible[n.ToModule] = visibleModules(nodes, instantiates, n.ToModule)
			}
			if def := nodes[o.Definition]; def != nil && visible[n.ToModule][def.Module] {
				proxied[o.Target] = true
			}
		}
	}
	return proxied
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

// lastSetting keeps TLC's last setting of each CONSTANT name. ModelConfig
// stores `Name <- Def` in a table per module (the root's or M's for
// `<-[M]`), so a repeat replaces the earlier one, and SpecProcessor builds
// the values of `Name = v` and of `Name = [M] v` in a table per module with
// the same effect (makeConstantTable). The lines `F(a) = v` of an operator
// table accumulate instead; a table line and a plain value for one name
// are refused, as TLC fails on them.
func lastSetting(directives []Directive) ([]Directive, error) {
	type key struct {
		module, name string
		override     bool
	}
	last := map[key]int{}
	table := map[key]bool{}
	for i, d := range directives {
		if d.Kind != "CONSTANT" {
			continue
		}
		k := key{d.Module, d.Name, d.Override != ""}
		if !k.override {
			if seen, ok := table[k]; ok && seen != (len(d.Args) > 0) {
				return nil, fmt.Errorf("%s:%d:%d: cfg %s has both a value and operator table lines", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name)
			}
			table[k] = len(d.Args) > 0
			if len(d.Args) > 0 {
				continue
			}
		}
		last[k] = i
	}
	out := make([]Directive, 0, len(directives))
	for i, d := range directives {
		if d.Kind == "CONSTANT" && len(d.Args) == 0 && last[key{d.Module, d.Name, d.Override != ""}] != i {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

// scopedAssignments resolves each `CONSTANT Name = [M] value` at the given
// indexes of kept as TLC does (SpecProcessor.processConstantDefns): the
// value goes to the body of the definition Name of module M's context, so,
// as for `<-[M]` (scopedOverride), every definition whose body reaches that
// body through substIn nodes evaluates to the value. Each such definition
// gets one CONSTANT directive with its own name, the definition as Target
// and M as Scope. TLC checks neither that M exists nor that Name is one of
// its definitions, and assigns nothing then, so neither does the export. A
// definition that a root assignment or any override replaces keeps that
// replacement: TLC reads a definition node's own value before its body's,
// and applies the module overrides after the module values.
func scopedAssignments(graph *semantic.ResolvedGraph, nodes map[uint64]*semantic.ResolvedNode, root *semantic.ResolvedNode, kept []Directive, values []int, retarget map[uint64]uint64) ([]Directive, error) {
	if root == nil {
		return nil, fmt.Errorf("cfg module-scoped assignment: graph has no root module")
	}
	shadowed := map[uint64]bool{}
	for id := range retarget {
		shadowed[id] = true
	}
	for _, d := range kept {
		if d.Kind == "CONSTANT" && d.Module == "" {
			shadowed[root.Symbols[d.Name]] = true
		}
	}
	expand := map[int][]Directive{}
	claimed := map[uint64]string{} // the value each assigned definition takes, as JSON
	for _, at := range values {
		d := kept[at]
		expand[at] = []Directive{}
		var module *semantic.ResolvedNode
		for _, id := range append([]uint64{graph.Root}, graph.Modules...) {
			if m := nodes[id]; m != nil && m.Kind == "module" && m.Name == d.Module {
				module = m
				break
			}
		}
		if module == nil {
			continue
		}
		target := nodes[module.Symbols[d.Name]]
		if target == nil || target.Kind != "definition" || target.Body == 0 {
			continue
		}
		for _, id := range scopedTargets(graph, nodes, target.Body) {
			if shadowed[id] {
				continue
			}
			n := nodes[id]
			value, err := json.Marshal(d.Value)
			if err != nil {
				return nil, err
			}
			if prev, ok := claimed[id]; ok && prev == string(value) {
				// The same value again through another module whose context holds the definition (EXTENDS):
				// TLC sets the same body to the same value twice.
				continue
			}
			why := ""
			switch {
			case claimed[id] != "":
				why = "is assigned two different values by module-scoped assignments"
			case nodeArity(n) != 0:
				why = fmt.Sprintf("has arity %d", nodeArity(n))
			case n.Level == nil || *n.Level != 0:
				why = "is not constant-level"
			}
			if why != "" {
				return nil, fmt.Errorf("%s:%d:%d: cfg %s = [%s]: definition %s %s", d.Span.Source, d.Span.Start[0], d.Span.Start[1], d.Name, d.Module, n.Name, why)
			}
			claimed[id] = string(value)
			x := d
			x.Name, x.Target, x.Scope = n.Name, n.ID, module.ID
			expand[at] = append(expand[at], x)
		}
	}
	out := make([]Directive, 0, len(kept))
	for i, d := range kept {
		if x, ok := expand[i]; ok {
			out = append(out, x...)
			continue
		}
		out = append(out, d)
	}
	return out, nil
}
