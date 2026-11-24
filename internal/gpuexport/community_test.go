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

	"github.com/jwriteclub/prudence/internal/community"
	"github.com/jwriteclub/prudence/internal/modulegraph"
)

func noWorkspace(_ context.Context, name string) (modulegraph.Input, error) {
	return modulegraph.Input{}, fs.ErrNotExist
}

// Every module of the bundled release exports through the default resolution, except theorem modules that need a
// tlapm library module (not a CommunityModules module, so refused by name).
func TestEveryBundledCommunityModuleExports(t *testing.T) {
	opts := Options{CommunityModules: true}
	for _, name := range community.Names() {
		root := modulegraph.Input{FileName: "Root", Path: "Root.tla", Text: []byte("---- MODULE Root ----\nEXTENDS " + name + "\n====\n")}
		doc, err := ExportWith(context.Background(), root, noWorkspace, "Root.cfg", nil, opts)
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
