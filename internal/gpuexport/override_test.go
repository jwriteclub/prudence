// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package gpuexport

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/semantic"
)

const overrideSource = `---- MODULE Root ----
EXTENDS Naturals
CONSTANT C, F(_), K
VARIABLE x
MCC == {1, 2}
MCF(v) == v + 1
Bound == 3
MCBound == 2
Init == x \in C
Next == x' = F(x) /\ x < Bound
Pick(Op(_)) == Op(K)
Inv == x \in Nat /\ Pick(F) \in Nat
MCInv == x \in C
Shown == [val |-> x]
Step == x' = x
====
`

func exportOverride(t *testing.T, cfg string) (*Document, error) {
	t.Helper()
	input := modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(overrideSource)}
	return Export(context.Background(), input, nil, "MC.cfg", []byte(cfg))
}

func TestConfigOverrideForms(t *testing.T) {
	ds, err := parseConfig(context.Background(), "MC.cfg", []byte("CONSTANTS C <- MCC K = 1\nF <- MCF\nALIAS A\nCHECK_DEADLOCK TRUE\nALIAS Shown\nCHECK_DEADLOCK FALSE\nINIT Init"))
	require.NoError(t, err)
	require.Len(t, ds, 6)
	assert.Equal(t, "MCC", ds[0].Override)
	assert.Nil(t, ds[0].Value)
	assert.Equal(t, "integer", ds[1].Value.Kind)
	assert.Equal(t, "MCF", ds[2].Override)
	// Repeated ALIAS and CHECK_DEADLOCK keep TLC's last setting.
	assert.Equal(t, "Shown", ds[3].Name)
	assert.Equal(t, "FALSE", ds[4].Value.Text)
	assert.Equal(t, [2]int{2, 1}, ds[2].Span.Start)
}

// A POSTCONDITION is exported in cfg order with the other checking
// directives, after the overrides are resolved; it is not ignored.
func TestPostconditionExported(t *testing.T) {
	d, err := exportOverride(t, "CONSTANTS C <- MCC K = 1 F <- MCF\nINIT Init NEXT Next\nPOSTCONDITION Bound\nINVARIANT Inv")
	require.NoError(t, err)
	var kinds []string
	for _, x := range d.Config {
		kinds = append(kinds, x.Kind+" "+x.Name)
	}
	assert.Equal(t, []string{"CONSTANT K", "INIT Init", "NEXT Next", "POSTCONDITION Bound", "INVARIANT Inv"}, kinds)
	assert.Empty(t, d.ConfigIgnored)
}

func TestOverrideResolvedInGraph(t *testing.T) {
	plain, err := exportOverride(t, "CONSTANTS C = {1, 2} K = 1 F <- MCF\nINIT Init NEXT Next")
	require.NoError(t, err)
	d, err := exportOverride(t, "CONSTANTS C <- MCC K = 1 F <- MCF\nBound <- MCBound\nInv <- MCInv\nINIT Init NEXT Next INVARIANT Inv\nALIAS Shown\n_PERIODIC MCBound")
	require.NoError(t, err)

	nodes := map[uint64]semantic.ResolvedNode{}
	for _, n := range d.Nodes {
		nodes[n.ID] = n
	}
	symbols := nodes[d.Root].Symbols
	before := map[uint64]semantic.ResolvedNode{}
	for _, n := range plain.Nodes {
		before[n.ID] = n
	}
	original := before[plain.Root].Symbols
	// The same source yields the same IDs, so the plain export names the
	// nodes the overrides replaced.
	for name, replacement := range map[string]string{"C": "MCC", "F": "MCF", "Bound": "MCBound", "Inv": "MCInv"} {
		assert.Equal(t, symbols[replacement], symbols[name], name)
		assert.Equal(t, "definition", nodes[symbols[name]].Kind, name)
		if name == "F" {
			continue // already overridden in the plain export
		}
		for _, n := range d.Nodes {
			assert.NotEqual(t, original[name], n.Operator, "stale reference to %s from node %d", name, n.ID)
		}
	}
	uses := func(body uint64, target uint64) bool {
		seen := map[uint64]bool{}
		var walk func(id uint64) bool
		walk = func(id uint64) bool {
			n, ok := nodes[id]
			if !ok || seen[id] {
				return false
			}
			seen[id] = true
			if n.Operator == target {
				return true
			}
			for _, a := range n.Args {
				if walk(a) {
					return true
				}
			}
			return false
		}
		return walk(body)
	}
	assert.True(t, uses(nodes[symbols["Init"]].Body, symbols["MCC"]), "Init reads MCC")
	assert.True(t, uses(nodes[symbols["Next"]].Body, symbols["MCF"]), "Next applies MCF")
	assert.True(t, uses(nodes[symbols["Next"]].Body, symbols["MCBound"]), "Next reads MCBound")
	// The operator argument Pick(F) in the replaced Inv is retargeted too.
	assert.True(t, uses(nodes[original["Inv"]].Body, symbols["MCF"]), "opArg F")
	assert.Equal(t, "K", nodes[symbols["K"]].Name)
	assert.Equal(t, "constant", nodes[symbols["K"]].Kind)

	type snippet struct {
		Config    []Directive `json:"cfg"`
		Overrides []Override  `json:"cfg_overrides"`
		Ignored   []Directive `json:"cfg_ignored"`
	}
	for i := range d.ConfigOverrides {
		// Node IDs follow the embedded standard modules; names pin the golden.
		if d.ConfigOverrides[i].Name != "F" {
			assert.Equal(t, original[d.ConfigOverrides[i].Name], d.ConfigOverrides[i].Target)
		}
		assert.Equal(t, symbols[d.ConfigOverrides[i].Override], d.ConfigOverrides[i].Definition)
		d.ConfigOverrides[i].Target, d.ConfigOverrides[i].Definition = 0, 0
	}
	got, err := json.Marshal(snippet{d.Config, d.ConfigOverrides, d.ConfigIgnored})
	require.NoError(t, err)
	assert.JSONEq(t, overrideGolden, string(got))
}

