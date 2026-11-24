// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package gpuexport

import (
	"context"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

// With KeepOverridesUnapplied the graph is the parsed modules: every override
// travels only as a cfg_overrides record (claros $Wire.ConfigUnapplied).
func TestOverridesUnapplied(t *testing.T) {
	input := modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(overrideSource)}
	cfg := []byte("CONSTANTS C <- MCC K = 1 F <- MCF\nBound <- MCBound\nInv <- MCInv\nINIT Init NEXT Next INVARIANT Inv")
	d, err := ExportWith(context.Background(), input, nil, "MC.cfg", cfg, Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	assert.True(t, d.ConfigOverridesUnapplied)
	nodes := nodeIndex(d)
	symbols := nodes[d.Root].Symbols
	require.Len(t, d.ConfigOverrides, 4)
	for _, o := range d.ConfigOverrides {
		assert.Equal(t, symbols[o.Name], o.Target, "root symbol %s still names the replaced node", o.Name)
		assert.Equal(t, symbols[o.Override], o.Definition, o.Override)
		assert.NotEqual(t, o.Target, o.Definition, o.Name)
	}
	count := map[uint64]int{}
	for _, n := range d.Nodes {
		count[n.Operator]++
	}
	// Init and MCInv read C, Next applies F and reads Bound, Pick(F) passes
	// F: the uses stay on the replaced nodes and the replacements are unused.
	assert.Equal(t, 2, count[symbols["C"]], "Init and MCInv read C")
	assert.Equal(t, 2, count[symbols["F"]], "Next applies F and Inv passes it")
	assert.Equal(t, 1, count[symbols["Bound"]], "Next reads Bound")
	assert.Zero(t, count[symbols["MCC"]])
	assert.Zero(t, count[symbols["MCF"]])
	assert.Zero(t, count[symbols["MCBound"]])

	applied, err := Export(context.Background(), input, nil, "MC.cfg", cfg)
	require.NoError(t, err)
	assert.False(t, applied.ConfigOverridesUnapplied)
	assert.Equal(t, nodeIndex(applied)[applied.Root].Symbols["MCC"], nodeIndex(applied)[applied.Root].Symbols["C"], "the default still applies overrides")
}

// A consumer that applies the overrides itself reads an INSTANCE
// substitution before the override, as TLC does, so the graph keeps both as
// parsed; a cycle through an override still marks its definitions recursive.
func TestOverridesUnappliedInstanceAndCycle(t *testing.T) {
	src := "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT C\nD == C + 1\nVARIABLE x\nInit == x = 0\nNext == x' = x\n====\n"
	input := modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(src)}
	d, err := ExportWith(context.Background(), input, nil, "MC.cfg", []byte("CONSTANT C <- D\nINIT Init NEXT Next"), Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	nodes := nodeIndex(d)
	symbols := nodes[d.Root].Symbols
	assert.True(t, nodes[symbols["D"]].Recursive)
	count := map[uint64]int{}
	for _, n := range d.Nodes {
		count[n.Operator]++
	}
	assert.Equal(t, 1, count[symbols["C"]], "D still reads C")

	shared := map[string]string{"Shared": "---- MODULE Shared ----\nEXTENDS Naturals\nCONSTANT N\nAlt == 7\nBoth == Alt + N\n====\n"}
	root := "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared WITH N <- 42\nVARIABLE x\nInit == x = I!Both\nNext == x' = x\n====\n"
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		text, ok := shared[name]
		if !ok {
			return modulegraph.Input{}, fs.ErrNotExist
		}
		return modulegraph.Input{Path: name + ".tla", Text: []byte(text)}, nil
	}
	d, err = ExportWith(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(root)}, resolve, "MC.cfg", []byte("CONSTANT N <- Alt\nINIT Init NEXT Next"), Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	target := d.ConfigOverrides[0].Target
	bound := false
	for _, n := range d.Nodes {
		for _, sub := range n.Substitutions {
			bound = bound || sub.Target == target
		}
	}
	assert.True(t, bound, "the substitution still binds N")
}
