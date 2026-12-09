// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	stdcontext "context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

// instanceMarkerDiagnostics analyses root with the named modules available
// and renders each diagnostic as "line:col-line:col message".
func instanceMarkerDiagnostics(t *testing.T, root string, modules map[string]string) []string {
	t.Helper()
	a, err := modulegraph.AcquireFlatExternal(stdcontext.Background(), modulegraph.Input{Path: "Root", Text: []byte(root)}, func(_ stdcontext.Context, n string) (modulegraph.Input, error) {
		text, ok := modules[n]
		if !ok {
			return modulegraph.Input{}, fmt.Errorf("unknown module %s", n)
		}
		return modulegraph.Input{Path: n, Text: []byte(text)}, nil
	}, modulegraph.AcquisitionLimits{MaxDepth: 1000, MaxVisits: 10000, MaxUnits: 100, MaxEdges: 100, MaxNodes: 10000, MaxSourceBytes: 10240, MaxTotalBytes: 102400})
	require.NoError(t, err)
	msgs, examined, _, err := analyzeFlatExternalOwned(stdcontext.Background(), a, 1000)
	require.NoError(t, err)
	require.True(t, examined)
	out := make([]string, 0, len(msgs))
	for _, d := range msgs {
		s, err := d.Render()
		require.NoError(t, err)
		l := d.Location
		out = append(out, fmt.Sprintf("%d:%d-%d:%d %s", l.BeginLine, l.BeginColumn, l.EndLine, l.EndColumn, s))
	}
	return out
}

// An implicit substitution c <- c whose RHS resolves to a module instance
// builds an OpApplNode over a ModuleInstanceKind OpDefNode
// (SubstInNode.java:191), which OpDefNode.match rejects before any arity
// check (OpDefNode.java:766-772). Expected outputs come from SANY v1.8.0.
func TestImplicitSubstitutionOfModuleInstance(t *testing.T) {
	n := "---- MODULE N ----\n====\n"
	nx := "---- MODULE N ----\nCONSTANT x\n====\n"
	cases := []struct {
		name, root, n, m string
		want             []string
	}{
		{
			// model-hunt E-eced3b45dc50
			name: "constant",
			root: "---- MODULE Root ----\nI == INSTANCE N\nJ == INSTANCE M\n====\n",
			n:    n,
			m:    "---- MODULE M ----\nCONSTANT I\n====\n",
			want: []string{"3:1-3:15 Module instance identifier where operator should be."},
		},
		{
			// The instance marker's arity is not reported.
			name: "parameterised instance",
			root: "---- MODULE Root ----\nI(x) == INSTANCE N\nJ == INSTANCE M\n====\n",
			n:    nx,
			m:    "---- MODULE M ----\nCONSTANT I\n====\n",
			want: []string{"3:1-3:15 Module instance identifier where operator should be."},
		},
		{
			name: "variable",
			root: "---- MODULE Root ----\nCONSTANT x\nI == INSTANCE N\nJ == INSTANCE M\n====\n",
			n:    nx,
			m:    "---- MODULE M ----\nVARIABLE I\n====\n",
			want: []string{"4:1-4:15 Module instance identifier where operator should be."},
		},
		{
			// The implicit substitution is reported before the explicit one
			// overrides it.
			name: "explicit override",
			root: "---- MODULE Root ----\nCONSTANT x\nI == INSTANCE N\nJ == INSTANCE M WITH I <- I\n====\n",
			n:    nx,
			m:    "---- MODULE M ----\nCONSTANT I\n====\n",
			want: []string{
				"4:1-4:27 Module instance identifier where operator should be.",
				"4:27-4:27 Operator name I is incomplete.",
			},
		},
		{
			// Two markers give the same message at the same location once.
			name: "unnamed instance",
			root: "---- MODULE Root ----\nCONSTANT x\nI == INSTANCE N\nK(y) == INSTANCE N WITH x <- y\nINSTANCE M\n====\n",
			n:    nx,
			m:    "---- MODULE M ----\nCONSTANT I, K\n====\n",
			want: []string{"5:1-5:10 Module instance identifier where operator should be."},
		},
		{
			// A LET-level instance.
			name: "let instance",
			root: "---- MODULE Root ----\nCONSTANT x\nI == INSTANCE N\nFoo == LET G == INSTANCE M IN TRUE\n====\n",
			n:    nx,
			m:    "---- MODULE M ----\nCONSTANT I\n====\n",
			want: []string{"4:12-4:26 Module instance identifier where operator should be."},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := instanceMarkerDiagnostics(t, tc.root, map[string]string{"N": tc.n, "M": tc.m})
			require.Equal(t, tc.want, got)
		})
	}
}
