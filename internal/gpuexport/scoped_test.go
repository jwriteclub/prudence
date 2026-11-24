// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"io/fs"
	"sort"
	"strings"
	"testing"

	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

// The shape of tlx's OvrEntryM test: `Ok <-[Base] MyOk` replaces the body of Base's Ok, which the extended Ok, the
// named instance's B!Ok and a LET instance's L!Ok all share. TLC 2026.11.15 passes this spec's ASSUME, which holds
// only if every copy evaluates MyOk (with N = 5, an unreplaced Ok(3) is TRUE).
const scopedBase = `---- MODULE Base ----
EXTENDS Naturals
CONSTANT N
VARIABLE x
Ok(v) == v < N
Twice == 2 * N
Init == x = 0
Next == x' = x
====
`

const scopedRoot = `---- MODULE MC ----
EXTENDS Base
B == INSTANCE Base
MyOk(v) == v < 2
ASSUME <<Ok(1), Ok(3), B!Ok(3), LET L == INSTANCE Base IN L!Ok(3)>> = <<TRUE, FALSE, FALSE, FALSE>>
Spec == Init /\ [][B!Next]_x
====
`

func exportScoped(root, cfg string, opts Options) (*Document, error) {
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		if name != "Base" {
			return modulegraph.Input{}, fs.ErrNotExist
		}
		return modulegraph.Input{Path: "Base.tla", Text: []byte(scopedBase)}, nil
	}
	return ExportWith(context.Background(), modulegraph.Input{Path: "MC.tla", FileName: "MC", Text: []byte(root)}, resolve, "MC.cfg", []byte(cfg), opts)
}

type scopedGraph struct {
	byID map[uint64]semantic.ResolvedNode
	top  uint64
}

func newScopedGraph(d *Document) scopedGraph {
	g := scopedGraph{byID: map[uint64]semantic.ResolvedNode{}, top: d.Root}
	for _, n := range d.Nodes {
		g.byID[n.ID] = n
	}
	return g
}

func (g scopedGraph) root() semantic.ResolvedNode { return g.byID[g.top] }

func (g scopedGraph) module(name string) semantic.ResolvedNode {
	for _, n := range g.byID {
		if n.Kind == "module" && n.Name == name {
			return n
		}
	}
	return semantic.ResolvedNode{}
}

