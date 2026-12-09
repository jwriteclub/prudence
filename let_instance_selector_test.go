// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// LET-instance selector chapter. A NameSel looked up in a LET context that
// names a LET-local INSTANCE leaves selectorToNode in FindingOpName: the
// instance marker takes its own arguments, an instance name that ends the
// selector is incomplete except as a fact, later NameSels extend the name
// until the LET context resolves it, and a resolved definition or theorem
// continues as any FindingOpName exit does (Generator.java:734-1035 and
// 1603-2081 at tlaplus 5073dc5). As a fact after operator parameters, the
// instance name reaches the FindingOpName exit's parameter cloning, which
// throws INTERNAL_ERROR "Found unexpected node kind after FindingOpName"
// (Generator.java:1719-1734).

type letInstanceSelectorCase struct {
	name  string
	files map[string]string
	class string
	want  []letSANYError
}

// letInstanceSelectorCorpus are the sany-conformance model-hunt cases, with
// the files verbatim and want the recorded stock-SANY v1.8.0 output.
var letInstanceSelectorCorpus = []letInstanceSelectorCase{
	{name: "E-5ff90b9a8b1b", class: "semantic-error", files: map[string]string{
		"M.tla":    "---- MODULE M ----\nTHEOREM T == TRUE\n====\n",
		"Root.tla": "---- MODULE Root ----\nOp(x) == LET I == INSTANCE M IN x\nTHEOREM TRUE BY Op(1)!:!I\n====\n",
	}, want: []letSANYError{
		{"Root", 3, 25, "Internal Error: Found unexpected node kind after FindingOpName"},
	}},
	{name: "E-d387a752e722", class: "ok", files: map[string]string{
		"M.tla":    "---- MODULE M ----\nTHEOREM T == TRUE\n====\n",
		"Root.tla": "---- MODULE Root ----\nOp(x) == LET I == INSTANCE M IN x\nD == Op(1)!:!I!T\n====\n",
	}},
}

// letInstanceSelectorM is the instancee of the probed variants.
const letInstanceSelectorM = `---- MODULE M ----
EXTENDS Naturals
CONSTANT c
A == c
B(z) == z + c
L == lab :: 1 + c
THEOREM T == TRUE
THEOREM T2 == ASSUME TRUE PROVE TRUE
THEOREM T3 == tl :: c = 1
====
`

// letInstanceSelectorVariant is a Root module over M: line 3 holds the
// definition with the LET-local INSTANCE and line 4 the selector.
func letInstanceSelectorVariant(name, op, use, class string, want ...letSANYError) letInstanceSelectorCase {
	return letInstanceSelectorCase{name: name, class: class, want: want, files: map[string]string{
		"M.tla":    letInstanceSelectorM,
		"Root.tla": "---- MODULE Root ----\nEXTENDS Naturals\n" + op + "\n" + use + "\n====\n",
	}}
}

const (
	letInstanceOp      = "Op(x) == LET I == INSTANCE M WITH c <- 0 IN x"
	letInstanceOpParam = "Op(x) == LET J(y) == INSTANCE M WITH c <- y IN x"
	letInstanceOpBare  = "Op == LET I == INSTANCE M WITH c <- 0 IN 1"
	letInstanceOpSet   = "Op(x) == {LET I == INSTANCE M WITH c <- 0 IN x}"
)

