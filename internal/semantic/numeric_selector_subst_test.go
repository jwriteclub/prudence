// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	stdcontext "context"
	"testing"

	"github.com/stretchr/testify/require"
)

// A selection made through an instance (B == I!Op!1) leaves B's body as
// $Nop(SubstInNode). Selecting an operand of that SubstInNode reaches the
// final else of selectorToNode's FindingSubExpr case, which throws
// "Internal error: Unknown node kind." at the selector (Generator.java:1535-1541),
// whatever form the selector takes and before any selector arguments are
// generated. Expected outputs were taken from SANY v1.8.0 (model-hunt case
// E-c1417e54711a and probed variants).
func TestNumericSelectorIntoSubstInNodeAborts(t *testing.T) {
	const prefix = "---- MODULE Root ----\n---- MODULE N ----\nCONSTANT c\nOp == {c, 1}\n====\nI == INSTANCE N WITH c <- 2\nB == I!Op!1\n"
	cases := []struct {
		label string
		body  string
		want  []string
	}{
		{"numeric", "C == B!1!1", []string{"8:10-8:10 Internal error: Unknown node kind."}},
		{"first operand", "C == B!1!<<", []string{"8:10-8:11 Internal error: Unknown node kind."}},
		{"at selector", "C == B!1!@", []string{"8:10-8:10 Internal error: Unknown node kind."}},
		{"argument selector", "C == B!1!(3)", []string{"8:10-8:12 Internal error: Unknown node kind."}},
		{"longer chain", "C == B!1!1!1", []string{"8:10-8:10 Internal error: Unknown node kind."}},
		{"inside LET", "C == LET D == B!1!2 IN D", []string{"8:19-8:19 Internal error: Unknown node kind."}},
		{"earlier error kept", "X == y\nC == B!1!1", []string{
			"8:6-8:6 Unknown operator: `y'.",
			"9:10-9:10 Internal error: Unknown node kind.",
		}},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			src := prefix + c.body + "\n====\n"
			g, _, err := analyzeOwned(stdcontext.Background(), parsedModule(t, src), 0)
			abort, ok := err.(*Abort)
			require.True(t, ok, "err=%v", err)
			require.Equal(t, "Internal error: Unknown node kind.", abort.Detail.Format)
			require.Equal(t, 4003, abort.Detail.Code.Value)
			require.Equal(t, c.want, renderedDiagnostics(t, g))
		})
	}
}

// Selecting the SubstInNode itself, without going into it, is accepted.
func TestNumericSelectorOfSubstInNodeAccepted(t *testing.T) {
	src := "---- MODULE Root ----\n---- MODULE N ----\nCONSTANT c\nOp == {c, 1}\n====\nI == INSTANCE N WITH c <- 2\nB == I!Op!1\nC == B!1\n====\n"
	g, _, err := analyzeOwned(stdcontext.Background(), parsedModule(t, src), 0)
	require.NoError(t, err)
	require.Empty(t, renderedDiagnostics(t, g))
}