func TestScopedOverrideReachesEveryCopy(t *testing.T) {
	const cfg = "CONSTANT N = 5\nCONSTANT Ok <- [Base] MyOk\nSPECIFICATION Spec\n"
	plain, err := exportScoped(scopedRoot, "CONSTANT N = 5\nSPECIFICATION Spec\n", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []Options{{}, {KeepOverridesUnapplied: true}} {
		d, err := exportScoped(scopedRoot, cfg, opts)
		if err != nil {
			t.Fatal(err)
		}
		g := newScopedGraph(d)
		base := g.module("Base")
		myOk := g.root().Symbols["MyOk"]
		var names []string
		targets := map[uint64]bool{}
		for _, o := range d.ConfigOverrides {
			if o.Module != "Base" || o.Scope != base.ID || o.Definition != myOk || o.Override != "MyOk" {
				t.Fatalf("record %+v, want module Base (%d) and definition MyOk (%d)", o, base.ID, myOk)
			}
			names = append(names, o.Name)
			targets[o.Target] = true
		}
		sort.Strings(names)
		// Base's Ok is the root's Ok through EXTENDS; B!Ok and L!Ok are INSTANCE copies over the same body.
		if strings.Join(names, " ") != "B!Ok L!Ok Ok" {
			t.Fatalf("replaced %v, want Ok, B!Ok and L!Ok", names)
		}
		if !targets[base.Symbols["Ok"]] || base.Symbols["Ok"] != newScopedGraph(plain).root().Symbols["Ok"] {
			t.Fatalf("Base!Ok %d not replaced", base.Symbols["Ok"])
		}
		for _, n := range d.Config {
			if n.Module != "" {
				t.Fatalf("scoped override left in cfg: %+v", n)
			}
		}
		uses := map[uint64]int{}
		for _, n := range d.Nodes {
			if n.Kind == "apply" {
				uses[n.Operator]++
			}
		}
		if opts.KeepOverridesUnapplied {
			if len(d.Nodes) != len(plain.Nodes) || uses[myOk] != 0 {
				t.Fatalf("unapplied export changed the graph: %d nodes (plain %d), %d uses of MyOk", len(d.Nodes), len(plain.Nodes), uses[myOk])
			}
			continue
		}
		for id := range targets {
			if uses[id] != 0 {
				t.Fatalf("definition %d still applied %d times", id, uses[id])
			}
		}
		if uses[myOk] != 4 {
			t.Fatalf("MyOk applied %d times, want the ASSUME's 4", uses[myOk])
		}
		if g.root().Symbols["Ok"] != myOk || g.root().Symbols["B!Ok"] != myOk {
			t.Fatalf("root symbols Ok %d, B!Ok %d, want MyOk %d", g.root().Symbols["Ok"], g.root().Symbols["B!Ok"], myOk)
		}
	}
}

// The Paxos model shape: the root extends a module that instantiates the scoped module, and a root override of a
// definition with the same name replaces a different definition. TLC 2026.11.15 passes this model and, without the
// scoped override, stops at the non-enumerable `\E b \in Nat` inside V!Big.
func TestScopedOverrideBesideRootOverride(t *testing.T) {
	inner := `---- MODULE Inner ----
EXTENDS Naturals
Ballot == Nat
Big == \E b \in Ballot : b > 3
====
`
	outer := `---- MODULE Outer ----
EXTENDS Naturals
VARIABLE x
Ballot == Nat
V == INSTANCE Inner
Init == x = 0
Next == x' = x
Inv == ~V!Big /\ x \in Ballot
====
`
	root := `---- MODULE MC ----
EXTENDS Outer
MCBallot == 0..2
====
`
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		switch name {
		case "Inner":
			return modulegraph.Input{Path: "Inner.tla", Text: []byte(inner)}, nil
		case "Outer":
			return modulegraph.Input{Path: "Outer.tla", Text: []byte(outer)}, nil
		}
		return modulegraph.Input{}, fs.ErrNotExist
	}
	d, err := Export(context.Background(), modulegraph.Input{Path: "MC.tla", FileName: "MC", Text: []byte(root)}, resolve, "MC.cfg",
		[]byte("CONSTANTS Ballot <- MCBallot\n  Ballot <-[Inner] MCBallot\nINIT Init NEXT Next INVARIANT Inv"))
	if err != nil {
		t.Fatal(err)
	}
	g := newScopedGraph(d)
	byTarget := map[uint64]Override{}
	for _, o := range d.ConfigOverrides {
		byTarget[o.Target] = o
	}
	if o := byTarget[g.module("Outer").Symbols["Ballot"]]; o.Module != "" {
		t.Fatalf("Outer!Ballot: %+v, want the root override", o)
	}
	if o := byTarget[g.module("Inner").Symbols["Ballot"]]; o.Module != "Inner" {
		t.Fatalf("Inner!Ballot: %+v, want the scoped override", o)
	}
	if o := byTarget[g.module("Outer").Symbols["V!Ballot"]]; o.Module != "Inner" || o.Name != "V!Ballot" {
		t.Fatalf("V!Ballot: %+v, want the scoped override", o)
	}
	if len(d.ConfigOverrides) != 3 {
		t.Fatalf("overrides %+v, want 3", d.ConfigOverrides)
	}
}

// TLC's own errors (unknown module, a declaration on the left) and the shapes the export refuses for root overrides.
func TestScopedOverrideRefusals(t *testing.T) {
	param := strings.Replace(scopedRoot, "B == INSTANCE Base", "P(n) == INSTANCE Base\nB == INSTANCE Base", 1)
	for _, c := range []struct{ root, cfg, why string }{
		{scopedRoot, "CONSTANT N = 5 Ok <- [Nowhere] MyOk SPECIFICATION Spec", "module Nowhere is not in the specification"},
		{scopedRoot, "CONSTANT N <- [Base] Twice SPECIFICATION Spec", "left side is not a definition of module Base"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] Twice SPECIFICATION Spec", "arity 1, replaced by arity 0"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] Ok SPECIFICATION Spec", "the replacement is itself replaced"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] MyOk Ok <- [Base] MyOk SPECIFICATION Spec", "replaced twice"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] MyOk Ok <- [MC] MyOk SPECIFICATION Spec", "replaced twice"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] MyOk MyOk <- [MC] Ok SPECIFICATION Spec", "chained overrides"},
		{scopedRoot, "CONSTANT N = 5 Ok <- [Base] Spec SPECIFICATION Spec", "arity 1, replaced by arity 0"},
		{scopedRoot, "CONSTANT N = 5 Twice <- [Base] Spec SPECIFICATION Spec", "higher level"},
		{param, "CONSTANT N = 5 Ok <- [Base] MyOk SPECIFICATION Spec", "P!Ok has arity 2, replaced by arity 1"},
		{scopedRoot, "CONSTANT N = 5 Ok = [Base] 1 SPECIFICATION Spec", "module-scoped assignment =[M] unsupported"},
	} {
		d, err := exportScoped(c.root, c.cfg, Options{})
		if d != nil || err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: got %v, want %q", c.cfg, err, c.why)
		}
	}
}