const overrideGolden = `{
 "cfg": [
  {"kind":"CONSTANT","name":"K","value":{"kind":"integer","text":"1"},"span":{"source":"MC.cfg","start":[1,20],"end":[1,24]}},
  {"kind":"INIT","name":"Init","span":{"source":"MC.cfg","start":[4,6],"end":[4,9]}},
  {"kind":"NEXT","name":"Next","span":{"source":"MC.cfg","start":[4,16],"end":[4,19]}},
  {"kind":"INVARIANT","name":"Inv","span":{"source":"MC.cfg","start":[4,31],"end":[4,33]}},
  {"kind":"_PERIODIC","name":"MCBound","span":{"source":"MC.cfg","start":[6,11],"end":[6,17]}}
 ],
 "cfg_overrides": [
  {"name":"C","override":"MCC","target":0,"definition":0,"span":{"source":"MC.cfg","start":[1,11],"end":[1,18]}},
  {"name":"F","override":"MCF","target":0,"definition":0,"span":{"source":"MC.cfg","start":[1,26],"end":[1,33]}},
  {"name":"Bound","override":"MCBound","target":0,"definition":0,"span":{"source":"MC.cfg","start":[2,1],"end":[2,16]}},
  {"name":"Inv","override":"MCInv","target":0,"definition":0,"span":{"source":"MC.cfg","start":[3,1],"end":[3,12]}}
 ],
 "cfg_ignored": [
  {"kind":"ALIAS","name":"Shown","span":{"source":"MC.cfg","start":[5,7],"end":[5,11]}}
 ]
}`

func TestOverrideRefusals(t *testing.T) {
	for cfg, why := range map[string]string{
		"CONSTANTS C <- MCC C = 1 K = 1 F <- MCF":                "also has a value assignment",
		"CONSTANTS C <- MCC K = 1 F <- MCF MCC <- MCBound":       "chained overrides",
		"CONSTANTS C <- C K = 1 F <- MCF":                        "chained overrides",
		"CONSTANTS C <- Missing K = 1 F <- MCF":                  "right side is not a definition",
		"CONSTANTS C <- K K = 1 F <- MCF":                        "right side is not a definition",
		"CONSTANTS Missing <- MCC K = 1 F <- MCF":                "left side is not a constant or definition",
		"CONSTANTS x <- MCC K = 1 F <- MCF":                      "left side is not a constant or definition",
		"CONSTANTS C <- MCF K = 1 F <- MCF":                      "arity 0 replaced by arity 1",
		"CONSTANTS C <- MCC K = 1 F <- MCC":                      "arity 1 replaced by arity 0",
		"CONSTANTS C <- MCC K = 1 F <- MCF\nALIAS Missing":       "ALIAS Missing is not a root definition",
		"CONSTANTS C <- MCC K = 1 F <- MCF\n_PERIODIC Missing":   "_PERIODIC Missing is not a root definition",
		"CONSTANTS C = {1} K = 1 F <- MCF\n_PERIODIC C":          "_PERIODIC C has a cfg value",
		"CONSTANTS C <- MCC K = 1 F <- MCF\n_PERIODIC F":         "_PERIODIC F requires no argument",
		"CONSTANTS C <- MCC K = 1 F <- MCF\n_PERIODIC MCF":       "_PERIODIC MCF requires no argument",
		"CONSTANTS C <- [Root] MCC K = 1 F <- MCF":               "left side is not a definition of module Root",
		"CONSTANTS C <- MCC K = 1 F <- MCF Bound <- [M] MCBound": "module M is not in the specification",
	} {
		d, err := exportOverride(t, cfg)
		assert.Nil(t, d, cfg)
		assert.ErrorContains(t, err, why, cfg)
	}
}

// _PERIODIC names what TLC's SpecProcessor.processPeriodic finds after the
// overrides: a root definition of arity 0, or a constant replaced by one.
func TestPeriodicExported(t *testing.T) {
	for _, name := range []string{"Shown", "C", "Bound"} {
		d, err := exportOverride(t, "CONSTANTS C <- MCC K = 1 F <- MCF\nINIT Init NEXT Next\n_PERIODIC "+name)
		require.NoError(t, err, name)
		last := d.Config[len(d.Config)-1]
		assert.Equal(t, "_PERIODIC", last.Kind, name)
		assert.Equal(t, name, last.Name, name)
	}
}

// TLC evaluates _PERIODIC with no state, so an override that raises its
// definition to state level is refused, as for POSTCONDITION.
func TestPeriodicLevelBound(t *testing.T) {
	src := "---- MODULE P ----\nVARIABLE x\nQ == TRUE\nMCQ == x = 1\nP == Q\nInit == x = 1\nNext == x' = x\n====\n"
	input := modulegraph.Input{Path: "P.tla", FileName: "P", Text: []byte(src)}
	for _, kind := range []string{"_PERIODIC", "POSTCONDITION"} {
		d, err := Export(context.Background(), input, nil, "MC.cfg", []byte("CONSTANT Q <- MCQ\nINIT Init NEXT Next\n"+kind+" P"))
		assert.Nil(t, d, kind)
		assert.ErrorContains(t, err, "raises the level of "+kind+" P from constant to state", kind)
	}
}

