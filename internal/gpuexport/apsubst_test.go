// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"io/fs"
	"testing"

	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

const apSubstDep = `---- MODULE Dep ----
EXTENDS Naturals
CONSTANT N
VARIABLE y
ASSUME Pos == N > 0
ASSUME N < 10
THEOREM Thm == N = N
Val == N
====
`

const apSubstFree = `---- MODULE Free ----
ASSUME Truth == TRUE
====
`

func exportAPSubst(t *testing.T, root string) *Document {
	t.Helper()
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		switch name {
		case "Dep":
			return modulegraph.Input{Path: "Dep.tla", Text: []byte(apSubstDep)}, nil
		case "Free":
			return modulegraph.Input{Path: "Free.tla", Text: []byte(apSubstFree)}, nil
		}
		return modulegraph.Input{}, fs.ErrNotExist
	}
	d, err := Export(context.Background(), modulegraph.Input{Path: "MC.tla", FileName: "MC", Text: []byte(root)}, resolve, "MC.cfg", []byte("INIT Init NEXT Next"))
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	return d
}

type apSubstGraph struct {
	byID map[uint64]semantic.ResolvedNode
	root semantic.ResolvedNode
}

func newAPSubstGraph(t *testing.T, d *Document) apSubstGraph {
	t.Helper()
	g := apSubstGraph{byID: map[uint64]semantic.ResolvedNode{}}
	for _, n := range d.Nodes {
		g.byID[n.ID] = n
	}
	g.root = g.byID[d.Root]
	return g
}

func (g apSubstGraph) symbol(t *testing.T, name string) semantic.ResolvedNode {
	t.Helper()
	id, ok := g.root.Symbols[name]
	if !ok {
		t.Fatalf("root has no symbol %q", name)
	}
	return g.byID[id]
}

func (g apSubstGraph) module(t *testing.T, name string) semantic.ResolvedNode {
	t.Helper()
	for _, n := range g.byID {
		if n.Kind == "module" && n.Name == name {
			return n
		}
	}
	t.Fatalf("no module %q", name)
	return semantic.ResolvedNode{}
}

// checkInstantiatedAssumption checks the SANY shape of an instantiated named ASSUME: a ThmOrAssumpDefNode in the
// instantiating module whose body is an APSubstInNode (exported as substIn) over the instantiated module's own body
// node, with the instance's substitutions (Generator.java's INSTANCE processing; TLC's Tool.evalImplApSubstInKind).
func checkInstantiatedAssumption(t *testing.T, g apSubstGraph, symbol string, value string, implicit bool) {
	t.Helper()
	def := g.symbol(t, symbol)
	if def.Kind != "assumeDefinition" || def.Module != g.root.ID {
		t.Fatalf("%s: got kind %q module %d, want an assumeDefinition of the root", symbol, def.Kind, def.Module)
	}
	wrap := g.byID[def.Body]
	if wrap.Kind != "substIn" {
		t.Fatalf("%s: body kind %q, want substIn", symbol, wrap.Kind)
	}
	dep := g.module(t, "Dep")
	if wrap.FromModule != g.root.ID || wrap.ToModule != dep.ID {
		t.Fatalf("%s: substIn from %d to %d, want %d to %d", symbol, wrap.FromModule, wrap.ToModule, g.root.ID, dep.ID)
	}
	original := g.byID[dep.Symbols["Pos"]]
	if original.Kind != "assumeDefinition" || wrap.Body != original.Body {
		t.Fatalf("%s: substIn body %d, want Dep!Pos's body %d", symbol, wrap.Body, original.Body)
	}
	if wrap.Level == nil || *wrap.Level != 0 {
		t.Fatalf("%s: substIn level %v, want constant level 0", symbol, wrap.Level)
	}
	// Dep has the parameters N and y; y is substituted implicitly by the root's own y in both forms.
	subs := map[string]semantic.Substitution{}
	for _, s := range wrap.Substitutions {
		subs[g.byID[s.Target].Name] = s
	}
	if len(subs) != 2 {
		t.Fatalf("%s: substitutions %+v, want N and y", symbol, wrap.Substitutions)
	}
	n := subs["N"]
	if got := g.byID[n.Value]; n.Implicit != implicit || got.Value == nil && value != "" || got.Value != nil && *got.Value != value {
		t.Fatalf("%s: N <- %+v (implicit %v), want %q (implicit %v)", symbol, got, n.Implicit, value, implicit)
	}
	// An implicit N is an application of the root's own constant N, not of another root symbol.
	if got := g.byID[n.Value]; implicit && (got.Kind != "apply" || got.Operator != g.root.Symbols["N"] || g.byID[got.Operator].Kind != "constant") {
		t.Fatalf("%s: implicit N <- %+v, want an application of the root's constant N (%d)", symbol, got, g.root.Symbols["N"])
	}
	// SANY writes an implicit substitution as an application of the instantiating module's same-named symbol.
	if y := subs["y"]; !y.Implicit || g.byID[g.byID[y.Value].Operator].Name != "y" || g.byID[g.byID[y.Value].Operator].Kind != "variable" {
		t.Fatalf("%s: y substitution %+v, want the root's y, implicit", symbol, y)
	}
}

