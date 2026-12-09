// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"strings"
	"testing"
)

// A LET RECURSIVE declaration whose definition has another number of formals
// keeps its declared arity and takes the definition's params
// (Generator.java:2599-2617). selectorToNode checks a selected operator
// against the declared arity (1684-1700) and builds its LAMBDA from the
// params (1719-1779, 2004-2034), so an operator argument selected through
// Op!:!R can pass the first check and fail the second; in expression mode
// the argument count follows the params (2036-2046), the arguments past the
// params are nullOAN (4313-4333), and OpDefNode.match compares the params
// (OpDefNode.java:808-819). Every want below is stock SANY v1.8.0 output in
// emission order.
func TestRecursiveArityMismatchSelectors(t *testing.T) {
	cases := []struct {
		name, text string
		want       []letSANYError
	}{
		{
			// model-hunt E-7f1ed46bfc37 (sany-conformance, Apache-2.0).
			name: "E-7f1ed46bfc37",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == a\n         IN x\nG(P(_,_)) == 0\nH == G(Op!:!R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 8, "Expected operator argument with arity 2 but found one of arity 3."},
				{"Root", 6, 6, "Argument number 1 to operator 'G' should be a 2-parameter operator."},
			},
		},
		{
			name: "fewer formals than declared",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_,_)\n             R(a) == a\n         IN x\nG(P(_,_,_)) == 0\nH == G(Op!:!R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 8, "Expected operator argument with arity 3 but found one of arity 2."},
				{"Root", 6, 6, "Argument number 1 to operator 'G' should be a 3-parameter operator."},
			},
		},
		{
			name: "declared arity checked first",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == a\n         IN x\nG(P(_,_,_)) == 0\nH == G(Op!:!R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 8, "Expected arity 3 but found operator of arity 2."},
				{"Root", 6, 6, "Argument number 1 to operator 'G' should be a 3-parameter operator."},
			},
		},
		{
			name: "no enclosing params selects the operator itself",
			text: "---- MODULE Root ----\nOp == LET RECURSIVE R(_)\n          R(a, b) == a\n      IN 1\nG(P(_)) == 0\nH == G(Op!:!R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 11, "Definition of R has different arity than its RECURSIVE declaration."},
			},
		},
		{
			name: "nested LET operator argument",
			text: "---- MODULE Root ----\nOp(x) == LET A(y) == LET RECURSIVE R(_)\n                         R(a, b) == a\n                     IN y\n         IN x\nG(P(_,_,_)) == 0\nH == G(Op!:!A!:!R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 26, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 7, 8, "Expected operator argument with arity 3 but found one of arity 4."},
				{"Root", 7, 6, "Argument number 1 to operator 'G' should be a 3-parameter operator."},
			},
		},
		{
			name: "expression with more formals than declared",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == a\n         IN x\nH == Op(1)!:!R(2)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 6, "Expected 3 arguments but found 2."},
			},
		},
		{
			name: "expression without enclosing params",
			text: "---- MODULE Root ----\nOp == LET RECURSIVE R(_)\n          R(a, b) == a\n      IN 1\nH == Op!:!R(2)\n====\n",
			want: []letSANYError{
				{"Root", 3, 11, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 6, "Wrong number of arguments (1) given to operator 'R', which requires 2 arguments."},
			},
		},
		{
			name: "expression argument past the formals",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_,_)\n             R(a) == a\n         IN x\nH == Op(1)!:!R(2, 3)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 6, "Expected 2 arguments but found 3."},
			},
		},
		{
			name: "expression continuing into a label",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_,_)\n             R(a) == lab :: a\n         IN x\nH == Op(1)!:!R(2, 3)!lab\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 6, "Expected 2 arguments but found 3."},
			},
		},
		{
			name: "nested LET expression",
			text: "---- MODULE Root ----\nOp(x) == LET A(y) == LET RECURSIVE R(_)\n                         R(a, b) == a\n                     IN y\n         IN x\nH == Op(1)!:!A(2)!:!R(3)\n====\n",
			want: []letSANYError{
				{"Root", 3, 26, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 6, "Expected 4 arguments but found 3."},
			},
		},
		{
			// definitionLevelSelector: the declared arity is checked
			// before the label, the definition's params are carried
			// (Generator.java:982-995) and counted at 1684-1700.
			name: "operator argument through a label, params agree",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == lab :: a\n         IN x\nG(P(_,_,_)) == 0\nH == G(Op!:!R!lab)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
			},
		},
		{
			name: "operator argument through a label, params differ",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == lab :: a\n         IN x\nG(P(_,_)) == 0\nH == G(Op!:!R!lab)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 8, "Expected arity 2 but found operator of arity 3."},
				{"Root", 6, 6, "Argument number 1 to operator 'G' should be a 2-parameter operator."},
			},
		},
		{
			name: "operator argument through a label, fewer formals",
			text: "---- MODULE Root ----\nOp == LET RECURSIVE R(_,_)\n          R(a) == lab :: a\n      IN 0\nG(P(_,_)) == 0\nH == G(Op!:!R!lab)\n====\n",
			want: []letSANYError{
				{"Root", 3, 11, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 6, 8, "Expected arity 2 but found operator of arity 1."},
				{"Root", 6, 6, "Argument number 1 to operator 'G' should be a 2-parameter operator."},
			},
		},
		{
			name: "expression through a label checks the declared arity",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == lab :: a\n         IN x\nH == Op(1)!:!R(2, 3)!lab\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 15, "The operator R requires 1 arguments."},
			},
		},
		{
			name: "expression through a label, fewer formals",
			text: "---- MODULE Root ----\nOp(y) == LET RECURSIVE R(_,_)\n          R(a) == lab :: a\n      IN y\nH == Op(0)!:!R(1, 2)!lab\n====\n",
			want: []letSANYError{
				{"Root", 3, 11, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 6, "Expected 2 arguments but found 3."},
			},
		},
		{
			name: "module-level operator argument with more formals",
			text: "---- MODULE Root ----\nRECURSIVE R(_,_)\nR(a) == a\nG(P(_)) == 0\nH == G(R)\n====\n",
			want: []letSANYError{
				{"Root", 3, 1, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 5, 8, "Expected arity 1 but found operator of arity 2."},
				{"Root", 5, 6, "Argument number 1 to operator 'G' should be a 1-parameter operator."},
			},
		},
		{
			name: "direct application keeps the match error",
			text: "---- MODULE Root ----\nOp(x) == LET RECURSIVE R(_)\n             R(a, b) == a\n         IN R(x)\n====\n",
			want: []letSANYError{
				{"Root", 3, 14, "Definition of R has different arity than its RECURSIVE declaration."},
				{"Root", 4, 13, "Wrong number of arguments (1) given to operator 'R', which requires 2 arguments."},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(c.text)})
			if err != nil || r.Completion != CompletionComplete {
				t.Fatalf("%v %+v", err, r.Diagnostics)
			}
			cleanCompareOrdered(t, cleanOrderedErrors(t, r), c.want)
		})
	}
}

