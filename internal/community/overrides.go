// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package community

import (
	"bytes"
	"sort"
)

// An Override is a finite TLA+ definition that the claros front end sends in place of a CommunityModules operator
// whose release text quantifies over an infinite set, as TLC replaces it with Java (tlc2/overrides/Graphs.java,
// UndirectedGraphs.java). It applies to a module of that name, bundled or a workspace copy, only where the module
// holds the operator's release definition byte for byte; a definition that differs travels as written. The release
// files stay byte-identical: the override is applied to the text handed to the parser (Apply).
//
// Each Text is one line, so that the definitions after it keep their lines and columns, and it is equal to the release
// definition as a value for every graph G and every m, n:
//
//   - Path(G) is the set of non-empty sequences over G.node whose consecutive nodes are joined by an edge
//     (<<p[i], p[i+1]>> \in G.edge for Graphs, {p[i], p[i+1]} \in G.edge for UndirectedGraphs).
//   - SimplePath(G): the release text is the paths without a repeated node. Such a sequence over the finite set
//     G.node has a length k with 1 <= k <= Cardinality(G.node) (pigeonhole), so it is exactly a function in
//     [1..k -> G.node] for one such k (a function with domain 1..k is the sequence) satisfying the same two predicates.
//     The bound is per operator; Seq(S) is never bounded in general (\E p \in Seq({1}) : Len(p) = 3 is TRUE).
//   - AreConnectedIn(m, n, G): a path from m to n exists iff n is reachable from m by edge steps through nodes of
//     G.node, starting at a node equal to m. Reach(S, k) adds the one-step successors in G.node of S, k times; from
//     S0 = {v \in G.node : v = m}, Reach(S0, k) holds every node at the end of a path from m with at most k+1 nodes,
//     and a shortest path has at most Cardinality(G.node) nodes, so k = Cardinality(G.node) suffices. A path's first
//     node is compared with m and its last with n, as in the release text (`p[1] = m`, `p[Len(p)] = n`). Reach is a
//     RECURSIVE operator of the LET; it tests S first (`S = {}`, where Reach(S, k) is S for every k), so an engine
//     that passes an argument by name unless the body evaluates it first evaluates each level's S once, not once
//     per read.
//   - Graphs IsStronglyConnected(G): the release expression without its comment.
//   - UndirectedGraphs ConnectedComponents(G): the release text is the maximal non-empty S \subseteq G.node any two
//     of whose nodes are joined by a path through S. Undirected reachability within G.node is an equivalence, a class
//     is connected through itself (every node on a path from m is reachable from m), any connected S lies inside one
//     class, and a strict superset of a class within G.node holds a node no path joins to it; so the components are
//     the classes {Reach({m}, Cardinality(G.node)) : m \in G.node}, and the empty graph has none.
//
// Singleton edges ({a}) join a node to itself and change no reachability; an edge with an endpoint outside G.node, or
// with three or more elements, is never followed, in both the release text and here.
type Override struct {
	Module string
	Name   string
	Text   string
}

const reachDirected = `LET RECURSIVE Reach(_, _) Reach(S, k) == IF S = {} \/ k = 0 THEN S ELSE Reach(S \cup {v \in G.node : \E u \in S : <<u, v>> \in G.edge}, k - 1)`
const reachUndirected = `LET RECURSIVE Reach(_, _) Reach(S, k) == IF S = {} \/ k = 0 THEN S ELSE Reach(S \cup {v \in G.node : \E u \in S : {u, v} \in G.edge}, k - 1)`

// Overrides lists the overrides, by module and operator.
var Overrides = []Override{
	{"Graphs", "SimplePath", `SimplePath(G) == UNION {{p \in [1..k -> G.node] : (\A i \in 1..(k - 1) : <<p[i], p[i + 1]>> \in G.edge) /\ (\A i, j \in 1..k : p[i] = p[j] => i = j)} : k \in 1..Cardinality(G.node)}`},
	{"Graphs", "AreConnectedIn", `AreConnectedIn(m, n, G) == ` + reachDirected + ` IN \E v \in Reach({v \in G.node : v = m}, Cardinality(G.node)) : v = n`},
	{"Graphs", "IsStronglyConnected", `IsStronglyConnected(G) == \A m, n \in G.node : AreConnectedIn(m, n, G)`},
	{"UndirectedGraphs", "SimplePath", `SimplePath(G) == UNION {{p \in [1..k -> G.node] : (\A i \in 1..(k - 1) : {p[i], p[i + 1]} \in G.edge) /\ (\A i, j \in 1..k : p[i] = p[j] => i = j)} : k \in 1..Cardinality(G.node)}`},
	{"UndirectedGraphs", "AreConnectedIn", `AreConnectedIn(m, n, G) == ` + reachUndirected + ` IN \E v \in Reach({v \in G.node : v = m}, Cardinality(G.node)) : v = n`},
	{"UndirectedGraphs", "ConnectedComponents", `ConnectedComponents(G) == ` + reachUndirected + ` IN {Reach({m}, Cardinality(G.node)) : m \in G.node}`},
}

