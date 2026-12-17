// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

// ModelConfig ends a name list at the next keyword or the end of the file,
// so a list may be empty (Examples acp/ACP_SB_TLC.cfg: PROPERTIES with
// every name commented out, then CHECK_DEADLOCK or PROPERTY).
func TestConfigEmptyLists(t *testing.T) {
	for cfg, want := range map[string][]string{
		"SPECIFICATION Spec\nPROPERTIES\n\\* AC1 AC2\nCHECK_DEADLOCK FALSE": {"SPECIFICATION", "CHECK_DEADLOCK"},
		"SPECIFICATION Spec\nPROPERTIES\nPROPERTY AllDecide":                {"SPECIFICATION", "PROPERTY"},
		"CONSTANTS\nINIT Init NEXT Next INVARIANTS":                         {"INIT", "NEXT"},
		"INIT Init NEXT Next POSTCONDITION _POSSIBLE":                       {"INIT", "NEXT"},
	} {
		ds, err := parseConfig(context.Background(), "e.cfg", []byte(cfg))
		require.NoError(t, err, cfg)
		var got []string
		for _, d := range ds {
			got = append(got, d.Kind)
		}
		assert.Equal(t, want, got, cfg)
	}
}

func TestConfigPeriodic(t *testing.T) {
	for _, cfg := range []string{"_PERIODIC P", "INVARIANTS _PERIODIC P"} {
		ds, err := parseConfig(context.Background(), "e.cfg", []byte(cfg))
		require.NoError(t, err, cfg)
		require.Len(t, ds, 1, cfg)
		assert.Equal(t, "_PERIODIC", ds[0].Kind)
		assert.Equal(t, "P", ds[0].Name)
	}
	for cfg, why := range map[string]string{
		"_PERIODIC":                "expected identifier",
		"_PERIODIC P\n_PERIODIC Q": "duplicate _PERIODIC",
		"_PERIODIC P Q":            `unsupported configuration directive near "Q"`,
	} {
		_, err := parseConfig(context.Background(), "e.cfg", []byte(cfg))
		assert.ErrorContains(t, err, why, cfg)
	}
}

// The cfg forms TLC reads beyond `Name = v` and `Name <- Def`: operator
// symbols on either side of `<-` (suite test30), `Name = [M] v`, operator
// table lines `F(a, b) = v` and the _POSSIBLE list.
func TestConfigForms(t *testing.T) {
	cfg := "CONSTANT\n ++ <- PlusPlus\n Plus <- +\n \\o <- +\n Lim = [Base] 40\n F(0, \"a\") = {1}\n" +
		"_POSSIBLE Done Swap\nINVARIANT Inv"
	ds, err := parseConfig(context.Background(), "f.cfg", []byte(cfg))
	require.NoError(t, err)
	require.Len(t, ds, 8)
	assert.Equal(t, [2]string{"++", "PlusPlus"}, [2]string{ds[0].Name, ds[0].Override})
	assert.Equal(t, [2]string{"Plus", "+"}, [2]string{ds[1].Name, ds[1].Override})
	assert.Equal(t, [2]string{`\o`, "+"}, [2]string{ds[2].Name, ds[2].Override})
	assert.Equal(t, "Base", ds[3].Module)
	assert.Equal(t, "40", ds[3].Value.Text)
	assert.Empty(t, ds[3].Override)
	assert.Equal(t, "F", ds[4].Name)
	require.Len(t, ds[4].Args, 2)
	assert.Equal(t, "integer", ds[4].Args[0].Kind)
	assert.Equal(t, "string", ds[4].Args[1].Kind)
	assert.Equal(t, "set", ds[4].Value.Kind)
	assert.Equal(t, [2]string{"_POSSIBLE", "Done"}, [2]string{ds[5].Kind, ds[5].Name})
	assert.Equal(t, [2]string{"_POSSIBLE", "Swap"}, [2]string{ds[6].Kind, ds[6].Name})
	assert.Equal(t, "INVARIANT", ds[7].Kind)
	for _, bad := range []string{"CONSTANT F(1) = [M] 2", "CONSTANT F() = 1", "CONSTANT + = 1 2"} {
		_, err := parseConfig(context.Background(), "f.cfg", []byte(bad))
		assert.Error(t, err, bad)
	}
}

