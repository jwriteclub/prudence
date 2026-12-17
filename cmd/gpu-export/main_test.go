// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/community"
	"github.com/jwriteclub/prudence/internal/tlapm"
)

type exportedSource struct {
	Module string `json:"module"`
	Path   string `json:"path"`
	Origin string `json:"origin"`
	SHA256 string `json:"sha256"`
}

func exportSources(t *testing.T, args ...string) ([]exportedSource, error) {
	t.Helper()
	var out bytes.Buffer
	if err := run(context.Background(), args, &out); err != nil {
		return nil, err
	}
	var doc struct {
		Sources []exportedSource `json:"sources"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &doc))
	return doc.Sources, nil
}

func fileDigest(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// testdata/lib/spec/Spec.tla extends Ext (in libA and libB), Shared (libB only), Local (beside Spec and in libA) and
// FiniteSets (standard, and a different copy in libB).
func TestLibraryPath(t *testing.T) {
	dir := filepath.Join("testdata", "lib")
	spec, cfg := filepath.Join(dir, "spec", "Spec.tla"), filepath.Join(dir, "spec", "Spec.cfg")
	libA, libB := filepath.Join(dir, "libA"), filepath.Join(dir, "libB")

	_, err := exportSources(t, spec, cfg)
	assert.ErrorContains(t, err, `"Ext"`, "a library module resolves only through -lib")

	sources, err := exportSources(t, "-lib", libA, "-lib", libB, spec, cfg)
	require.NoError(t, err)
	got := map[string]exportedSource{}
	for _, s := range sources {
		got[s.Module] = s
	}
	// The root's directory first, then each -lib directory in order; a library module is workspace source.
	assert.Equal(t, exportedSource{"Local", "Local.tla", "workspace", fileDigest(t, filepath.Join(dir, "spec", "Local.tla"))}, got["Local"])
	assert.Equal(t, exportedSource{"Ext", "Ext.tla", "workspace", fileDigest(t, filepath.Join(libA, "Ext.tla"))}, got["Ext"])
	assert.Equal(t, exportedSource{"Shared", "Shared.tla", "workspace", fileDigest(t, filepath.Join(libB, "Shared.tla"))}, got["Shared"])
	// A standard module wins over a library copy, as on TLC's class path with tla2tools.jar first.
	assert.Equal(t, "standard", got["FiniteSets"].Origin)
	assert.Equal(t, "standard", got["Naturals"].Origin)
	assert.Len(t, sources, 7) // and Spec, and Sequences through FiniteSets
}

func TestLibraryPathMissingDirectory(t *testing.T) {
	dir := filepath.Join("testdata", "lib")
	_, err := exportSources(t, "-lib", filepath.Join(dir, "nope"), filepath.Join(dir, "spec", "Spec.tla"), filepath.Join(dir, "spec", "Spec.cfg"))
	assert.ErrorContains(t, err, "nope")
}

// testdata/community/spec/Spec.tla extends Statistics (CommunityModules only), Relation (a vendored copy beside the
// spec, and in CommunityModules) and Json (standard, and in CommunityModules).
func TestCommunityModulesResolvedByDefault(t *testing.T) {
	dir := filepath.Join("testdata", "community")
	spec, cfg := filepath.Join(dir, "spec", "Spec.tla"), filepath.Join(dir, "spec", "Spec.cfg")
	sources, err := exportSources(t, spec, cfg)
	require.NoError(t, err)
	got := map[string]exportedSource{}
	for _, s := range sources {
		got[s.Module] = s
	}
	statistics := fmt.Sprintf("%x", sha256.Sum256(community.Lookup("Statistics")))
	assert.Equal(t, exportedSource{"Statistics", "Statistics.tla", "community", statistics}, got["Statistics"])
	// A workspace copy of a CommunityModules module is a workspace module; a standard module shadows the release.
	assert.Equal(t, exportedSource{"Relation", "Relation.tla", "workspace", fileDigest(t, filepath.Join(dir, "spec", "Relation.tla"))}, got["Relation"])
	assert.Equal(t, "standard", got["Json"].Origin)
}

func TestCommunityModulesAfterLibraryDirectories(t *testing.T) {
	dir := filepath.Join("testdata", "community")
	lib := filepath.Join(dir, "lib")
	sources, err := exportSources(t, "-lib", lib, filepath.Join(dir, "spec", "Spec.tla"), filepath.Join(dir, "spec", "Spec.cfg"))
	require.NoError(t, err)
	for _, s := range sources {
		if s.Module == "Statistics" {
			assert.Equal(t, exportedSource{"Statistics", "Statistics.tla", "workspace", fileDigest(t, filepath.Join(lib, "Statistics.tla"))}, s)
			return
		}
	}
	t.Fatal("Statistics not exported")
}

// writeModules writes each name.tla (or .cfg) to dir and returns dir.
func writeModules(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, text := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	return dir
}

// A spec with TLAPS proofs loads without -lib: every bundled tlapm module resolves by default, and apart from the
// origins the export is the one -lib gives with the same files.
func TestTLAPMModulesResolvedByDefault(t *testing.T) {
	dir := writeModules(t, t.TempDir(), map[string]string{
		"Spec.tla": `---- MODULE Spec ----
EXTENDS Naturals, FiniteSetTheorems, SequenceTheorems, TLAPS
VARIABLE x
Init == x = 0
Next == x' = (x + 1) % 3
Inv == x \in 0..2 /\ {x} \in FiniteSubsetsOf(0..2)
THEOREM Init => Inv
  BY SMT, FS_Subset DEF Init, Inv
====
`,
		"Spec.cfg": "INIT Init\nNEXT Next\nINVARIANT Inv\n",
	})
	spec, cfg := filepath.Join(dir, "Spec.tla"), filepath.Join(dir, "Spec.cfg")
	lib := map[string]string{}
	for _, name := range tlapm.Names() {
		lib[name+".tla"] = string(tlapm.Lookup(name))
	}
	libDir := writeModules(t, filepath.Join(dir, "lib"), lib)

	var bundled, supplied bytes.Buffer
	require.NoError(t, run(context.Background(), []string{spec, cfg}, &bundled))
	require.NoError(t, run(context.Background(), []string{"-lib", libDir, spec, cfg}, &supplied))
	assert.Equal(t, len(tlapm.Names()), strings.Count(bundled.String(), `"origin":"tlapm"`))
	assert.NotContains(t, supplied.String(), `"origin":"tlapm"`)
	assert.Equal(t, supplied.String(), strings.ReplaceAll(bundled.String(), `"origin":"tlapm"`, `"origin":"workspace"`))
}

// A user's module wins over the bundled tlapm module of the same name, beside the spec and in a -lib directory, and
// the bundled modules resolve their own dependencies to it. A standard module wins over tlapm's copy of it.
func TestTLAPMModulesShadowing(t *testing.T) {
	dir := t.TempDir()
	const root = "---- MODULE Spec ----\nEXTENDS FiniteSetTheorems, TLAPS\nVARIABLE x\nInit == x = Mine\nNext == UNCHANGED x\n====\n"
	const own = "---- MODULE NaturalsInduction ----\nEXTENDS Integers\nMine == 7\n====\n"
	const cfgText = "INIT Init\nNEXT Next\n"
	// tlapm's library has its own FiniteSets.
	lib := writeModules(t, filepath.Join(dir, "lib"), map[string]string{
		"NaturalsInduction.tla": own,
		"FiniteSets.tla":        "---- MODULE FiniteSets ----\nOther == 0\n====\n",
	})
	beside := writeModules(t, filepath.Join(dir, "beside"), map[string]string{"Spec.tla": root, "Spec.cfg": cfgText, "NaturalsInduction.tla": own})
	apart := writeModules(t, filepath.Join(dir, "apart"), map[string]string{"Spec.tla": root, "Spec.cfg": cfgText})

	for _, args := range [][]string{
		{filepath.Join(beside, "Spec.tla"), filepath.Join(beside, "Spec.cfg")},
		{"-lib", lib, filepath.Join(apart, "Spec.tla"), filepath.Join(apart, "Spec.cfg")},
	} {
		sources, err := exportSources(t, args...)
		require.NoError(t, err)
		got := map[string]exportedSource{}
		for _, s := range sources {
			got[s.Module] = s
		}
		assert.Equal(t, exportedSource{"NaturalsInduction", "NaturalsInduction.tla", "workspace", fmt.Sprintf("%x", sha256.Sum256([]byte(own)))}, got["NaturalsInduction"])
		assert.Equal(t, exportedSource{"TLAPS", "TLAPS.tla", "tlapm", fmt.Sprintf("%x", sha256.Sum256(tlapm.Lookup("TLAPS")))}, got["TLAPS"])
		assert.Equal(t, "tlapm", got["WellFoundedInduction"].Origin)
		assert.Equal(t, "community", got["Functions"].Origin)
		assert.Equal(t, "standard", got["FiniteSets"].Origin)
		assert.Equal(t, "standard", got["Integers"].Origin)
	}
}

func TestMissingModuleRefusedByName(t *testing.T) {
	dir := filepath.Join("testdata", "community", "missing")
	_, err := exportSources(t, filepath.Join(dir, "Spec.tla"), filepath.Join(dir, "Spec.cfg"))
	require.Error(t, err)
	assert.ErrorContains(t, err, `module "NoSuchModule"`)
	assert.ErrorContains(t, err, "bundled CommunityModules release")
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// testdata/monolith/spec/Spec.tla extends Inner, which extends Base; both follow Spec in its own file, and
// testdata/monolith/lib holds another Base. SANY reads a module from the root's file only once no file resolves it.
func TestLaterModulesOfTheRootFile(t *testing.T) {
	dir := filepath.Join("testdata", "monolith")
	spec, cfg := filepath.Join(dir, "spec", "Spec.tla"), filepath.Join(dir, "spec", "Spec.cfg")
	sources, err := exportSources(t, spec, cfg)
	require.NoError(t, err)
	got := map[string]exportedSource{}
	for _, s := range sources {
		got[s.Module] = s
	}
	assert.Equal(t, "Spec.tla", got["Inner"].Path)
	assert.Equal(t, "workspace", got["Inner"].Origin)
	assert.Equal(t, "Spec.tla", got["Base"].Path)

	sources, err = exportSources(t, "-lib", filepath.Join(dir, "lib"), spec, cfg)
	require.NoError(t, err)
	got = map[string]exportedSource{}
	for _, s := range sources {
		got[s.Module] = s
	}
	assert.Equal(t, exportedSource{"Base", "Base.tla", "workspace", fileDigest(t, filepath.Join(dir, "lib", "Base.tla"))}, got["Base"])
	assert.Equal(t, "Spec.tla", got["Inner"].Path)
}

// testdata/graphs: the finite overrides of the graph path operators (community.Overrides) are applied to the bundled
// Graphs and UndirectedGraphs, listed in the claros_overrides field with the digest of the text as found; a vendored Graphs with
// LF line ends and a modified SimplePath gets the overrides of its other two release definitions only.
func TestGraphOverridesListed(t *testing.T) {
	type src struct {
		Module    string   `json:"module"`
		Origin    string   `json:"origin"`
		SHA256    string   `json:"sha256"`
		Overrides []string `json:"claros_overrides"`
	}
	sources := func(dir string) map[string]src {
		var out bytes.Buffer
		require.NoError(t, run(context.Background(), []string{filepath.Join(dir, "Spec.tla"), filepath.Join(dir, "Spec.cfg")}, &out))
		var doc struct {
			Sources []src `json:"sources"`
		}
		require.NoError(t, json.Unmarshal(out.Bytes(), &doc))
		m := map[string]src{}
		for _, s := range doc.Sources {
			m[s.Module] = s
		}
		return m
	}
	bundled := sources(filepath.Join("testdata", "graphs", "spec"))
	assert.Equal(t, []string{"Graphs!AreConnectedIn", "Graphs!IsStronglyConnected", "Graphs!SimplePath"}, bundled["Graphs"].Overrides)
	assert.Equal(t, fmt.Sprintf("%x", sha256.Sum256(community.Lookup("Graphs"))), bundled["Graphs"].SHA256)
	assert.Equal(t, []string{"UndirectedGraphs!AreConnectedIn", "UndirectedGraphs!ConnectedComponents", "UndirectedGraphs!SimplePath"}, bundled["UndirectedGraphs"].Overrides)
	assert.Empty(t, bundled["Relation"].Overrides)
	vendored := sources(filepath.Join("testdata", "graphs", "vendored"))
	assert.Equal(t, "workspace", vendored["Graphs"].Origin)
	assert.Equal(t, []string{"Graphs!AreConnectedIn", "Graphs!IsStronglyConnected"}, vendored["Graphs"].Overrides)
	assert.Equal(t, fileDigest(t, filepath.Join("testdata", "graphs", "vendored", "Graphs.tla")), vendored["Graphs"].SHA256)
}