// letInstanceSelectorVariants were each run through the SANY v1.8.0 jar;
// want is its output.
var letInstanceSelectorVariants = []letInstanceSelectorCase{
	letInstanceSelectorVariant("incomplete instance name", letInstanceOp, "D == Op(1)!:!I", "semantic-error",
		letSANYError{"Root", 4, 14, "Operator name I is incomplete."}),
	letInstanceSelectorVariant("incomplete instance name with arguments", letInstanceOpParam, "D == Op(1)!:!J(2)", "semantic-error",
		letSANYError{"Root", 4, 14, "Operator name J is incomplete."}),
	// With trailing arguments the fact is an expression (not a GeneralId).
	letInstanceSelectorVariant("incomplete instance fact with arguments", letInstanceOpParam, "THEOREM TRUE BY Op(1)!:!J(2)", "semantic-error",
		letSANYError{"Root", 4, 25, "Operator name J is incomplete."}),
	letInstanceSelectorVariant("instance arguments missing", letInstanceOpParam, "D == Op(1)!:!J!A", "semantic-error",
		letSANYError{"Root", 4, 6, "The operator J requires 1 arguments."}),
	letInstanceSelectorVariant("instance arguments extra", letInstanceOpParam, "D == Op(1)!:!J(2, 3)!A", "semantic-error",
		letSANYError{"Root", 4, 15, "The operator J requires 1 arguments."}),
	letInstanceSelectorVariant("definition arguments missing", letInstanceOp, "D == Op(1)!:!I!B", "semantic-error",
		letSANYError{"Root", 4, 6, "The operator I!B requires 1 arguments."}),
	letInstanceSelectorVariant("definition arguments extra", letInstanceOp, "D == Op(1)!:!I!A(2)", "semantic-error",
		letSANYError{"Root", 4, 17, "The operator I!A requires 0 arguments."}),
	letInstanceSelectorVariant("unknown compound", letInstanceOp, "D == Op(1)!:!I!U", "semantic-error",
		letSANYError{"Root", 4, 14, "Unknown operator: `I!U'."}),
	letInstanceSelectorVariant("unknown compound extended", letInstanceOp, "D == Op(1)!:!I!U(5)!T", "semantic-error",
		letSANYError{"Root", 4, 14, "Unknown operator: `I!U!T'."}),
	letInstanceSelectorVariant("operand selector after instance", letInstanceOp, "D == Op(1)!:!I!1", "semantic-error",
		letSANYError{"Root", 4, 14, "Unknown operator: `I'."}),
	letInstanceSelectorVariant("theorem without operand", letInstanceOp, "D == Op(1)!:!I!T!1", "semantic-error",
		letSANYError{"Root", 4, 18, "Nonexistent operand specified by `argument selector 1'."}),
	letInstanceSelectorVariant("colon after theorem label", letInstanceOp, "D == Op(1)!:!I!T3!tl!:", "semantic-error",
		letSANYError{"Root", 4, 22, "`!:' can be used only after a name and either at the end after an\noperator name or before an operator name."}),
	letInstanceSelectorVariant("definition with instance arguments", letInstanceOpParam, "D == Op(1)!:!J(2)!A", "ok"),
	letInstanceSelectorVariant("definition with both arguments", letInstanceOpParam, "D == Op(1)!:!J(2)!B(3)", "ok"),
	letInstanceSelectorVariant("theorem with instance arguments", letInstanceOpParam, "D == Op(1)!:!J(2)!T", "ok"),
	letInstanceSelectorVariant("definition operand", letInstanceOp, "D == Op(1)!:!I!B(3)!1", "ok"),
	letInstanceSelectorVariant("definition label", letInstanceOp, "D == Op(1)!:!I!L!lab", "ok"),
	letInstanceSelectorVariant("definition label operand", letInstanceOp, "D == Op(1)!:!I!L!lab!<<", "ok"),
	letInstanceSelectorVariant("theorem label", letInstanceOp, "D == Op(1)!:!I!T3!tl", "ok"),
	letInstanceSelectorVariant("theorem operand", letInstanceOpParam, "D == Op(1)!:!J(2)!T3!<<", "ok"),
	// After parameters the theorem is wrapped in an OpApplNode first, so
	// the ASSUME/PROVE checks do not apply; without parameters the
	// instantiated body is an APSubstInNode, which they do not match.
	letInstanceSelectorVariant("assume-prove theorem", letInstanceOp, "D == Op(1)!:!I!T2", "ok"),
	letInstanceSelectorVariant("assume-prove theorem without parameters", letInstanceOpBare, "D == Op!:!I!T2", "ok"),
	letInstanceSelectorVariant("theorem without parameters", letInstanceOpBare, "D == Op!:!I!T", "ok"),
	letInstanceSelectorVariant("definition without parameters", letInstanceOpBare, "D == Op!:!I!B(2)", "ok"),
	// A !(args) selector the compound-name search passes over adds its
	// arguments to tempArgs (Generator.java:797-804), and the definition
	// the search reaches counts them (888-901).
	letInstanceSelectorVariant("null selector arguments counted", letInstanceOp, "D == Op(1)!:!I!(2)!T", "semantic-error",
		letSANYError{"Root", 4, 6, "The operator I!T requires 0 arguments."}),
	letInstanceSelectorVariant("null selector arguments supply definition", letInstanceOp, "D == Op(1)!:!I!(2)!B", "ok"),
	letInstanceSelectorVariant("null selector arguments with own arguments", letInstanceOp, "D == Op(1)!:!I!(2)!B(3)", "semantic-error",
		letSANYError{"Root", 4, 21, "The operator I!B requires 1 arguments."}),
	letInstanceSelectorVariant("two null selectors", letInstanceOp, "D == Op(1)!:!I!(2)!(3)!B", "semantic-error",
		letSANYError{"Root", 4, 6, "The operator I!B requires 1 arguments."}),
	letInstanceSelectorVariant("null selector after structural selector", letInstanceOp, "D == Op(1)!:!I!<<!(2)!B", "ok"),
	letInstanceSelectorVariant("null selector in unknown compound", letInstanceOp, "D == Op(1)!:!I!U!(2)!B", "semantic-error",
		letSANYError{"Root", 4, 14, "Unknown operator: `I!U!B'."}),
	letInstanceSelectorVariant("null selector after operand selector", letInstanceOpSet, "D == Op(1)!1!I!(2)!T", "semantic-error",
		letSANYError{"Root", 4, 6, "The operator I!T requires 0 arguments."}),
	letInstanceSelectorVariant("null selector after operand selector accepted", letInstanceOpSet, "D == Op(1)!1!I!(2)!B", "ok"),
}