const opSource = `---- MODULE Ops ----
EXTENDS Naturals, Sequences
CONSTANT _++_, Plus(_, _), F(_), G(_, _), K
VARIABLE x
PlusPlus(a, b) == <<a, b>>
Init == x = 1
Next == x' = x
Inv == /\ (2 ++ (x + 3)) = <<2, 4>>
       /\ Plus(2, x + 3) = 6
       /\ 1 \o 2 = 3
       /\ F(0) = 1 /\ G(1, "a") = {1} /\ K = 2
Done == x = 1
====
`

func exportOps(t *testing.T, cfg string) (*Document, error) {
	t.Helper()
	input := modulegraph.Input{Path: "Ops.tla", FileName: "Ops", Text: []byte(opSource)}
	return ExportWith(context.Background(), input, nil, "Ops.cfg", []byte(cfg), Options{KeepOverridesUnapplied: true})
}

// TLC looks both sides of an override up by name, an operator symbol
// included (SpecProcessor.processConstantDefns): `++ <- PlusPlus` replaces
// the declared infix constant, `Plus <- +` binds an operator constant to
// Naturals' +, `\o <- +` replaces the Sequences definition.
func TestOperatorSymbolOverrides(t *testing.T) {
	d, err := exportOps(t, "INIT Init NEXT Next INVARIANT Inv\nCONSTANT ++ <- PlusPlus Plus <- + \\o <- + F(0) = 1 G(1, \"a\") = {1} K = 2")
	require.NoError(t, err)
	byID := nodeIndex(d)
	root := byID[d.Root]
	got := map[string][2]uint64{}
	for _, o := range d.ConfigOverrides {
		got[o.Name] = [2]uint64{o.Target, o.Definition}
	}
	assert.Equal(t, [2]uint64{root.Symbols["++"], root.Symbols["PlusPlus"]}, got["++"])
	assert.Equal(t, [2]uint64{root.Symbols["Plus"], root.Symbols["+"]}, got["Plus"])
	assert.Equal(t, [2]uint64{root.Symbols[`\o`], root.Symbols["+"]}, got[`\o`])
	assert.Equal(t, "constant", byID[got["++"][0]].Kind)
	assert.Equal(t, "definition", byID[got[`\o`][0]].Kind)
	var table []Directive
	for _, c := range d.Config {
		if c.Kind == "CONSTANT" && len(c.Args) > 0 {
			table = append(table, c)
		}
	}
	require.Len(t, table, 2)
	assert.Equal(t, "F", table[0].Name)
	assert.Equal(t, "G", table[1].Name)
	assert.Len(t, table[1].Args, 2)
	// TLC interns a table line's arguments as it parses them.
	assert.Contains(t, d.ValueOrder.Values, "a")
}

func TestOperatorTableRefusals(t *testing.T) {
	base := "INIT Init NEXT Next INVARIANT Inv\nCONSTANT ++ <- PlusPlus Plus <- + K = 2 "
	for cfg, why := range map[string]string{
		base + "F(0) = 1 F(1, 2) = 1 G(1, 1) = 1": "has 2 arguments for arity 1",
		base + "F(0) = 1 F = 2 G(1, 1) = 1":       "both a value and operator table lines",
		base + "F(0) = 1 G(1, 1) = 1 H(1) = 1":    "operator table H is not a constant or definition",
	} {
		d, err := exportOps(t, cfg)
		assert.Nil(t, d, cfg)
		assert.ErrorContains(t, err, why, cfg)
	}
}

// ModelConfig keeps the last `Name <- Def` of a name (a table put) and
// SpecProcessor the last `Name = v` (makeConstantTable), so a repeat
// replaces the earlier setting (PlusCal.cfg repeats an override, suite
// test27.cfg an assignment).
func TestRepeatedSettingsKeepTheLast(t *testing.T) {
	d, err := exportOverride(t, "CONSTANTS C <- MCC K = 1 F <- MCF C <- MCInv C <- MCC K = 2\nINIT Init NEXT Next")
	require.NoError(t, err)
	require.Len(t, d.ConfigOverrides, 2)
	assert.Equal(t, "F", d.ConfigOverrides[0].Name)
	assert.Equal(t, "C", d.ConfigOverrides[1].Name)
	assert.Equal(t, "MCC", d.ConfigOverrides[1].Override)
	var values []string
	for _, c := range d.Config {
		if c.Kind == "CONSTANT" {
			values = append(values, c.Name+"="+c.Value.Text)
		}
	}
	assert.Equal(t, []string{"K=2"}, values)
}