// The usual model shape: the checked module extends the specification and
// overrides names the specification itself uses.
func TestOverrideReachesExtendedModule(t *testing.T) {
	base := `---- MODULE Base ----
EXTENDS Naturals
CONSTANT S
VARIABLE x
Step(v) == v + 1
Init == x \in S
Next == x' = Step(x)
====
`
	root := `---- MODULE MC ----
EXTENDS Base
MCS == {0, 1}
MCStep(v) == v
====
`
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		if name != "Base" {
			return modulegraph.Input{}, fs.ErrNotExist
		}
		return modulegraph.Input{Path: "Base.tla", Text: []byte(base)}, nil
	}
	export := func(cfg string) *Document {
		d, err := Export(context.Background(), modulegraph.Input{Path: "MC.tla", FileName: "MC", Text: []byte(root)}, resolve, "MC.cfg", []byte(cfg))
		require.NoError(t, err)
		return d
	}
	plain := export("CONSTANT S = {0, 1}\nINIT Init NEXT Next")
	d := export("CONSTANT S <- MCS Step <- MCStep\nINIT Init NEXT Next")
	symbols := func(d *Document) map[string]uint64 {
		for _, n := range d.Nodes {
			if n.ID == d.Root {
				return n.Symbols
			}
		}
		return nil
	}
	original, now := symbols(plain), symbols(d)
	require.NotZero(t, original["S"])
	require.NotZero(t, original["Step"])
	count := map[uint64]int{}
	for _, n := range d.Nodes {
		count[n.Operator]++
	}
	assert.Zero(t, count[original["S"]], "Base!Init still reads S")
	assert.Zero(t, count[original["Step"]], "Base!Next still applies Step")
	assert.Equal(t, 1, count[now["MCS"]])
	assert.Equal(t, 1, count[now["MCStep"]])
	assert.Len(t, d.ConfigOverrides, 2)
}

func exportModules(t *testing.T, root string, deps map[string]string, cfg string) (*Document, error) {
	t.Helper()
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		text, ok := deps[name]
		if !ok {
			return modulegraph.Input{}, fs.ErrNotExist
		}
		return modulegraph.Input{Path: name + ".tla", Text: []byte(text)}, nil
	}
	return Export(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(root)}, resolve, "Root.cfg", []byte(cfg))
}

// constEval evaluates the constant expressions of these tests over an
// exported graph the way TLC does: an INSTANCE substitution's value in the
// context of the substitution, a definition's body with the substitutions in
// force, a cfg assignment's integer, Naturals' + and tuples.
type constEval struct {
	t        *testing.T
	nodes    map[uint64]semantic.ResolvedNode
	assigned map[uint64]string
}

type constBinding struct {
	value uint64
	env   map[uint64]constBinding
}

func newConstEval(t *testing.T, d *Document) constEval {
	e := constEval{t: t, nodes: map[uint64]semantic.ResolvedNode{}, assigned: map[uint64]string{}}
	for _, n := range d.Nodes {
		e.nodes[n.ID] = n
	}
	for _, c := range d.Config {
		if c.Kind == "CONSTANT" && c.Value != nil {
			e.assigned[e.nodes[d.Root].Symbols[c.Name]] = c.Value.Text
		}
	}
	return e
}

func (e constEval) root(d *Document, name string) string {
	return e.eval(e.nodes[d.Root].Symbols[name], map[uint64]constBinding{})
}

func (e constEval) eval(id uint64, env map[uint64]constBinding) string {
	n := e.nodes[id]
	switch n.Kind {
	case "integer":
		return *n.Value
	case "definition":
		return e.eval(n.Body, env)
	case "substIn":
		inner := map[uint64]constBinding{}
		for k, v := range env {
			inner[k] = v
		}
		for _, sub := range n.Substitutions {
			inner[sub.Target] = constBinding{sub.Value, env}
		}
		return e.eval(n.Body, inner)
	case "apply":
		if b, ok := env[n.Operator]; ok {
			return e.eval(b.value, b.env)
		}
		if v, ok := e.assigned[n.Operator]; ok {
			return v
		}
		op := e.nodes[n.Operator]
		args := make([]string, len(n.Args))
		for i, a := range n.Args {
			args[i] = e.eval(a, env)
		}
		switch {
		case op.Name == "+" && len(args) == 2:
			var a, b int
			_, err := fmt.Sscan(args[0]+" "+args[1], &a, &b)
			require.NoError(e.t, err)
			return fmt.Sprint(a + b)
		case op.Name == "$Tuple":
			return "<<" + strings.Join(args, ", ") + ">>"
		case op.Kind == "definition" && len(args) == 0:
			return e.eval(n.Operator, env)
		}
		e.t.Fatalf("cannot evaluate an application of %s %q", op.Kind, op.Name)
	}
	e.t.Fatalf("cannot evaluate a %s node", n.Kind)
	return ""
}

