// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Package community provides the bundled CommunityModules release that
// gpu-export resolves modules from when a spec does not supply them.
package community

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// Release is the CommunityModules revision the embedded modules come from.
const Release = "1805e9d5e1cef05d74806309fb87788e69b48f26"

//go:embed modules/*.tla
var modules embed.FS

// Lookup returns a fresh copy of the named module's source, or nil if the
// release has no module of that name.
func Lookup(name string) []byte {
	// Module names are identifiers, not paths. Reject path syntax before lookup.
	if name == "" {
		return nil
	}
	for _, r := range name {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return nil
		}
	}
	b, err := fs.ReadFile(modules, "modules/"+name+".tla")
	if err != nil {
		return nil
	}
	return b
}

// Names lists the release's modules in sorted order.
func Names() []string {
	entries, err := fs.ReadDir(modules, "modules")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), ".tla"))
	}
	sort.Strings(names)
	return names
}
