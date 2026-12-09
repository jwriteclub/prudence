// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"testing"
)

// OpDefNode.match chapter. The OpApplNode constructor calls OpDefNode.match
// once its operands are set (OpApplNode.java:163). For a user-defined
// operator, an operator argument in a position whose formal parameter has
// arity 0 is "Operator used in argument number %s has incorrect number of
// arguments." (OpDefNode.java:844-853). A selector reaches it when a name
// conflict between two EXTENDS keeps the first module's I for the instance
// arguments (SymbolTable.addSymbol keeps the existing binding and warns),
// while I!Op exists only from the second: the arguments are generated
// against the first I's formals (Generator.java:922) and matched against
// the second's.

// operatorMatchCases are the recorded sany-conformance case and variants
// probed with the SANY v1.8.0 jar. want is SANY's error list in its printed
// order, whitespace runs collapsed.
var operatorMatchCases = []struct {
	id    string
	files map[string]string
	want  []letSANYError
}{
	{
		// model-hunt E-6098155ded5f, case files verbatim.
		id: "E-6098155ded5f",
		files: map[string]string{
			"E1.tla":   "---- MODULE E1 ----\nI(Op(_)) == INSTANCE TLC\n====\n",
			"E2.tla":   "---- MODULE E2 ----\nI(x) == INSTANCE Naturals\n====\n",
			"Root.tla": "---- MODULE Root ----\nEXTENDS E1, E2\nG(a) == a\nY == I(G)!Nat\n====\n",
		},
		want: []letSANYError{{"Root", 4, 6, "Operator used in argument number 1 has incorrect number of arguments."}},
	},
	{
		// The EXTENDS swapped: E2's I(x) is kept, so G is generated as an
		// expression and is rejected before any match.
		id: "swapped-extends",
		files: map[string]string{
			"E1.tla":   "---- MODULE E1 ----\nI(Op(_)) == INSTANCE TLC\n====\n",
			"E2.tla":   "---- MODULE E2 ----\nI(x) == INSTANCE Naturals\n====\n",
			"Root.tla": "---- MODULE Root ----\nEXTENDS E2, E1\nG(a) == a\nY == I(G)!Nat\n====\n",
		},
		want: []letSANYError{{"Root", 4, 8, "The operator G requires 1 arguments."}},
	},
	{
		// The reverse mismatch: an expression where I!Nat's formal is an
		// operator (OpDefNode.java:854-865).
		id: "expression-for-operator",
		files: map[string]string{
			"E1.tla":   "---- MODULE E1 ----\nI(x) == INSTANCE TLC\n====\n",
			"E2.tla":   "---- MODULE E2 ----\nI(Op(_)) == INSTANCE Naturals\n====\n",
			"Root.tla": "---- MODULE Root ----\nEXTENDS E1, E2\nG(a) == a\nY == I(1)!Nat\n====\n",
		},
		want: []letSANYError{{"Root", 4, 6, "Argument number 1 to operator 'I!Nat' should be a 1-parameter operator."}},
	},
	{
		// Two applications, each reporting only its mismatched first
		// argument.
		id: "two-parameters",
		files: map[string]string{
			"E1.tla":   "---- MODULE E1 ----\nI(Op(_), y) == INSTANCE TLC\n====\n",
			"E2.tla":   "---- MODULE E2 ----\nI(a, b) == INSTANCE Naturals\n====\n",
			"Root.tla": "---- MODULE Root ----\nEXTENDS E1, E2\nG(a) == a\nY == I(G, 1)!Nat\nZ == I(G, 2)!Nat\n====\n",
		},
		want: []letSANYError{
			{"Root", 4, 6, "Operator used in argument number 1 has incorrect number of arguments."},
			{"Root", 5, 6, "Operator used in argument number 1 has incorrect number of arguments."},
		},
	},
	{
		// The final selector's own argument fails first, while generating
		// it; the match of the whole application follows.
		id: "final-arguments",
		files: map[string]string{
			"E1.tla":   "---- MODULE E1 ----\nI(Op(_)) == INSTANCE TLC\n====\n",
			"E2.tla":   "---- MODULE E2 ----\nI(x) == INSTANCE N2\n====\n",
			"N2.tla":   "---- MODULE N2 ----\nF(y) == y\n====\n",
			"Root.tla": "---- MODULE Root ----\nEXTENDS E1, E2\nG(a) == a\nY == I(G)!F(G)\n====\n",
		},
		want: []letSANYError{
			{"Root", 4, 13, "The operator G requires 1 arguments."},
			{"Root", 4, 6, "Operator used in argument number 1 has incorrect number of arguments."},
		},
	},
}

func TestOperatorMatchCases(t *testing.T) {
	for _, c := range operatorMatchCases {
		t.Run(c.id, func(t *testing.T) {
			r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(c.files["Root.tla"]), Resolve: letCaseResolver(c.files)})
			if err != nil || r.Completion != CompletionComplete {
				t.Fatalf("%v %+v", err, r)
			}
			cleanCompareOrdered(t, cleanOrderedErrors(t, r), c.want)
		})
	}
}