// A cfg override replaces the root module's declaration; an INSTANCE
// substitution binds the instantiated copy's declaration and wins inside the
// instance. TLC 2026.11.15 prints x = <<1, 42>> for `N <- MCN` with
// `I == INSTANCE Shared WITH N <- 42`. The graph shares Val's body
// between Val and I!Val, so every reference moves to MCN and the substitution
// binds MCN inside the instance. An implicit N <- N substitution only forwards
// the overridden N (TLC prints <<1, 1>>) and is left as it is.
func TestOverrideOfInstanceSubstitutedConstant(t *testing.T) {
	shared := map[string]string{"Shared": "---- MODULE Shared ----\nEXTENDS Naturals\nCONSTANT N\nVal == N\nAlt == 7\nBoth == Alt + N\n====\n"}
	const tail = "MCN == 1\nVARIABLE x\nPair == <<Val, I!Val>>\nInit == x = Pair\nNext == x' = x\n====\n"
	const cfg = "CONSTANT N <- MCN\nINIT Init\nNEXT Next\n"
	d, err := exportModules(t, "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared WITH N <- 42\n"+tail, shared, cfg)
	require.NoError(t, err)
	require.Len(t, d.ConfigOverrides, 1)
	o := d.ConfigOverrides[0]
	bound := 0
	for _, n := range d.Nodes {
		assert.NotEqual(t, o.Target, n.Operator, "a reference still reads the overridden N")
		for _, sub := range n.Substitutions {
			assert.NotEqual(t, o.Target, sub.Target)
			if sub.Target == o.Definition {
				bound++
			}
		}
	}
	assert.NotZero(t, bound, "the instance no longer binds the overridden N")
	assert.Equal(t, "<<1, 42>>", newConstEval(t, d).root(d, "Pair"))

	d, err = exportModules(t, "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared\n"+tail, shared, cfg)
	require.NoError(t, err)
	require.Len(t, d.ConfigOverrides, 1)
	for _, n := range d.Nodes {
		for _, sub := range n.Substitutions {
			assert.NotEqual(t, d.ConfigOverrides[0].Definition, sub.Target, "an implicit N <- N was rewritten")
		}
	}
	assert.Equal(t, "<<1, 1>>", newConstEval(t, d).root(d, "Pair"))
}

// Where moving the substitution onto the replacement would bind more than
// the overridden declaration, the declaration gets a definition of its own
// that calls the replacement, and its uses and substitutions move there.
// Each case evaluates to TLC 2026.11.15's value in the
// applied graph and is unchanged in the unapplied one.
func TestOverrideInstanceProxy(t *testing.T) {
	shared := map[string]string{"Shared": "---- MODULE Shared ----\nEXTENDS Naturals\nCONSTANT N\nAlt == 7\nBoth == Alt + N\n====\n"}
	two := map[string]string{"Two": "---- MODULE Two ----\nCONSTANT N1, N2\nPair == <<N1, N2>>\n====\n"}
	nm := map[string]string{"NM": "---- MODULE NM ----\nEXTENDS Naturals\nCONSTANT N, M\nVal == N + M\n====\n"}
	for name, c := range map[string]struct {
		root    string
		deps    map[string]string
		cfg     string
		proxied []string
		want    string
	}{
		// The instantiated module names the replacement itself: inside I,
		// Both reads Alt = 7 and N = 42; a substitution of Alt would read 42
		// for both.
		"visible": {"EXTENDS Shared\nI == INSTANCE Shared WITH N <- 42\nV == <<Both, I!Both>>\n", shared, "CONSTANT N <- Alt\n", []string{"N"}, "<<14, 49>>"},
		// Two targets with one replacement: N1 substituted, N2 overridden; one
		// substitution of MCN would read <<10, 10>>.
		"shared": {"EXTENDS Two\nMCN == 1\nI == INSTANCE Two WITH N1 <- 10\nV == I!Pair\n", two, "CONSTANT N1 <- MCN N2 <- MCN\n", []string{"N1"}, "<<10, 1>>"},
		// An implicit N <- N forwards the outer N, so MCN == M + 1 reads the
		// outer M = 1 and I!Val is 2 + 10; read inside the instance, M would
		// be 10.
		"forwarded": {"EXTENDS NM\nMCN == M + 1\nI == INSTANCE NM WITH M <- 10\nV == I!Val\n", nm, "CONSTANT M = 1 N <- MCN\n", []string{"N"}, "12"},
	} {
		src := "---- MODULE Root ----\n" + c.root + "VARIABLE x\nInit == x = V\nNext == x' = x\n====\n"
		cfg := c.cfg + "INIT Init\nNEXT Next\n"
		d, err := exportModules(t, src, c.deps, cfg)
		require.NoError(t, err, name)
		assert.Equal(t, c.want, newConstEval(t, d).root(d, "V"), name)
		byID := map[uint64]semantic.ResolvedNode{}
		for _, n := range d.Nodes {
			byID[n.ID] = n
		}
		var proxied []string
		for _, o := range d.ConfigOverrides {
			for _, n := range d.Nodes {
				assert.NotEqual(t, o.Target, n.Operator, name)
				for _, sub := range n.Substitutions {
					p := byID[sub.Target]
					if p.Kind != "definition" || p.Name != o.Name+"$override" || p.Span != nil {
						continue
					}
					assert.Equal(t, o.Definition, byID[p.Body].Operator, name)
					assert.Contains(t, byID[d.Root].Definitions, p.ID, name)
					if !slices.Contains(proxied, o.Name) {
						proxied = append(proxied, o.Name)
					}
				}
			}
		}
		assert.ElementsMatch(t, c.proxied, proxied, name)

		u, err := ExportWith(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(src)}, func(_ context.Context, n string) (modulegraph.Input, error) {
			if text, ok := c.deps[n]; ok {
				return modulegraph.Input{Path: n + ".tla", Text: []byte(text)}, nil
			}
			return modulegraph.Input{}, fs.ErrNotExist
		}, "Root.cfg", []byte(cfg), Options{KeepOverridesUnapplied: true})
		require.NoError(t, err, name)
		assert.Len(t, u.Nodes, len(d.Nodes)-2, name)
	}
}

