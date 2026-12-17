// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

// A root file holding further modules after its own, as in tlaplus test-model Github817.tla and
// NoFairnessButLiveProp.tla: Inner extends Base, both defined only in the root's file.
const monolithRoot = `---- MODULE Root ----
EXTENDS Naturals
VARIABLE x
I == INSTANCE Inner WITH v <- x
Init == x = 0
Next == x' = (x + 1) % 3
Ok == I!Small
====
---- MODULE Inner ----
EXTENDS Base
VARIABLE v
Small == v < Limit
====
---- MODULE Base ----
EXTENDS Naturals
Limit == 3
====
`

func sourcesByModule(d *Document) map[string]InputIdentity {
	out := map[string]InputIdentity{}
	for _, s := range d.Sources {
		out[s.Module] = s
	}
	return out
}

// SANY falls back to a later module of the root's file once no file resolves (FileUtil.createNamedInputStream,
// MonolithSpecExtractor.module), for a module the root names and for one such a module names in turn.
func TestLaterModuleOfTheRootFile(t *testing.T) {
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte(monolithRoot)}
	cfg := []byte("INIT Init\nNEXT Next\nINVARIANT Ok\n")
	for _, opts := range []Options{{}, {CommunityModules: true}} {
		doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", cfg, opts)
		require.NoError(t, err, "%+v", opts)
		got := sourcesByModule(doc)
		for _, name := range []string{"Inner", "Base"} {
			assert.Equal(t, "workspace", got[name].Origin, name)
			assert.Equal(t, "Root.tla", got[name].Path, name)
		}
		assert.Equal(t, "standard", got["Naturals"].Origin)
		assert.Len(t, doc.Sources, 4)
	}
}

// The root's file is the last resort: a module the resolver finds wins over a same-named module in the root's file.
func TestResolvedFileWinsOverTheRootFile(t *testing.T) {
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte(monolithRoot)}
	base := []byte("---- MODULE Base ----\nEXTENDS Naturals\nLimit == 2\n====\n")
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		if name == "Base" {
			return modulegraph.Input{Path: "Base.tla", Text: base}, nil
		}
		return modulegraph.Input{}, fs.ErrNotExist
	}
	doc, err := ExportWith(context.Background(), root, resolve, "Root.cfg", []byte("INIT Init\nNEXT Next\n"), Options{CommunityModules: true})
	require.NoError(t, err)
	got := sourcesByModule(doc)
	assert.Equal(t, InputIdentity{Module: "Base", Path: "Base.tla", Origin: "workspace", SHA256: digest(base)}, got["Base"])
	assert.Equal(t, "Root.tla", got["Inner"].Path)
}

// A module neither resolved nor in the root's file is still refused by name.
func TestModuleMissingFromTheRootFileRefused(t *testing.T) {
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte("---- MODULE Root ----\nEXTENDS Nowhere\n====\n---- MODULE Other ----\n====\n")}
	_, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", nil, Options{CommunityModules: true})
	assert.ErrorContains(t, err, `module "Nowhere" is not in the workspace, the standard modules, the bundled CommunityModules release, the bundled tlapm modules or the root module's file`)
	assert.ErrorIs(t, err, fs.ErrNotExist)
	_, err = Export(context.Background(), root, noWorkspace, "Root.cfg", nil)
	assert.ErrorContains(t, err, `module "Nowhere": file does not exist`)
}

// The text read from the root's file runs from the module's header through its first ==== line (MonolithSpecExtractor).
func TestLaterModuleText(t *testing.T) {
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte(monolithRoot)}
	doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", []byte("INIT Init\nNEXT Next\n"), Options{CommunityModules: true})
	require.NoError(t, err)
	got := sourcesByModule(doc)
	assert.Equal(t, digest([]byte("---- MODULE Inner ----\nEXTENDS Base\nVARIABLE v\nSmall == v < Limit\n====\n")), got["Inner"].SHA256)
	assert.Equal(t, digest([]byte("---- MODULE Base ----\nEXTENDS Naturals\nLimit == 3\n====\n")), got["Base"].SHA256)
}

// A standard module and the bundled CommunityModules and tlapm modules win over a same-named module in the root's file:
// TLC finds them on its class path or library path, which the resolver searches before SANY falls back to the root's
// file.
func TestLibraryModulesWinOverTheRootFile(t *testing.T) {
	src := "---- MODULE Root ----\nEXTENDS Naturals, Functions, TLAPS\nX == Range(<<1>>)\n====\n" +
		"---- MODULE Naturals ----\nZ == 0\n====\n---- MODULE Functions ----\nW == 0\n====\n---- MODULE TLAPS ----\nV == 0\n====\n"
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte(src)}
	doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", nil, Options{CommunityModules: true})
	require.NoError(t, err)
	got := sourcesByModule(doc)
	assert.Equal(t, "standard", got["Naturals"].Origin)
	assert.Equal(t, "community", got["Functions"].Origin)
	assert.Equal(t, "Functions.tla", got["Functions"].Path)
	assert.Equal(t, "tlapm", got["TLAPS"].Origin)
	assert.Equal(t, "TLAPS.tla", got["TLAPS"].Path)
}

// The root's file is indexed once, so lookups of later modules after a long
// stretch of text do not rescan it: six lookups past 30 MiB of padding used to
// exhaust MaxTotalMonolithBytes.
func TestMonolithLookupsDoNotRescan(t *testing.T) {
	head := "---- MODULE Root ----\nEXTENDS M1, M2, M3, M4, M5, M6\n====\n"
	pad := strings.Repeat("\\* padding line outside any module\n", (30<<20)/35)
	var tail strings.Builder
	for i := 1; i <= 6; i++ {
		fmt.Fprintf(&tail, "---- MODULE M%d ----\nV%d == %d\n====\n", i, i, i)
	}
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte(head + pad + tail.String())}
	require.Less(t, len(root.Text), MaxSourceBytes)
	doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", nil, Options{})
	require.NoError(t, err)
	got := sourcesByModule(doc)
	for i := 1; i <= 6; i++ {
		assert.Equal(t, "Root.tla", got[fmt.Sprintf("M%d", i)].Path)
	}
}