// A scoped replacement that reaches its own target is recursive under the
// override (TLC overflows once Twice is used); the export
// keeps it and marks the replacement recursive.
func TestScopedOverrideCycleMarkedRecursive(t *testing.T) {
	cycle := strings.Replace(scopedRoot, "MyOk(v) == v < 2", "MyOk(v) == v < 2\nMyTwice == B!Twice + 1", 1)
	d, err := exportScoped(cycle, "CONSTANT N = 5 Twice <- [Base] MyTwice SPECIFICATION Spec", Options{})
	if err != nil {
		t.Fatal(err)
	}
	g := newScopedGraph(d)
	if id := g.module("MC").Symbols["MyTwice"]; !nodeIndex(d)[id].Recursive {
		t.Fatalf("MyTwice is not marked recursive")
	}
}

// TLC replaces a standard module's definition the same way: `Nat <-[Naturals] MyNat` makes `5 \notin Nat` hold
// (TLC 2026.11.15; without the override the assumption is false).
func TestScopedOverrideOfStandardDefinition(t *testing.T) {
	root := `---- MODULE MC ----
EXTENDS Naturals
MyNat == 0..2
VARIABLE x
ASSUME 5 \notin Nat
Init == x = 0
Next == x' = x
====
`
	for _, scope := range []string{"Naturals", "MC"} {
		d, err := exportScoped(root, "CONSTANT Nat <- ["+scope+"] MyNat\nINIT Init NEXT Next", Options{})
		if err != nil {
			t.Fatalf("%s: %v", scope, err)
		}
		g := newScopedGraph(d)
		if len(d.ConfigOverrides) != 1 || d.ConfigOverrides[0].Target != g.module("Naturals").Symbols["Nat"] {
			t.Fatalf("%s: overrides %+v, want Naturals!Nat", scope, d.ConfigOverrides)
		}
	}
}

// A root override of the definition Base!Ok, shared through EXTENDS, sets the node's own tool object, which TLC reads
// before the body's: Ok keeps the root override and the scoped one replaces only the INSTANCE copies, in either cfg
// order. TLC 2026.11.15 passes this spec's ASSUME.
func TestScopedOverrideYieldsToRootOverride(t *testing.T) {
	root := strings.Replace(scopedRoot, "MyOk(v) == v < 2", "MyOk(v) == v < 2\nRootOk(v) == v < 4", 1)
	root = strings.Replace(root, "= <<TRUE, FALSE, FALSE, FALSE>>", "= <<TRUE, TRUE, FALSE, FALSE>>", 1)
	for _, cfg := range []string{"CONSTANT N = 5 Ok <- RootOk Ok <- [Base] MyOk SPECIFICATION Spec", "CONSTANT N = 5 Ok <- [Base] MyOk Ok <- RootOk SPECIFICATION Spec"} {
		d, err := exportScoped(root, cfg, Options{})
		if err != nil {
			t.Fatalf("%s: %v", cfg, err)
		}
		g := newScopedGraph(d)
		got := map[string]uint64{}
		for _, o := range d.ConfigOverrides {
			got[o.Name] = o.Definition
		}
		if len(got) != 3 || got["Ok"] != g.root().Symbols["RootOk"] || got["B!Ok"] != g.root().Symbols["MyOk"] || got["L!Ok"] != g.root().Symbols["MyOk"] {
			t.Fatalf("%s: overrides %+v", cfg, d.ConfigOverrides)
		}
	}
}

// TLC's cfg syntax allows the scoped form with or without spaces around the brackets.
func TestScopedOverrideSpelling(t *testing.T) {
	for _, cfg := range []string{"CONSTANT K <-[M]N", "CONSTANT K <- [M] N", "CONSTANTS\n  K <-[M] N\n"} {
		ds, err := parseConfig(context.Background(), "s.cfg", []byte(cfg))
		if err != nil || len(ds) != 1 || ds[0].Name != "K" || ds[0].Module != "M" || ds[0].Override != "N" {
			t.Errorf("%q: %+v %v", cfg, ds, err)
		}
	}
}