// TLC attaches the replacement to the target's node, so a replacement that
// reaches its own target becomes recursive. TLC 2026.11.15 overflows the JVM
// stack for a constant even when nothing uses it, but evaluates a recursion
// that stops. The export keeps the override and marks every
// definition on the cycle recursive, as SANY marks a RECURSIVE group, so the
// consumer evaluates it lazily and bounds a recursion that does not stop.
func TestOverrideCycleMarkedRecursive(t *testing.T) {
	const head = "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT C, K\nVARIABLE x\n"
	const tail = "Init == x = 0\nNext == x' = x\n====\n"
	recursive := func(d *Document) []string {
		names := []string{}
		for _, n := range d.Nodes {
			if n.Recursive {
				names = append(names, n.Name)
			}
		}
		return names
	}
	for name, c := range map[string]struct {
		defs, cfg string
		want      []string
	}{
		"direct":   {"D == C + 1\n", "CONSTANT C <- D K = 1\n", []string{"D"}},
		"indirect": {"E == C * 2\nD == E + 1\n", "CONSTANT C <- D K = 1\n", []string{"E", "D"}},
		"mutual":   {"D == K + 1\nE == C + 1\n", "CONSTANT C <- D K <- E\n", []string{"D", "E"}},
		"let":      {"D == LET E == C + 1 IN E\n", "CONSTANT C <- D K = 1\n", []string{"D", "E"}},
		"instance": {"D == LET I == INSTANCE Naturals IN I!+(C, 1)\n", "CONSTANT C <- D K = 1\n", []string{"D"}},
		"stops":    {"D == IF FALSE THEN C ELSE 3\n", "CONSTANT C <- D K = 1\n", []string{"D"}},
	} {
		d, err := exportModules(t, head+c.defs+tail, nil, c.cfg+"INIT Init\nNEXT Next\n")
		require.NoError(t, err, name)
		assert.ElementsMatch(t, c.want, recursive(d), name)
		for _, o := range d.ConfigOverrides {
			for _, n := range d.Nodes {
				assert.NotEqual(t, o.Target, n.Operator, name)
			}
		}
	}
	// An operator that counts down.
	src := "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT F(_)\nVARIABLE x\nG(a) == IF a = 0 THEN 0 ELSE F(a - 1) + 1\nInit == x = F(3)\nNext == x' = x\n====\n"
	d, err := exportModules(t, src, nil, "CONSTANT F <- G\nINIT Init\nNEXT Next\n")
	require.NoError(t, err)
	assert.Equal(t, []string{"G"}, recursive(d))
	// A recursion that does not pass through an override is unaffected.
	src = head + "RECURSIVE G(_)\nG(a) == IF a = 0 THEN K ELSE G(a - 1)\nD == G(3)\n" + tail
	d, err = exportModules(t, src, nil, "CONSTANT C <- D K = 1\nINIT Init\nNEXT Next\n")
	require.NoError(t, err)
	assert.Equal(t, []string{"G"}, recursive(d))
	// The APDiskStateQueueWorkload shape: the replacement is an unnamed
	// INSTANCE copy whose implicit substitutions include C, but its body never
	// reads C, so nothing recurses.
	dep := map[string]string{"Dep": "---- MODULE Dep ----\nEXTENDS Naturals\nCONSTANT C, K\nEmpty == 0\nUse == C + K\n====\n"}
	src = "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT C, K\nVARIABLE x\nINSTANCE Dep\n" + tail
	d, err = exportModules(t, src, dep, "CONSTANT C <- Empty K = 1\nINIT Init\nNEXT Next\n")
	require.NoError(t, err)
	assert.Empty(t, recursive(d))
	d, err = exportModules(t, strings.Replace(src, "Init ==", "D == Use\nInit ==", 1), dep, "CONSTANT C <- D K = 1\nINIT Init\nNEXT Next\n")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"D", "Use"}, recursive(d))
}

func TestOverrideUnknownLevelReported(t *testing.T) {
	zero := 0
	graph := &semantic.ResolvedGraph{Root: 1, Nodes: []semantic.ResolvedNode{
		{ID: 1, Kind: "module", Symbols: map[string]uint64{"C": 2, "D": 3}},
		{ID: 2, Kind: "constant", Name: "C", Level: &zero},
		{ID: 3, Kind: "definition", Name: "D", Body: 4},
		{ID: 4, Kind: "integer"},
	}}
	_, _, _, err := resolveOverrides(graph, []Directive{{Kind: "CONSTANT", Name: "C", Override: "D"}}, true, nil)
	assert.ErrorContains(t, err, "no level for D")
}

