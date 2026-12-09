// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from TLA+ Generator.java, Copyright 2003 Compaq Corporation and
// Microsoft Corporation, under the MIT license; see LICENSE.

package semantic

import (
	generated "github.com/jwriteclub/prudence/internal/generated/sanyparser"
)

// A NameSel looked up in a LET context can name a LET-local INSTANCE: the
// ModuleInstanceKind marker processModuleDefinition adds to the LET's
// context with the instance's definitions under compound names such as I!T
// (Generator.java:4721-5054, line numbers at tlaplus 5073dc5).
// selectorToNode then stays in FindingOpName: the marker consumes its own
// arguments (878-942), keeps curName (944-952) and the following NameSels
// extend that name until the LET context resolves it (734-813).
// letInstanceSelection ports that continuation and selectorToNode's exit
// for the symbol it reaches (1603-2081).

// opArgTrees is the argument syntax of an OpArgs node: the heirs are
// "(" arg1 "," ... "," argN ")".
func opArgTrees(syntaxArgs *generated.SyntaxTreeNode) []*generated.SyntaxTreeNode {
	if syntaxArgs == nil {
		return nil
	}
	var trees []*generated.SyntaxTreeNode
	parts := syntaxArgs.Heirs()
	for i := 1; i < len(parts)-1; i += 2 {
		trees = append(trees, parts[i])
	}
	return trees
}

// letSymbolParams is getParams() of a symbol a LET context can hold: an
// OpDefNode (user-defined or ModuleInstanceKind) or a ThmOrAssumpDefNode.
// ok is false for any other node, and for a node whose parameter list does
// not give its arity.
func letSymbolParams(symbol leafNode) ([]*formalParamNode, bool) {
	switch v := symbol.(type) {
	case *userOpDefNode:
		if (v.kind != 5 && v.kind != 6) || len(v.params) != v.arity {
			return nil, false
		}
		return v.params, true
	case *thmOrAssumpDefNode:
		return v.params, true
	}
	return nil, false
}