// `D = [M] v` gives the body of M's definition D the value (SpecProcessor
// sets the body's tool object), so the extended D, the named instance's
// B!D and a LET instance's L!D all evaluate it: tlx OvrEntryM, which TLC
// passes. Each copy gets its own CONSTANT directive with the copy as
// Target.
func TestScopedAssignmentReachesEveryCopy(t *testing.T) {
	root := `---- MODULE MC ----
EXTENDS Base
B == INSTANCE Base
ASSUME <<Twice, B!Twice, LET L == INSTANCE Base IN L!Twice>> = <<40, 40, 40>>
Spec == Init /\ [][B!Next]_x
====
`
	d, err := exportScoped(root, "CONSTANT N = 5\nCONSTANT Twice = [Base] 40\nSPECIFICATION Spec\n", Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	g := newScopedGraph(d)
	base := g.module("Base")
	var names []string
	for _, c := range d.Config {
		if c.Kind != "CONSTANT" || c.Name == "N" {
			continue
		}
		names = append(names, c.Name)
		assert.Equal(t, "Base", c.Module)
		assert.Equal(t, base.ID, c.Scope)
		assert.Equal(t, "40", c.Value.Text)
		assert.Equal(t, "definition", g.byID[c.Target].Kind)
	}
	assert.Equal(t, []string{"Twice", "B!Twice", "L!Twice"}, names)
	assert.Equal(t, base.Symbols["Twice"], d.Config[1].Target)
	assert.Empty(t, d.ConfigOverrides)

	// A root assignment of the shared definition wins for that node: TLC reads its own value first.
	d, err = exportScoped(root, "CONSTANT N = 5\nCONSTANT Twice = [Base] 40 Twice = 7\nSPECIFICATION Spec\n", Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	names = nil
	for _, c := range d.Config {
		if c.Kind == "CONSTANT" && c.Module != "" {
			names = append(names, c.Name)
		}
	}
	assert.Equal(t, []string{"B!Twice", "L!Twice"}, names)

	// The same value through MC, whose context holds Base's Twice by EXTENDS, sets the same body again: one
	// directive per copy. A different value is refused, since the result would depend on TLC's module order.
	d, err = exportScoped(root, "CONSTANT N = 5\nCONSTANT Twice = [Base] 40 Twice = [MC] 40\nSPECIFICATION Spec\n", Options{KeepOverridesUnapplied: true})
	require.NoError(t, err)
	assert.Len(t, d.Config, 5)
	_, err = exportScoped(root, "CONSTANT N = 5\nCONSTANT Twice = [Base] 40 Twice = [MC] 41\nSPECIFICATION Spec\n", Options{KeepOverridesUnapplied: true})
	assert.ErrorContains(t, err, "two different values")
}

// TLC assigns nothing for an `=[M]` whose module is not in the
// specification or whose name is no definition of M, and reports nothing
// (tlx CC1: `Foo = [NoSuchM] 8`); a definition with parameters or of a
// non-constant level is refused.
func TestScopedAssignmentEdges(t *testing.T) {
	for _, cfg := range []string{
		"CONSTANT N = 5 Twice = [Nowhere] 1 SPECIFICATION Spec",
		"CONSTANT N = 5 N = [Base] 1 SPECIFICATION Spec",
		"CONSTANT N = 5 Missing = [Base] 1 SPECIFICATION Spec",
	} {
		d, err := exportScoped(scopedRoot, cfg, Options{})
		require.NoError(t, err, cfg)
		assert.Len(t, d.Config, 2, cfg)
	}
	for cfg, why := range map[string]string{
		"CONSTANT N = 5 Ok = [Base] 1 SPECIFICATION Spec":   "definition Ok has arity 1",
		"CONSTANT N = 5 Init = [Base] 1 SPECIFICATION Spec": "definition Init is not constant-level",
	} {
		d, err := exportScoped(scopedRoot, cfg, Options{})
		assert.Nil(t, d, cfg)
		assert.ErrorContains(t, err, why, cfg)
	}
}

// _POSSIBLE names travel as directives in cfg order.
func TestPossibleExported(t *testing.T) {
	d, err := exportOps(t, "INIT Init NEXT Next INVARIANT Inv\nCONSTANT ++ <- PlusPlus Plus <- + F(0) = 1 G(1, \"a\") = {1} K = 2\n_POSSIBLE Done\n")
	require.NoError(t, err)
	last := d.Config[len(d.Config)-1]
	assert.Equal(t, [2]string{"_POSSIBLE", "Done"}, [2]string{last.Kind, last.Name})
}
