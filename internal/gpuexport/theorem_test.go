// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package gpuexport

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

const theoremSource = `---- MODULE Thm ----
EXTENDS Naturals
VARIABLE x
Init == x = 0
Next == x' = 1 - x
Inv == x \in {0, 1}
Spec == Init /\ [][Next]_x
THEOREM Safe == Spec => []Inv
<1>1. Init => Inv
  BY DEF Init, Inv
<1>2. Inv /\ [Next]_x => Inv'
  BY DEF Inv, Next
<1> QED
  BY <1>1, <1>2 DEF Spec
LEMMA Inv => x \in Nat
  OBVIOUS
====
`

func exportTheorem(source, cfg string) (*Document, error) {
	input := modulegraph.Input{Path: "Thm.tla", FileName: "Thm", Text: []byte(source)}
	return Export(context.Background(), input, nil, "Thm.cfg", []byte(cfg))
}

// TLC checks neither theorems nor proofs. The export keeps a marker for each
// and leaves the statement and the proof out of the graph.
func TestTheoremAndProofSkipped(t *testing.T) {
	d, err := exportTheorem(theoremSource, "INIT Init NEXT Next INVARIANT Inv")
	require.NoError(t, err)
	without, err := exportTheorem(theoremSource[:len(theoremSource)-len("THEOREM Safe == Spec => []Inv\n<1>1. Init => Inv\n  BY DEF Init, Inv\n<1>2. Inv /\\ [Next]_x => Inv'\n  BY DEF Inv, Next\n<1> QED\n  BY <1>1, <1>2 DEF Spec\nLEMMA Inv => x \\in Nat\n  OBVIOUS\n====\n")]+"====\n", "INIT Init NEXT Next INVARIANT Inv")
	require.NoError(t, err)

	var markers []semantic.ResolvedNode
	kinds := map[string]int{}
	for _, n := range d.Nodes {
		kinds[n.Kind]++
		if n.Kind == "theorem" || n.Kind == "theoremDefinition" {
			assert.Zero(t, n.Body, "theorem statement exported")
			assert.Empty(t, n.Args)
			n.ID, n.Module, n.SourceDefinition = 0, 0, 0
			markers = append(markers, n)
		}
	}
	// Three markers are the only nodes the theorems add: no statement, no
	// proof step and no temporal operator of Safe reaches the graph.
	assert.Equal(t, len(without.Nodes)+3, len(d.Nodes))
	assert.Equal(t, 2, kinds["theorem"])
	assert.Equal(t, 1, kinds["theoremDefinition"])
	got, err := json.Marshal(markers)
	require.NoError(t, err)
	assert.JSONEq(t, `[
 {"id":0,"kind":"theoremDefinition","name":"Safe","level":3,"arity":0,"span":{"source":"Thm","start":[8,1],"end":[14,24]}},
 {"id":0,"kind":"theorem","level":3,"span":{"source":"Thm","start":[8,1],"end":[14,24]}},
 {"id":0,"kind":"theorem","level":1,"span":{"source":"Thm","start":[15,1],"end":[16,9]}}
]`, string(got))
}

func TestTheoremReferencesRefused(t *testing.T) {
	uses := theoremSource[:len(theoremSource)-len("====\n")] + "Bad == Safe\n====\n"
	d, err := exportTheorem(uses, "INIT Init NEXT Next")
	assert.Nil(t, d)
	assert.ErrorContains(t, err, `unsupported reference to theorem "Safe"`)
	for _, cfg := range []string{"INIT Init NEXT Next INVARIANT Safe", "SPECIFICATION Safe", "INIT Init NEXT Next\nCONSTANT Inv <- Safe"} {
		d, err := exportTheorem(theoremSource, cfg)
		assert.Nil(t, d, cfg)
		assert.ErrorContains(t, err, "cfg names theorem Safe", cfg)
	}
}

// ASSUME and AXIOM are assumptions to TLC and keep their exported bodies.
func TestAssumptionsStillExported(t *testing.T) {
	source := "---- MODULE Thm ----\nVARIABLE x\nInit == x = 0\nNext == x' = x\nASSUME A == TRUE\nAXIOM B == TRUE\n====\n"
	d, err := exportTheorem(source, "INIT Init NEXT Next")
	require.NoError(t, err)
	kinds := map[string]int{}
	for _, n := range d.Nodes {
		kinds[n.Kind]++
		if n.Kind == "assume" || n.Kind == "assumeDefinition" {
			assert.NotZero(t, n.Body)
		}
	}
	assert.Equal(t, 2, kinds["assume"])
	assert.Equal(t, 2, kinds["assumeDefinition"])
	assert.Zero(t, kinds["theorem"]+kinds["theoremDefinition"])
}

// A LET inside a theorem's statement or proof is part of the theorem: SANY lists its definitions in the module's
// body definitions, but they stay out of the graph with the statement. Their bodies may name the theorem's NEW
// symbols, which have no exported form (tlapm's NaturalsInduction, RecursiveFcnOfNat).
func TestTheoremLocalDefinitionsSkipped(t *testing.T) {
	lib := "---- MODULE Lib ----\nTHEOREM LibT == ASSUME NEW E(_) PROVE LET h == E(1) IN h = h\n====\n"
	source := `---- MODULE Thm ----
EXTENDS Naturals, Lib
VARIABLE x
L == INSTANCE Lib
Init == x = 0
Next == x' = 1 - x
THEOREM T == ASSUME NEW D(_) PROVE LET f == D(1) IN f = f
<1> DEFINE g == D(2)
<1> QED
  OBVIOUS
====
`
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		if name == "Lib" {
			return modulegraph.Input{Path: "Lib.tla", Text: []byte(lib)}, nil
		}
		return modulegraph.Input{}, fmt.Errorf("module %q: %w", name, fs.ErrNotExist)
	}
	input := modulegraph.Input{Path: "Thm.tla", FileName: "Thm", Text: []byte(source)}
	d, err := Export(context.Background(), input, resolve, "Thm.cfg", []byte("INIT Init NEXT Next"))
	require.NoError(t, err)
	names := map[string]int{}
	for _, n := range d.Nodes {
		if n.Kind == "definition" {
			names[n.Name]++
		}
	}
	for _, name := range []string{"f", "g", "h", "L!h"} {
		assert.Zero(t, names[name], name)
	}
	assert.Equal(t, 1, names["Init"])
}
