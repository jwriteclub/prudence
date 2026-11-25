// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence"
	"github.com/jwriteclub/prudence/internal/community"
	"github.com/jwriteclub/prudence/internal/modulegraph"
)

func noWorkspace(_ context.Context, name string) (modulegraph.Input, error) {
	return modulegraph.Input{}, fs.ErrNotExist
}

// precedenceRefused are the bundled theorem modules that TLC 2026.11.15's SANY rejects with a precedence conflict
// (SUBSET S \union {x}, SUBSET Nat \ {0}; SUBSET is 8-8 since tlaplus 417491ec7), with that jar's message
// (checked 2026-11-24).
var precedenceRefused = map[string]string{
	"FiniteSetsExtTheorems":        "Precedence conflict between ops SUBSET in block line 191, col 22 to line 191, col 27 of module FiniteSetsExtTheorems and \\.",
	"FiniteSetsExtTheorems_proofs": "Precedence conflict between ops SUBSET in block line 298, col 22 to line 298, col 27 of module FiniteSetsExtTheorems_proofs and \\.",
	"FoldsTheorems":                "Precedence conflict between ops SUBSET in block line 105, col 36 to line 105, col 41 of module FoldsTheorems and \\union.",
	"FoldsTheorems_proofs":         "Precedence conflict between ops SUBSET in block line 274, col 36 to line 274, col 41 of module FoldsTheorems_proofs and \\union.",
}

// Every module of the bundled release exports through the default resolution, except theorem modules that need a
// tlapm library module (not a CommunityModules module, so refused by name) or that SANY cannot parse.
func TestEveryBundledCommunityModuleExports(t *testing.T) {
	opts := Options{CommunityModules: true}
	for _, name := range community.Names() {
		root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte("---- MODULE Root ----\nEXTENDS " + name + "\n====\n")}
		doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", nil, opts)
		if conflict, ok := precedenceRefused[name]; ok {
			assert.ErrorContains(t, err, name+".tla: module parse incomplete", name)
			res, perr := prudence.Parse(context.Background(), name+".tla", community.Lookup(name), prudence.Options{})
			require.NoError(t, perr, name)
			var errs []string
			for _, d := range res.Diagnostics {
				if d.Severity == prudence.SeverityError {
					errs = append(errs, d.Message)
				}
			}
			require.Len(t, errs, 1, name)
			assert.Contains(t, errs[0], conflict, name)
			continue
		}
		if strings.Contains(name, "Theorems") && err != nil {
			assert.ErrorContains(t, err, "is not in the workspace, the standard modules, the bundled CommunityModules release or the root module's file", name)
			continue
		}
		require.NoError(t, err, name)
		origins := map[string]string{}
		for _, s := range doc.Sources {
			origins[s.Module] = s.Origin
		}
		if name == "Json" {
			assert.Equal(t, "standard", origins[name], "the standard Json shadows the release's")
			continue
		}
		assert.Equal(t, "community", origins[name], name)
		assert.Equal(t, "workspace", origins["Root"])
	}
}

func TestCommunityModulesOffByDefault(t *testing.T) {
	root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte("---- MODULE Root ----\nEXTENDS Functions\n====\n")}
	_, err := Export(context.Background(), root, noWorkspace, "Root.cfg", nil)
	assert.ErrorContains(t, err, `module "Functions": file does not exist`)
}