// TLC evaluates the replacement at every use of its target without checking
// levels again, so a replacement that passes a parameter's level through
// where the target ignores it raises the level of a call. TLC 2026.11.15
// accepts that wherever the raised level stays within what the context
// evaluates (cases W3, W6, W8, W9, W12, Lv, Lp: the export follows) and
// fails where it does not (Lv2, W4, W7, W10, W11, Lp2: refused), and a
// replacement that allows a lower argument level fails SANY's level check
// (M1). The applied graph carries the levels with the override applied.
func TestOverrideParameterLevels(t *testing.T) {
	const head = "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT K(_)\nVARIABLE x\nF(a) == 0\nG(a) == a\nF2(a, b) == a\nG2(a, b) == b\nT(a) == TRUE\nU(a) == a = 0\nH(b) == F(b)\nGK(a) == a\n" +
		"E(a) == (ENABLED (x' = x)) /\\ a\nEG(a) == ENABLED (x' = x /\\ a)\n"
	const next = "Next == x < 2 /\\ x' = x + 1\n"
	for name, c := range map[string]struct {
		defs, cfg, why string
	}{
		"W3 constant argument":     {"Init == x = F(1)\n" + next, "F <- G\nINIT Init\nNEXT Next", ""},
		"W6 call in NEXT":          {"Init == x = 0\nNext == F(x) < 2 /\\ x' = x + 1\n", "F <- G\nINIT Init\nNEXT Next", ""},
		"W8 primed call in NEXT":   {"Init == x = 0\nNext == x < 2 /\\ x' = x + 1 /\\ F(x') < 2\n", "F <- G\nINIT Init\nNEXT Next", ""},
		"Lv state invariant":       {"C == F(x)\nInit == x = 0\n" + next + "Inv == C = 0\n", "F <- G\nINIT Init\nNEXT Next\nINVARIANT Inv", ""},
		"W9 through a definition":  {"Init == x = 0\n" + next + "Inv == H(x) = 0\n", "F <- G\nINIT Init\nNEXT Next\nINVARIANT Inv", ""},
		"W12 SPECIFICATION":        {"Init == x = 0\nNext == F(x) < 2 /\\ x' = x + 1\nSpec == Init /\\ [][Next]_x\n", "F <- G\nSPECIFICATION Spec", ""},
		"Lp state property":        {"Init == x = 1\n" + next + "P == T(x)\n", "T <- U\nINIT Init\nNEXT Next\nPROPERTY P", ""},
		"constant operator":        {"Init == x = 0 /\\ K(x) = 0\n" + next, "K <- GK\nINIT Init\nNEXT Next", ""},
		"lowered weight":           {"Init == x = 0 /\\ G(x) = 0\n" + next, "G <- F\nINIT Init\nNEXT Next", ""},
		"Lv2 primed call in INIT":  {"Init == x = 0 /\\ F(x') = 0\n" + next, "F <- G\nINIT Init\nNEXT Next", "raises the level of INIT Init from state to action"},
		"W4 second parameter":      {"Init == x = 0 /\\ F2(0, x') = 0\n" + next, "F2 <- G2\nINIT Init\nNEXT Next", "raises the level of INIT Init"},
		"W10 through a definition": {"Init == x = 0 /\\ H(x') = 0\n" + next, "F <- G\nINIT Init\nNEXT Next", "raises the level of INIT Init"},
		"W7 primed invariant":      {"Init == x = 0\n" + next + "Inv == T(x')\n", "T <- U\nINIT Init\nNEXT Next\nINVARIANT Inv", "raises the level of INVARIANT Inv from constant to action"},
		"W11 SPECIFICATION":        {"Init == x = 0 /\\ F(x') = 0\n" + next + "Spec == Init /\\ [][Next]_x\n", "F <- G\nSPECIFICATION Spec", "fails SANY's level check"},
		"Lp2 action property":      {"Init == x = 0\n" + next + "P == T(x')\n", "T <- U\nINIT Init\nNEXT Next\nPROPERTY P", "moves a conjunct of PROPERTY P"},
		"M1 maximum level":         {"Init == x = 0\n" + next + "P == E([](x >= 0))\n", "E <- EG\nINIT Init\nNEXT Next\nPROPERTY P", "level of argument 1 exceeds the maximum level"},
	} {
		for _, unapplied := range []bool{false, true} {
			d, err := ExportWith(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(head + c.defs + "====\n")}, nil, "Root.cfg", []byte("CONSTANT "+c.cfg+"\n"), Options{KeepOverridesUnapplied: unapplied})
			if c.why != "" {
				assert.ErrorContains(t, err, c.why, name)
				continue
			}
			require.NoError(t, err, name)
			assert.Equal(t, unapplied, d.ConfigOverridesUnapplied)
		}
	}
}

// The applied graph carries the levels the specification has with the
// override applied; the unapplied one keeps SANY's levels as written.
func TestOverrideLevelsFollowReplacement(t *testing.T) {
	const src = "---- MODULE Root ----\nEXTENDS Naturals\nVARIABLE x\nF(a) == 0\nG(a) == a\nC == F(x)\nInit == x = 0\nNext == F(x) < 2 /\\ x' = x + 1\nInv == C = 0\n====\n"
	const cfg = "CONSTANT F <- G\nINIT Init\nNEXT Next\nINVARIANT Inv\n"
	levels := func(unapplied bool) map[string]int {
		d, err := ExportWith(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(src)}, nil, "Root.cfg", []byte(cfg), Options{KeepOverridesUnapplied: unapplied})
		require.NoError(t, err)
		byID := map[uint64]semantic.ResolvedNode{}
		for _, n := range d.Nodes {
			byID[n.ID] = n
		}
		out := map[string]int{}
		root := byID[d.Root]
		for _, name := range []string{"C", "Inv", "Next"} {
			out[name] = *byID[root.Symbols[name]].Level
		}
		for _, n := range d.Nodes {
			if op := byID[n.Operator]; n.Kind == "apply" && (op.Name == "F" || op.Name == "G") && n.Span != nil && n.Span.Start[0] == 8 {
				out["call"] = *n.Level
			}
		}
		return out
	}
	assert.Equal(t, map[string]int{"C": 1, "Inv": 1, "Next": 2, "call": 1}, levels(false))
	assert.Equal(t, map[string]int{"C": 0, "Inv": 0, "Next": 2, "call": 0}, levels(true))
}