// letInstanceSelection continues selectorToNode after the NameSel rest[0]
// resolved, in the LET context let, to the instance marker. f carries the
// state at that point: subExprOf, params and allArgs, including the bound
// arguments of earlier operand selectors; g.selectorSubsts is the
// substInPrefix. depth is the traversal depth of rest[0].
func (g *generator) letInstanceSelection(tree *generated.SyntaxTreeNode, f selectorFrame, let *letInNode, marker *userOpDefNode, rest []labelSelection, fact bool, depth int) (exprNode, error) {
	if let == nil || let.context == nil || len(rest) == 0 {
		return nil, g.unported("generator.construct.let-instance-selection")
	}
	curName, _, e := g.letSelectorName(rest[0].node)
	if e != nil {
		return nil, e
	}
	// curNameLoc is null when the LET name search starts (997-998), so
	// extendedBy makes it the marker's own location (832).
	curLoc, e := g.diagnosticLocation(rest[0].node)
	if e != nil {
		return nil, e
	}
	var symbol leafNode = marker
	opDefArityFound := 0
	var opDefArgs []exprOrOpArg
	var tempArgs []*generated.SyntaxTreeNode
	idx := 0
	for {
		sel := rest[idx]
		params, ok := letSymbolParams(symbol)
		if !ok {
			return nil, g.unported("generator.construct.let-instance-selection")
		}
		if v, ok := symbol.(*userOpDefNode); ok && v.kind == 5 && !v.defined {
			// A LET operator used inside its own definition (962-969).
			return nil, g.unported("generator.construct.let-instance-selection")
		}
		// expectedArity = 0: tempArgs and the segment's own arguments must
		// supply the arity not yet found; they are generated in order
		// against the symbol's parameters (878-942).
		tempArgs = append(tempArgs, opArgTrees(sel.args)...)
		arity := len(params)
		if opDefArityFound+len(tempArgs) != arity {
			location := tree
			if sel.args != nil {
				location = sel.args
			}
			return g.badArity(curName, arity-opDefArityFound, location)
		}
		for i, t := range tempArgs {
			pos := opDefArityFound + i
			arg, e := g.expressionOrOperatorArgument(t, params[pos].arity, pos, symbol, sel.node, depth+idx+1)
			if e != nil {
				return nil, e
			}
			opDefArgs = append(opDefArgs, arg)
		}
		tempArgs = nil
		opDefArityFound = arity
		last := idx == len(rest)-1
		if v, ok := symbol.(*userOpDefNode); !ok || v.kind != 6 {
			if !last {
				return g.letInstanceDefinitionFrame(tree, f, symbol, opDefArgs, rest[idx+1:], fact, depth+idx+1)
			}
			break
		}
		if last {
			if !fact {
				// 944-952: an instance name is incomplete unless it is a
				// fact or a DEF entry.
				loc, e := g.diagnosticLocation(sel.node)
				if e != nil {
					return nil, e
				}
				if e = addError(g.table.errors, 4203, loc, "Operator name %s is incomplete.", nameStringParam(curName)); e != nil {
					return nil, e
				}
				return g.nullOAN, nil
			}
			break
		}
		// The mode stays FindingOpName with curName kept: each later
		// NameSel extends it and is looked up in the LET context; any other
		// selector leaves it unchanged (734-807).
		symbol = nil
		for idx++; idx < len(rest); idx++ {
			if e := g.check(depth + idx); e != nil {
				return nil, e
			}
			item := rest[idx]
			if !isLetSelectorName(item.node) {
				if (item.node.Kind() != generated.N_StructOp && item.node.Kind() != generated.N_OpArgs) || item.args != nil {
					return nil, g.unported("generator.construct.let-instance-selection")
				}
				// 797-804: an unresolved selector's arguments join tempArgs.
				// A NullSel !(args) is its own argument list (genIdToSelector,
				// 531-533); a StructOp has none (534-536).
				if item.node.Kind() == generated.N_OpArgs {
					tempArgs = append(tempArgs, opArgTrees(item.node)...)
				}
				continue
			}
			part, _, e := g.letSelectorName(item.node)
			if e != nil {
				return nil, e
			}
			units := append(append(append([]uint16{}, curName.units...), '!'), part.units...)
			curName = g.pool.internUnits(units)
			end, e := g.diagnosticLocation(item.node)
			if e != nil {
				return nil, e
			}
			curLoc.EndLine, curLoc.EndColumn = end.EndLine, end.EndColumn
			if symbol = let.context.lookup(contextKey{name: curName}); symbol != nil {
				break
			}
			tempArgs = append(tempArgs, opArgTrees(item.args)...)
		}
		if symbol == nil {
			// 809-813.
			if !curName.displayExact {
				return nil, g.unported("generator.mapping.inexact-display-name")
			}
			if e = addError(g.table.errors, 4200, curLoc, "Unknown operator: `%s'.", nameParam(curName)); e != nil {
				return nil, e
			}
			return g.nullOAN, nil
		}
	}
	return g.letInstanceExit(tree, f, symbol, opDefArgs, rest[len(rest)-1].node, fact)
}