// TestRecursiveFewerFormalsOperatorArgumentIsIncomplete covers an operator
// declared RECURSIVE with more parameters than its definition has, passed as
// an operator argument of the declared arity. OpDefNode.matchingOpArgOperand
// reads getParams()[j] for every j below getArity() (OpDefNode.java:725-729),
// so stock SANY v1.8.0 throws ArrayIndexOutOfBoundsException at
// OpDefNode.java:726 on each of these inputs and reports no semantic errors.
// The exception is not modeled; prudence stays incomplete.
func TestRecursiveFewerFormalsOperatorArgumentIsIncomplete(t *testing.T) {
	cases := []struct{ name, text string }{
		{"module level", "---- MODULE Root ----\nRECURSIVE R(_,_)\nR(a) == a\nG(P(_,_)) == 0\nH == G(R)\n====\n"},
		{"selected from a LET", "---- MODULE Root ----\nOp == LET RECURSIVE R(_,_)\n          R(a) == a\n      IN 0\nG(P(_,_)) == 0\nH == G(Op!:!R)\n====\n"},
		{"inside the LET", "---- MODULE Root ----\nOp == LET RECURSIVE R(_,_)\n          R(a) == a\n          G(P(_,_)) == 0\n      IN G(R)\n====\n"},
		{"higher-order formal before the gap", "---- MODULE Root ----\nRECURSIVE R(_,_,_)\nR(a, F(_)) == a\nG(P(_,_,_)) == 0\nH == G(R)\n====\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(c.text)})
			if err != nil {
				t.Fatal(err)
			}
			if r.Completion != CompletionIncomplete {
				t.Fatalf("completion %v: %+v", r.Completion, r.Diagnostics)
			}
			last := r.Diagnostics[len(r.Diagnostics)-1]
			if last.Code != CodeIncomplete || !strings.Contains(last.Message, "generator.construct.match-operator-argument-params") {
				t.Fatalf("last diagnostic %+v", last)
			}
		})
	}
}