// SANY's level checker cannot level a replacement that reaches its target's
// uses again. An override that changes no level, weight or maximum argument
// level keeps the levels as written (tlx OvrEntryLet, a LET INSTANCE of the
// target's module); so does a cycle through the override, whose replacement
// is RECURSIVE (CyclicRedefineSubAction). A LET INSTANCE replacement that
// raises a weight is levelled: the call in Next becomes state level.
func TestOverrideRelevelReentry(t *testing.T) {
	base := map[string]string{"Base": "---- MODULE Base ----\nEXTENDS Naturals\nVARIABLE x\nOk(v) == v < 4\nStill(v) == TRUE\nInit == x = 0\nNext == Ok(x) /\\ Still(x) /\\ x' = x + 1\n====\n"}
	for name, c := range map[string]struct {
		root, cfg, level string // level: the call's level in Next
	}{
		"same levels":    {"EXTENDS Base\nWeakOk(v) == LET CC == INSTANCE Base IN CC!Ok(v) \\/ v = 4\n", "Ok <- WeakOk", "1"},
		"cycle":          {"EXTENDS Base\nLoud(v) == IF v = 0 THEN TRUE ELSE Still(v - 1)\n", "Still <- Loud", "0"},
		"raised via LET": {"EXTENDS Base\nLoud(v) == LET CC == INSTANCE Base IN CC!Still(v) /\\ v = v\n", "Still <- Loud", "1"},
	} {
		d, err := exportModules(t, "---- MODULE Root ----\n"+c.root+"====\n", base, "CONSTANT "+c.cfg+"\nINIT Init\nNEXT Next\n")
		require.NoError(t, err, name)
		require.Len(t, d.ConfigOverrides, 1, name)
		o := d.ConfigOverrides[0]
		for _, n := range d.Nodes {
			if n.Kind == "apply" && n.Operator == o.Definition && n.Span != nil && n.Span.Source == "Base" {
				assert.Equal(t, c.level, fmt.Sprint(*n.Level), name)
			}
		}
	}
}

// Review cases on #15: a cyclic replacement still meets the context bounds,
// a constant's replacement raised by another override is refused, a
// conjunct inside an INSTANCE copy of a property is walked, a replacement
// that only differs in its operator-argument conditions is level-checked,
// and a proxy of arity 2 keeps the graph in ID order.
func TestOverrideRelevelReviewCases(t *testing.T) {
	head := "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT N\nVARIABLE x\nF(a) == 0\nG(a) == a\nRec(a) == IF a = 0 THEN 0 ELSE F(a - 1)\nD == F(x')\nPrime(z) == z' = 0\nF2(Op(_), a) == Op(0) /\\ a = a\nG2(Op(_), a) == Op(a) /\\ a = a\n"
	for name, c := range map[string]struct{ defs, cfg, why string }{
		"cyclic replacement in INIT":   {"Init == x = 0 /\\ F(x') = 0\nNext == x' = x\n", "F <- Rec\nINIT Init\nNEXT Next", "raises the level of INIT Init"},
		"cyclic replacement elsewhere": {"Init == x = 0\nNext == x' = x /\\ F(x) = 0\n", "F <- Rec\nINIT Init\nNEXT Next", ""},
		"constant replacement raised":  {"Init == x = 0 /\\ N = 0\nNext == x' = x\n", "N <- D F <- G\nINIT Init\nNEXT Next", "raises the level of INIT Init from state to action"},
		"operator argument condition":  {"Init == x = 0\nNext == x' = x /\\ F2(Prime, x')\n", "F2 <- G2\nINIT Init\nNEXT Next", "fails SANY's level check"},
	} {
		_, err := exportModules(t, head+c.defs+"====\n", nil, "CONSTANT "+c.cfg+"\n")
		if c.why == "" {
			assert.NoError(t, err, name)
		} else {
			assert.ErrorContains(t, err, c.why, name)
		}
	}

	inner := map[string]string{"Inner": "---- MODULE Inner ----\nEXTENDS Naturals\nVARIABLE x\nT(a) == TRUE\nP == [](x >= 0) /\\ T([](x = 0))\n====\n"}
	_, err := exportModules(t, "---- MODULE Root ----\nEXTENDS Inner\nU(a) == a\nI == INSTANCE Inner\nProp == I!P\nInit == x = 0\nNext == x' = x\n====\n", inner, "CONSTANT T <- U\nINIT Init\nNEXT Next\nPROPERTY Prop\n")
	assert.ErrorContains(t, err, "moves a conjunct of PROPERTY Prop")

	two := map[string]string{"Two": "---- MODULE Two ----\nEXTENDS Naturals\nCONSTANT K(_, _)\nAlt(a, b) == a + b\nUse == K(1, 2) + Alt(3, 4)\n====\n"}
	d, err := exportModules(t, "---- MODULE Root ----\nEXTENDS Two\nI == INSTANCE Two WITH K <- LAMBDA a, b: a * b\nVARIABLE x\nInit == x = <<Use, I!Use>>\nNext == x' = x\n====\n", two, "CONSTANT K <- Alt\nINIT Init\nNEXT Next\n")
	require.NoError(t, err)
	assert.True(t, slices.IsSortedFunc(d.Nodes, func(a, b semantic.ResolvedNode) int { return int(a.ID) - int(b.ID) }), "nodes out of ID order")
	proxied := false
	for _, n := range d.Nodes {
		proxied = proxied || n.Name == "K$override"
	}
	assert.True(t, proxied, "K is not proxied")
}