// letInstanceDefinitionFrame is FindingOpName's exit for a definition the
// LET instance search reached before the last selector (982-1035): its
// formals join params, the arguments found join allArgs, and its body's
// SubstIn and then APSubstIn prefixes are pushed; the selection continues
// from its labels or operands. A theorem whose body is not an expression
// (an ASSUME/PROVE) stays outside this port, as does a null body.
func (g *generator) letInstanceDefinitionFrame(tree *generated.SyntaxTreeNode, f selectorFrame, symbol leafNode, opDefArgs []exprOrOpArg, rest []labelSelection, fact bool, depth int) (exprNode, error) {
	var formals []*formalParamNode
	var labels *labelSet
	var current levelNode
	switch v := symbol.(type) {
	case *userOpDefNode:
		if v.kind != 5 {
			return nil, g.unported("generator.construct.let-instance-selection")
		}
		formals, labels = v.params, v.labels
		if v.body != nil {
			current = v.body
		}
	case *thmOrAssumpDefNode:
		formals, labels = v.params, v.labels
		current = v.body
	default:
		return nil, g.unported("generator.construct.let-instance-selection")
	}
	if current == nil {
		return nil, g.unported("generator.construct.let-instance-selection")
	}
	if expr, ok := current.(exprNode); ok {
		body, e := g.selectorBody(expr, depth)
		if e != nil {
			return nil, e
		}
		current = nil
		if body != nil {
			current = body
		}
	}
	for d := depth; ; d++ {
		wrapper, ok := current.(*apSubstInNode)
		if !ok {
			break
		}
		if e := g.check(d); e != nil {
			return nil, e
		}
		g.selectorSubsts = append(g.selectorSubsts, &substInNode{exprHeader: exprHeader{semanticHeader: wrapper.semanticHeader}, substs: wrapper.substs, instantiatingModule: wrapper.instantiatingModule, instantiatedModule: wrapper.instantiatedModule})
		current = wrapper.body
	}
	body, ok := current.(exprNode)
	if !ok || body == nil {
		return nil, g.unported("generator.construct.let-instance-selection")
	}
	next := selectorFrame{
		subExpr: f.subExpr,
		labels:  labels,
		body:    body,
		params:  append(append([]*formalParamNode{}, f.params...), formals...),
		args:    append(append([]exprOrOpArg{}, f.args...), opDefArgs...),
		let:     true,
	}
	return g.frameContinuation(tree, next, rest, fact, depth)
}

// letInstanceExit is selectorToNode after its loop when the last selector
// was found in FindingOpName (prevMode = FindingOpName) and expectedArity is
// 0. last is the last selector's syntax node.
func (g *generator) letInstanceExit(tree *generated.SyntaxTreeNode, f selectorFrame, symbol leafNode, opDefArgs []exprOrOpArg, last *generated.SyntaxTreeNode, fact bool) (exprNode, error) {
	if opDefArgs == nil {
		opDefArgs = make([]exprOrOpArg, 0)
	}
	carried := len(f.params)+len(g.selectorSubsts) > 0
	if marker, ok := symbol.(*userOpDefNode); ok && marker.kind == 6 {
		// Only a fact reaches here with an instance name (944-952).
		if carried {
			// The FindingOpName exit clones only an OpDef's or a
			// ThmOrAssumpDef's parameters (1719-1734).
			loc, e := g.diagnosticLocation(last)
			if e != nil {
				return nil, e
			}
			code, ok := CodeFromValue(4003)
			if !ok {
				return nil, g.unported("generator.construct.let-instance-selection")
			}
			abort, e := g.table.errors.Add(code, &loc, "Internal Error: Found unexpected node kind after FindingOpName")
			if e != nil {
				return nil, e
			}
			return nil, abort
		}
		// The marker itself is the fact (1946-1948).
		return nil, g.unported("generator.construct.let-instance-fact")
	}
	params, ok := letSymbolParams(symbol)
	if !ok {
		return nil, g.unported("generator.construct.let-instance-selection")
	}
	if carried {
		// 1719-1779: the symbol applied to clones of its formals, then the
		// SubstIn prefixes and a LAMBDA over params applied to allArgs
		// (1971-2080). The OpApplNode's kind skips the ASSUME/PROVE checks.
		body, allParams, e := g.cloneSelectedNode(tree, symbol, params, f.params)
		if e != nil {
			return nil, e
		}
		allArgs := append(append([]exprOrOpArg{}, f.args...), opDefArgs...)
		return g.selectorWrapper(tree, f.subExpr, body, allParams, allArgs)
	}
	switch v := symbol.(type) {
	case *userOpDefNode:
		return g.applySelectedOperator(tree, f.subExpr, v, opDefArgs)
	case *thmOrAssumpDefNode:
		if !fact {
			// 1843-1895.
			rejected, e := g.rejectAPExpression(v, tree)
			if e != nil {
				return nil, e
			}
			if rejected {
				return g.nullOAN, nil
			}
		}
		// 1919-1923.
		ticket := g.pool.history.event("OpApplNode", 9)
		result, e := newOpAppl(g.pool, v, opDefArgs, tree)
		if result != nil {
			g.pool.history.attach(result, ticket)
		}
		if e != nil {
			return nil, e
		}
		result.subExpressionOf = f.subExpr
		return result, nil
	}
	return nil, g.unported("generator.construct.let-instance-selection")
}
