// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"strings"
	"testing"
)

// Stock SANY v1.8.0 (tlaplus 7c00e6c) no longer exports Trace from TLCExt.
func TestStandardTLCExtTrace(t *testing.T) {
	r := checkText(t, "", "M.tla", "---- MODULE M ----\nEXTENDS TLCExt\nHistory == Trace\n====\n", noModules)
	if r.Completion != CompletionComplete || len(r.Diagnostics) != 1 ||
		r.Diagnostics[0].Code != "semantic/4200" || r.Diagnostics[0].Message != "Unknown operator: `Trace'." {
		t.Fatalf("TLCExt Trace: %+v", r)
	}
}

// The TLC and _CBORTrace fixtures are unchanged from 5073dc5.
func TestStandardModulesV180(t *testing.T) {
	// TLC.tla gained five comment lines in v1.8.0, which moves TLCGet to line 80.
	r := checkText(t, "", "B.tla", "---- MODULE B ----\nEXTENDS TLC\nTLCGet(i) == 1\n====\n", noModules)
	found := false
	for _, d := range r.Diagnostics {
		if strings.Contains(d.Message, "This duplicates the one at line 80, col 1 to line 80, col 28 of module TLC.") {
			found = true
		}
	}
	if !found {
		t.Fatalf("TLC redefinition: %+v", r.Diagnostics)
	}

	// _CBORTrace is new in v1.8.0. SANY does not find CBOR, a community
	// module, on its own, and neither does prudence.
	r = checkText(t, "", "A.tla", "---- MODULE A ----\nEXTENDS _CBORTrace\n====\n", noModules)
	for _, d := range r.Diagnostics {
		if strings.Contains(d.Message, "Cannot find source file for module CBOR imported in module _CBORTrace.") {
			return
		}
	}
	t.Fatalf("_CBORTrace without CBOR: %+v", r.Diagnostics)
}
