// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	stdcontext "context"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

func innerContextAcquire(t *testing.T, root string) *modulegraph.Acquisition {
	t.Helper()
	a, err := modulegraph.AcquireFlatExternal(stdcontext.Background(), modulegraph.Input{Path: "A", Text: []byte(root)}, func(_ stdcontext.Context, _ string) (modulegraph.Input, error) {
		return modulegraph.Input{}, os.ErrNotExist
	}, modulegraph.AcquisitionLimits{MaxDepth: 1000, MaxVisits: 10000, MaxUnits: 100, MaxEdges: 100, MaxNodes: 10000, MaxSourceBytes: 10240, MaxTotalBytes: 102400})
	require.NoError(t, err)
	return a
}

func innerContextRender(t *testing.T, details []Detail) []string {
	t.Helper()
	var out []string
	for _, d := range details {
		s, err := d.Render()
		require.NoError(t, err)
		l := d.Location
		out = append(out, fmt.Sprintf("%d:%d-%d:%d %s", l.BeginLine, l.BeginColumn, l.EndLine, l.EndColumn, s))
	}
	return out
}

// processExtendsList throws its "Could not find module" INTERNAL_ERROR
// (Generator.java:2341-2352): the flat driver returns the unwrapped Errors
// abort, whose detail is the last logged message. Single-tree analysis has
// no external table to consult and stays incomplete.
func TestExtendsInnerModuleOfPeerAborts(t *testing.T) {
	src := "---- MODULE A ----\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS C, P\n====\n====\n"
	details, _, _, err := analyzeFlatExternalOwned(stdcontext.Background(), innerContextAcquire(t, src), 1000)
	abort, ok := err.(*Abort)
	require.True(t, ok, "error %v", err)
	require.True(t, sourceAbort(abort, details))
	require.Equal(t, []string{"7:9-7:9 Could not find module C"}, innerContextRender(t, details))

	_, _, err = analyzeOwned(stdcontext.Background(), parsedModule(t, src), 0)
	require.ErrorIs(t, err, ErrPortIncomplete)
}

// processModuleDefinition returns nullODN after its "does not have a
// context" error without popping parmCtxt (Generator.java:4805-4812). The
// leaked parameter context shifts every later popContext by one, so the
// operator's own parameter context stays pushed and the definitions that
// follow land in it instead of the module context.
func TestModuleDefinitionWithoutContextLeaksParameters(t *testing.T) {
	src := "---- MODULE A ----\nX(a) == LET Z(b) == INSTANCE C IN b\nW == a\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n"
	details, _, root, err := analyzeFlatExternalOwned(stdcontext.Background(), innerContextAcquire(t, src), 1000)
	require.NoError(t, err)
	require.NotNil(t, root)
	require.Equal(t, []string{"2:30-2:30 Module C does not have a context."}, innerContextRender(t, details))
	for _, v := range root.context.orderedValues() {
		if d, ok := v.(*userOpDefNode); ok {
			require.NotContains(t, []string{"X", "W", "Y"}, d.name.text, "definition joined the module context")
		}
	}

	_, _, err = analyzeOwned(stdcontext.Background(), parsedModule(t, src), 0)
	require.ErrorIs(t, err, ErrPortIncomplete)
}