// releaseDefinition returns the operator's definition in the bundled release module: from the line that starts with
// its name to the line before the next blank line, without the final newline. Nil when it is not there.
func releaseDefinition(module, name string) []byte {
	text := Lookup(module)
	if text == nil {
		return nil
	}
	start := -1
	for _, sep := range []string{"(", " =="} {
		if bytes.HasPrefix(text, []byte(name+sep)) {
			start = 0
			break
		}
		if i := bytes.Index(text, []byte("\n"+name+sep)); i >= 0 && (start < 0 || i+1 < start) {
			start = i + 1
		}
	}
	if start < 0 {
		return nil
	}
	// The release files end their lines with CRLF; a blank line ends the definition either way.
	end := -1
	for _, blank := range []string{"\n\n", "\n\r\n"} {
		if i := bytes.Index(text[start:], []byte(blank)); i >= 0 && (end < 0 || i < end) {
			end = i
		}
	}
	if end < 0 {
		return nil
	}
	return bytes.TrimSuffix(text[start:start+end], []byte("\r"))
}

// definitionAt returns where def occurs in text at the start of a line, ending at a line end, outside any block
// comment, when it occurs so exactly once; -1 when it does not occur, -2 when it occurs more than once.
func definitionAt(text, def []byte) int {
	at := -1
	for i := 0; i < len(text); {
		j := bytes.Index(text[i:], def)
		if j < 0 {
			break
		}
		pos := i + j
		end := pos + len(def)
		if (pos == 0 || text[pos-1] == '\n') && (end == len(text) || text[end] == '\n' || text[end] == '\r') && !inBlockComment(text, pos) {
			if at >= 0 {
				return -2 // more than once: leave it as written
			}
			at = pos
		}
		i = pos + 1
	}
	return at
}

// inBlockComment reports whether pos lies inside a (* ... *) comment (they nest) that starts before it. A line comment
// cannot hold a definition that starts a line. String literals are not tracked: the release modules hold none that
// contain comment delimiters.
func inBlockComment(text []byte, pos int) bool {
	depth := 0
	for i := 0; i+1 < pos; i++ {
		switch {
		case text[i] == '(' && text[i+1] == '*':
			depth++
			i++
		case text[i] == '*' && text[i+1] == ')' && depth > 0:
			depth--
			i++
		case text[i] == '\\' && text[i+1] == '*' && depth == 0:
			for i < pos && text[i] != '\n' {
				i++
			}
		}
	}
	return depth > 0
}

// Apply returns module text with each override of the module applied where the text holds the operator's release
// definition exactly once, at the start of a line, and the names applied as "Module!Name", sorted. The text is
// returned unchanged, and nil, when none applies. The input is not modified.
func Apply(module string, text []byte) ([]byte, []string) {
	out := text
	var applied []string
	for _, o := range Overrides {
		if o.Module != module {
			continue
		}
		def := releaseDefinition(o.Module, o.Name)
		if def == nil {
			continue
		}
		// The definition as released (CRLF) or with LF line ends (as git checks the release out on most systems), each
		// tried on its own, so a file with mixed line ends matches the form its definition has.
		at := -1
		for _, form := range [][]byte{def, bytes.ReplaceAll(def, []byte("\r\n"), []byte("\n"))} {
			if at = definitionAt(out, form); at != -1 {
				def = form
				break
			}
		}
		if at < 0 {
			continue
		}
		lines := bytes.Count(def, []byte("\n"))
		eol := []byte("\n")
		if bytes.Contains(def, []byte("\r\n")) {
			eol = []byte("\r\n")
		}
		repl := append([]byte(o.Text), bytes.Repeat(eol, lines)...)
		next := make([]byte, 0, len(out)-len(def)+len(repl))
		next = append(next, out[:at]...)
		next = append(next, repl...)
		next = append(next, out[at+len(def):]...)
		out = next
		applied = append(applied, o.Module+"!"+o.Name)
	}
	if len(applied) == 0 {
		return text, nil
	}
	sort.Strings(applied)
	return out, applied
}
