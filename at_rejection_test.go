// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"strings"
	"testing"
)

// Ported from SANY v1.8.0 (tlaplus 5073dc5): ParseErrorTests.java adds three
// @ rejections, each checked by message substring as upstream does.
func TestAtRejectionParseErrors(t *testing.T) {
	cases := []struct{ body, want string }{
		{"op == @ :: 1", "cannot be used as a label name"},
		{"op == lab(@) :: TRUE", "cannot be used as a label parameter"},
		{"op == r.@", "cannot be used as a record field selector"},
		{"VARIABLE @", "cannot be used as an ordinary declared identifier"},
	}
	for _, c := range cases {
		t.Run(c.body, func(t *testing.T) {
			r := checkText(t, "", "Test.tla", "---- MODULE Test ----\n"+c.body+"\n====\n", noModules)
			if r.Completion != CompletionComplete {
				t.Fatalf("completion %v: %+v", r.Completion, r.Diagnostics)
			}
			for _, d := range r.Diagnostics {
				if d.Severity == SeverityError && strings.Contains(d.Message, c.want) {
					return
				}
			}
			t.Fatalf("no error containing %q: %+v", c.want, r.Diagnostics)
		})
	}
}

// Ported from SANY v1.8.0 TestSubexpressionSelectors.testAtPositionalSelector:
// !@ is still the positional selector, and op!@ is a legal operator argument.
// The matchFcnConst lookahead no longer reads @ \in or <<@>> \in as a binder,
// so these EXCEPT expressions still accept.
func TestAtLegitimateUsesAccepted(t *testing.T) {
	cases := []string{
		"op == \\E x \\in {0} : x = 0\nFoo(Op(_)) == Op(0)\ne == Foo(op!@)",
		"CONSTANT f, S, T\ne == [f EXCEPT ![1] = [@ \\in S -> T]]",
		"CONSTANT f, S, T\ne == [f EXCEPT ![1] = [<<@>> \\in S -> T]]",
	}
	for _, body := range cases {
		t.Run(body, func(t *testing.T) {
			r := checkText(t, "", "Test.tla", "---- MODULE Test ----\n"+body+"\n====\n", noModules)
			if r.Completion != CompletionComplete {
				t.Fatalf("completion %v: %+v", r.Completion, r.Diagnostics)
			}
			for _, d := range r.Diagnostics {
				if d.Severity == SeverityError {
					t.Fatalf("error: %+v", d)
				}
			}
		})
	}
}
