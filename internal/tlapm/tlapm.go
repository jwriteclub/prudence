// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Package tlapm provides the modules of the TLA+ proof system's library that
// gpu-export resolves when a spec does not supply them.
package tlapm

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// Revision is the tlaplus/tlapm commit the embedded modules come from.
const Revision = "568722253719604cea2cbfaff537c58208084a87"

//go:embed modules/*.tla
var modules embed.FS

// Lookup returns a fresh copy of the named module's source, or nil if it is
// not bundled.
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

// Names lists the bundled modules in sorted order.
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
