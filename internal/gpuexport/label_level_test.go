// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package gpuexport

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

func nodeIndex(d *Document) map[uint64]semantic.ResolvedNode {
	nodes := make(map[uint64]semantic.ResolvedNode, len(d.Nodes))
	for _, n := range d.Nodes {
		nodes[n.ID] = n
	}
	return nodes
}

// A label's level is its body's (tla2sany LabelNode.getLevel), not the
// constant level of a node the level checker keeps no state for.
func TestLabelLevelIsBodyLevel(t *testing.T) {
	src := `---- MODULE Root ----
VARIABLE x
Init == x = 0
Next == P0:: x' = x
Inv == Q0:: x = 0
====
`
	d, err := Export(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(src)}, nil, "MC.cfg", []byte("INIT Init NEXT Next INVARIANT Inv"))
	require.NoError(t, err)
	nodes := nodeIndex(d)
	want := map[string]int{"P0": 2, "Q0": 1}
	seen := 0
	for _, n := range d.Nodes {
		if n.Kind != "label" {
			continue
		}
		seen++
		require.NotNil(t, n.Level, n.Name)
		require.NotNil(t, nodes[n.Body].Level, n.Name)
		assert.Equal(t, *nodes[n.Body].Level, *n.Level, "label %s", n.Name)
		assert.Equal(t, want[n.Name], *n.Level, "label %s", n.Name)
	}
	assert.Equal(t, 2, seen)
}