// A named INSTANCE copies Dep's named assumption as TD!Pos and its theorem as TD!Thm. The assumption is exported
// with its substitutions; the theorem stays a body-less marker. An unnamed ASSUME is not copied.
func TestInstantiatedAssumptionNamedInstance(t *testing.T) {
	d := exportAPSubst(t, `---- MODULE MC ----
EXTENDS Naturals
VARIABLE y
TD == INSTANCE Dep WITH N <- 3
ASSUME TD!Pos
Init == y = 0
Next == y' = y
====
`)
	g := newAPSubstGraph(t, d)
	checkInstantiatedAssumption(t, g, "TD!Pos", "3", false)
	if thm := g.symbol(t, "TD!Thm"); thm.Kind != "theoremDefinition" || thm.Body != 0 {
		t.Fatalf("TD!Thm: %+v, want a theoremDefinition without a body", thm)
	}
	// The root's ASSUME applies TD!Pos.
	if len(g.root.Assumptions) != 1 {
		t.Fatalf("root assumptions %v, want one", g.root.Assumptions)
	}
	use := g.byID[g.byID[g.root.Assumptions[0]].Body]
	if use.Kind != "apply" || use.Operator != g.root.Symbols["TD!Pos"] {
		t.Fatalf("root ASSUME body %+v, want an application of TD!Pos", use)
	}
	// Only TD!Pos's body is wrapped: TD!Thm's statement is not exported, and Dep's unnamed ASSUME is not copied.
	bodies := map[uint64]bool{}
	for _, a := range g.module(t, "Dep").Assumptions {
		bodies[g.byID[a].Body] = true
	}
	wraps := 0
	for _, n := range d.Nodes {
		if n.Kind == "substIn" && bodies[n.Body] {
			wraps++
		}
	}
	if wraps != 1 {
		t.Fatalf("%d substIn nodes over Dep's assumptions, want only TD!Pos's", wraps)
	}
	if len(g.module(t, "Dep").Assumptions) != 2 {
		t.Fatalf("Dep assumptions %v, want Pos and the unnamed one", g.module(t, "Dep").Assumptions)
	}
}

// An unnamed INSTANCE with an implicit substitution (the root declares N) copies the assumption as Pos.
func TestInstantiatedAssumptionUnnamedImplicit(t *testing.T) {
	d := exportAPSubst(t, `---- MODULE MC ----
EXTENDS Naturals
CONSTANT N
VARIABLE y
INSTANCE Dep
Init == y = 0
Next == y' = y
====
`)
	g := newAPSubstGraph(t, d)
	checkInstantiatedAssumption(t, g, "Pos", "", true)
	for _, s := range g.byID[g.symbol(t, "Pos").Body].Substitutions {
		if v := g.byID[g.byID[s.Value].Operator]; v.Module != g.root.ID {
			t.Fatalf("implicit substitution value %+v, want the root's declaration", v)
		}
	}
}

// A parameter-free module's assumption is shared, not wrapped: SANY creates no APSubstInNode without substitutions.
func TestInstantiatedAssumptionParameterFree(t *testing.T) {
	d := exportAPSubst(t, `---- MODULE MC ----
EXTENDS Naturals
VARIABLE y
F == INSTANCE Free
Init == y = 0
Next == y' = y
====
`)
	g := newAPSubstGraph(t, d)
	def := g.symbol(t, "F!Truth")
	if def.Kind != "assumeDefinition" {
		t.Fatalf("F!Truth: %+v", def)
	}
	if body := g.byID[def.Body]; body.Kind == "substIn" {
		t.Fatalf("F!Truth body wrapped in substIn %+v; Free has no parameters", body)
	}
	for _, n := range d.Nodes {
		if n.Kind == "substIn" {
			t.Fatalf("unexpected substIn %+v", n)
		}
	}
}

// INSTANCE of an instance: the outer copy wraps the inner copy's substIn in its own.
func TestInstantiatedAssumptionNested(t *testing.T) {
	mid := `---- MODULE Mid ----
EXTENDS Naturals
CONSTANT M
VARIABLE y
D == INSTANCE Dep WITH N <- M + 1
====
`
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		switch name {
		case "Dep":
			return modulegraph.Input{Path: "Dep.tla", Text: []byte(apSubstDep)}, nil
		case "Mid":
			return modulegraph.Input{Path: "Mid.tla", Text: []byte(mid)}, nil
		}
		return modulegraph.Input{}, fs.ErrNotExist
	}
	root := `---- MODULE MC ----
EXTENDS Naturals
VARIABLE y
O == INSTANCE Mid WITH M <- 2
ASSUME O!D!Pos
Init == y = 0
Next == y' = y
====
`
	d, err := Export(context.Background(), modulegraph.Input{Path: "MC.tla", FileName: "MC", Text: []byte(root)}, resolve, "MC.cfg", []byte("INIT Init NEXT Next"))
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	g := newAPSubstGraph(t, d)
	outer := g.byID[g.symbol(t, "O!D!Pos").Body]
	if outer.Kind != "substIn" || outer.ToModule != g.module(t, "Mid").ID {
		t.Fatalf("O!D!Pos body %+v, want a substIn into Mid", outer)
	}
	inner := g.byID[outer.Body]
	if inner.Kind != "substIn" || inner.FromModule != g.module(t, "Mid").ID || inner.ToModule != g.module(t, "Dep").ID {
		t.Fatalf("inner body %+v, want Mid's substIn into Dep", inner)
	}
}