func checkLetInstanceSelector(t *testing.T, c letInstanceSelectorCase) {
	t.Helper()
	r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(c.files["Root.tla"]), Resolve: letCaseResolver(c.files)})
	require.NoError(t, err)
	require.Equal(t, CompletionComplete, r.Completion, "%+v", r.Diagnostics)
	class, got := letErrors(t, r)
	require.Equal(t, c.class, class, "%+v", got)
	var want []letSANYError
	for _, w := range c.want {
		want = append(want, letSANYError{line: w.line, col: w.col, message: letCollapse(w.message)})
	}
	remainingSortErrors(got)
	remainingSortErrors(want)
	require.Equal(t, want, got)
}

func TestLetInstanceSelectorCorpusCases(t *testing.T) {
	for _, c := range letInstanceSelectorCorpus {
		t.Run(c.name, func(t *testing.T) { checkLetInstanceSelector(t, c) })
	}
}

func TestLetInstanceSelectorVariants(t *testing.T) {
	for _, c := range letInstanceSelectorVariants {
		t.Run(c.name, func(t *testing.T) { checkLetInstanceSelector(t, c) })
	}
}

// TestLetInstanceSelectorBoundaries pins the shapes that stay incomplete:
// the bare instance name as a fact (SANY returns the marker itself), a fact
// that continues past the instance name, and a subexpression of an
// ASSUME/PROVE theorem, and the instance marker reached by a DEF entry or
// an operator argument (definitionLevelSelector). SANY accepts each of them
// except the arity-mismatched operator argument, where it reports
// "Expected arity 1 but found operator of arity 0." at 5:8.
func TestLetInstanceSelectorBoundaries(t *testing.T) {
	for _, c := range []letInstanceSelectorCase{
		letInstanceSelectorVariant("instance fact", letInstanceOpBare, "THEOREM TRUE BY Op!:!I", "ok"),
		letInstanceSelectorVariant("theorem fact", letInstanceOp, "THEOREM TRUE BY Op(1)!:!I!T", "ok"),
		letInstanceSelectorVariant("assume-prove theorem operand", letInstanceOp, "D == Op(1)!:!I!T2!1", "ok"),
		letInstanceSelectorVariant("DEF entry", letInstanceOpBare, "THEOREM TRUE BY DEF Op!:!I!A", "ok"),
		letInstanceSelectorVariant("operator argument", "Op == {LET I == INSTANCE M WITH c <- 0 IN 1}\nG(F(_)) == F(1)", "D == G(Op!1!I!B)", "ok"),
		letInstanceSelectorVariant("operator argument arity", letInstanceOpBare+"\nG(F(_)) == F(1)", "D == G(Op!:!I!A)", "semantic-error"),
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(c.files["Root.tla"]), Resolve: letCaseResolver(c.files)})
			require.NoError(t, err)
			require.Equal(t, CompletionIncomplete, r.Completion, "%+v", r.Diagnostics)
		})
	}
}