// nanoInner is tlaplus/Examples Nano in miniature: a constant operator
// declared with an ASSUME about it and used in actions with a primed
// argument. The root re-declares it and the cfg replaces it with an action,
// as MCNano does (CalculateHash <- CalculateHashImpl).
const nanoInner = "---- MODULE Inner ----\nEXTENDS Naturals\nCONSTANT H(_, _)\nVARIABLE y\n" +
	"ASSUME \\A a, b : H(a, b) \\in BOOLEAN\n" +
	"Init == y = 0\nNext == y < 3 /\\ H(y, y') \n"

func nanoRoot(extra string) string {
	return "---- MODULE Root ----\nEXTENDS Naturals\nCONSTANT H(_, _)\nVARIABLE hf, y\nI == INSTANCE Inner\n" +
		"Impl(a, b) == b = a + 1 /\\ hf' = hf + 1\nConst == H(1, 2)\n" +
		"Init == hf = 0 /\\ I!Init\nNext == I!Next\n" + extra + "====\n"
}

// A replacement may raise its target's level, as TLC accepts it (MCNano
// passes there: 3003 states for MCNanoSmall). The declaration then has the
// replacement's level at every use, an INSTANCE substitution included: the
// applied graph levels Const, a constant as written, as an action, and the
// unapplied graph keeps SANY's levels as written for the consumer to
// recompute. The instantiated module's ASSUME is not one of the root's, which
// TLC checks, so the raise does not reach it.
func TestOverrideRaisesDeclarationLevel(t *testing.T) {
	deps := map[string]string{"Inner": nanoInner + "====\n"}
	for _, unapplied := range []bool{false, true} {
		resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
			text, ok := deps[name]
			if !ok {
				return modulegraph.Input{}, fs.ErrNotExist
			}
			return modulegraph.Input{Path: name + ".tla", Text: []byte(text)}, nil
		}
		d, err := ExportWith(context.Background(), modulegraph.Input{Path: "Root.tla", FileName: "Root", Text: []byte(nanoRoot(""))}, resolve, "Root.cfg",
			[]byte("CONSTANT H <- Impl\nINIT Init\nNEXT Next\n"), Options{KeepOverridesUnapplied: unapplied})
		require.NoError(t, err, "unapplied %v", unapplied)
		require.Len(t, d.ConfigOverrides, 1)
		byID := map[uint64]semantic.ResolvedNode{}
		for _, n := range d.Nodes {
			byID[n.ID] = n
		}
		root := byID[d.Root]
		want := 2
		if unapplied {
			want = 0
		}
		for _, name := range []string{"Const", "Next"} {
			require.NotNil(t, byID[root.Symbols[name]].Level, name)
		}
		assert.Equal(t, want, *byID[root.Symbols["Const"]].Level, "unapplied %v", unapplied)
		assert.Equal(t, 2, *byID[root.Symbols["Next"]].Level, "unapplied %v", unapplied)
	}
}

// An override that raises a declaration's level is still refused where the
// raised level makes the specification ill-formed or reaches a context TLC
// cannot evaluate: an ASSUME of the root module, an INIT, and a prime of the
// raised use inside the instantiated module.
func TestOverrideRaisedDeclarationRefusals(t *testing.T) {
	for name, c := range map[string]struct{ inner, extra, init, why string }{
		"root ASSUME":        {"", "ASSUME \\A a \\in {1} : H(a, a) \\in BOOLEAN\n", "Init", "assumptions must be level 0"},
		"INIT":               {"", "Init2 == Init /\\ H(1, 2)\n", "Init2", "raises the level of INIT Init2 from state to action"},
		"primed in instance": {"Primed == H(1, 2)'\n", "", "Init", "Level error in instantiating module 'Inner'"},
	} {
		deps := map[string]string{"Inner": nanoInner + c.inner + "====\n"}
		_, err := exportModules(t, nanoRoot(c.extra), deps, "CONSTANT H <- Impl\nINIT "+c.init+"\nNEXT Next\n")
		assert.ErrorContains(t, err, c.why, name)
	}
}

// The shapes once refused as "higher level" now export with their override
// recorded: a constant raised to state level through a cycle (C <- MCInv,
// marked RECURSIVE for the consumer), an unused definition raised to an
// action, and a module-scoped raise of an unused definition to temporal.
func TestOverrideFormerLevelRefusalsExport(t *testing.T) {
	for cfg, name := range map[string]string{
		"CONSTANTS C <- MCInv K = 1 F <- MCF":             "C",
		"CONSTANTS C <- MCC K = 1 F <- MCF Bound <- Step": "Bound",
	} {
		d, err := exportOverride(t, cfg)
		require.NoError(t, err, cfg)
		found := false
		for _, o := range d.ConfigOverrides {
			found = found || o.Name == name
		}
		assert.True(t, found, cfg)
	}
	d, err := exportScoped(scopedRoot, "CONSTANT N = 5 Twice <- [Base] Spec SPECIFICATION Spec", Options{})
	require.NoError(t, err)
	found := false
	for _, o := range d.ConfigOverrides {
		found = found || (o.Name == "Twice" && o.Module == "Base")
	}
	assert.True(t, found)
}
