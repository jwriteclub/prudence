// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
package gpuexport

import (
	"context"
	"encoding/json"
	"io/fs"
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
	d, err := exportOverride(t, "CONSTANTS C <- MCC K = 1 F <- MCF\nBound <- MCBound\nInv <- MCInv\nINIT Init NEXT Next INVARIANT Inv\nALIAS Shown")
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
  {"kind":"INVARIANT","name":"Inv","span":{"source":"MC.cfg","start":[4,31],"end":[4,33]}}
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
		"CONSTANTS C <- MCC K = 1 F <- MCF C <- MCC":             "repeated override",
		"CONSTANTS C <- MCC C = 1 K = 1 F <- MCF":                "also has a value assignment",
		"CONSTANTS C <- MCC K = 1 F <- MCF MCC <- MCBound":       "chained overrides",
		"CONSTANTS C <- C K = 1 F <- MCF":                        "chained overrides",
		"CONSTANTS C <- Missing K = 1 F <- MCF":                  "right side is not a definition",
		"CONSTANTS C <- K K = 1 F <- MCF":                        "right side is not a definition",
		"CONSTANTS Missing <- MCC K = 1 F <- MCF":                "left side is not a constant or definition",
		"CONSTANTS x <- MCC K = 1 F <- MCF":                      "left side is not a constant or definition",
		"CONSTANTS C <- MCF K = 1 F <- MCF":                      "arity 0 replaced by arity 1",
		"CONSTANTS C <- MCC K = 1 F <- MCC":                      "arity 1 replaced by arity 0",
		"CONSTANTS C <- MCInv K = 1 F <- MCF":                    "higher level",
		"CONSTANTS C <- MCC K = 1 F <- MCF Bound <- Step":        "higher level",
		"CONSTANTS C <- MCC K = 1 F <- MCF\nALIAS Missing":       "ALIAS Missing is not a root definition",
		"CONSTANTS C <- [Root] MCC K = 1 F <- MCF":               "left side is not a definition of module Root",
		"CONSTANTS C <- MCC K = 1 F <- MCF Bound <- [M] MCBound": "module M is not in the specification",
	} {
		d, err := exportOverride(t, cfg)
		assert.Nil(t, d, cfg)
		assert.ErrorContains(t, err, why, cfg)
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

// A cfg override replaces the root module's declaration; an INSTANCE
// substitution binds the instantiated copy's declaration and wins inside the
// instance. TLC 2026.11.15 prints x = <<1, 42>> for `N <- MCN` with
// `I == INSTANCE Shared WITH N <- 42`. The graph shares Val's body
// between Val and I!Val, so every reference moves to MCN and the substitution
// binds MCN inside the instance. An implicit N <- N substitution only forwards
// the overridden N (TLC prints <<1, 1>>) and is left as it is.
func TestOverrideOfInstanceSubstitutedConstant(t *testing.T) {
	shared := map[string]string{"Shared": "---- MODULE Shared ----\nEXTENDS Naturals\nCONSTANT N\nVal == N\nAlt == 7\nBoth == Alt + N\n====\n"}
	const tail = "MCN == 1\nVARIABLE x\nInit == x = <<Val, I!Val>>\nNext == x' = x\n====\n"
	const cfg = "CONSTANT N <- MCN\nINIT Init\nNEXT Next\n"
	d, err := exportModules(t, "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared WITH N <- 42\n"+tail, shared, cfg)
	require.NoError(t, err)
	require.Len(t, d.ConfigOverrides, 1)
	o := d.ConfigOverrides[0]
	byID := map[uint64]semantic.ResolvedNode{}
	for _, n := range d.Nodes {
		byID[n.ID] = n
	}
	bound := 0
	for _, n := range d.Nodes {
		assert.NotEqual(t, o.Target, n.Operator, "a reference still reads the overridden N")
		for _, sub := range n.Substitutions {
			assert.NotEqual(t, o.Target, sub.Target)
			if sub.Target == o.Definition {
				bound++
				require.NotNil(t, byID[sub.Value].Value)
				assert.Equal(t, "42", *byID[sub.Value].Value)
			}
		}
	}
	assert.NotZero(t, bound, "the instance no longer binds the overridden N")

	d, err = exportModules(t, "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared\n"+tail, shared, cfg)
	require.NoError(t, err)
	require.Len(t, d.ConfigOverrides, 1)
	for _, n := range d.Nodes {
		for _, sub := range n.Substitutions {
			assert.NotEqual(t, d.ConfigOverrides[0].Definition, sub.Target, "an implicit N <- N was rewritten")
		}
	}

	// A replacement the instantiated module can see itself would be bound by
	// the substitution too: inside I, Both must read Alt = 7 and N = 42 (TLC
	// prints 49), but a substitution of Alt would read 42 for both.
	d, err = exportModules(t, "---- MODULE Root ----\nEXTENDS Shared\nI == INSTANCE Shared WITH N <- 42\nVARIABLE x\nInit == x = I!Both\nNext == x' = x\n====\n", shared, "CONSTANT N <- Alt\nINIT Init\nNEXT Next\n")
	assert.Nil(t, d)
	assert.ErrorContains(t, err, "Alt is visible inside the instance")

	// Two targets with one replacement: inside I, Pair must read <<10, 1>>
	// (N1 substituted, N2 overridden), but one substitution of MCN would read
	// <<10, 10>>.
	two := map[string]string{"Two": "---- MODULE Two ----\nCONSTANT N1, N2\nPair == <<N1, N2>>\n====\n"}
	d, err = exportModules(t, "---- MODULE Root ----\nEXTENDS Two\nMCN == 1\nI == INSTANCE Two WITH N1 <- 10\nVARIABLE x\nInit == x = I!Pair\nNext == x' = x\n====\n", two, "CONSTANT N1 <- MCN N2 <- MCN\nINIT Init\nNEXT Next\n")
	assert.Nil(t, d)
	assert.ErrorContains(t, err, "also replaces")

	// An implicit N <- N forwards the outer N, so TLC evaluates MCN outside
	// the instance: MCN == M + 1 reads M = 1 and I!Val is 2 + 10. With the
	// reference moved to MCN inside the instance, M would read 10.
	nm := map[string]string{"NM": "---- MODULE NM ----\nEXTENDS Naturals\nCONSTANT N, M\nVal == N + M\n====\n"}
	d, err = exportModules(t, "---- MODULE Root ----\nEXTENDS NM\nMCN == M + 1\nI == INSTANCE NM WITH M <- 10\nVARIABLE x\nInit == x = I!Val\nNext == x' = x\n====\n", nm, "CONSTANT M = 1 N <- MCN\nINIT Init\nNEXT Next\n")
	assert.Nil(t, d)
	assert.ErrorContains(t, err, "reads M, which the instance")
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
	_, _, _, err := resolveOverrides(graph, []Directive{{Kind: "CONSTANT", Name: "C", Override: "D"}}, true)
	assert.ErrorContains(t, err, "no level for D")
}

// TLC evaluates the replacement at every call site of the target, so a
// replacement that passes a parameter's level through where the target
// ignores it raises those call sites' levels above the exported ones. TLC
// 2026.11.15 fails F(x') in Init after F <- G (cases Lv2, W4) and follows the
// higher level in an invariant (Lv); equal or lower weights, and a constant
// operator target, check as before (W1, W2, W5).
func TestOverrideParameterWeights(t *testing.T) {
	const src = `---- MODULE Root ----
EXTENDS Naturals
CONSTANT K(_)
VARIABLE x
F(a) == 0
G(a) == a
H(a) == a + 0
GK(a) == a
F2(a, b) == a
G2(a, b) == b
Init == x = 0 /\ F(x') = 0 /\ G(x) = 0 /\ F2(0, x') = 0 /\ K(x) = 0
Next == x < 2 /\ x' = x + 1
====
`
	for cfg, why := range map[string]string{
		"CONSTANT K <- GK F <- G":   "parameter 1 through",
		"CONSTANT K <- GK F <- H":   "parameter 1 through",
		"CONSTANT K <- GK F2 <- G2": "parameter 2 through",
		"CONSTANT K <- GK G <- H":   "",
		"CONSTANT K <- GK G <- F":   "",
	} {
		_, err := exportModules(t, src, nil, cfg+"\nINIT Init\nNEXT Next\n")
		if why == "" {
			assert.NoError(t, err, cfg)
			continue
		}
		assert.ErrorContains(t, err, why, cfg)
		assert.ErrorContains(t, err, "can raise the level of a call", cfg)
	}
}

func TestOverrideUnknownWeightsReported(t *testing.T) {
	zero, one := 0, 1
	graph := &semantic.ResolvedGraph{Root: 1, Nodes: []semantic.ResolvedNode{
		{ID: 1, Kind: "module", Symbols: map[string]uint64{"F": 2, "G": 3}},
		{ID: 2, Kind: "definition", Name: "F", Level: &zero, Arity: &one, Params: []uint64{5}, Body: 4, Weights: []int{0}},
		{ID: 3, Kind: "definition", Name: "G", Level: &zero, Arity: &one, Params: []uint64{6}, Body: 4},
		{ID: 4, Kind: "integer"},
		{ID: 5, Kind: "formal", Name: "a"},
		{ID: 6, Kind: "formal", Name: "a"},
	}}
	_, _, _, err := resolveOverrides(graph, []Directive{{Kind: "CONSTANT", Name: "F", Override: "G"}}, true)
	assert.ErrorContains(t, err, "no level weights for G")
}
