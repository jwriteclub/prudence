// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package gpuexport

import (
	"context"
	"encoding/json"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/modulegraph"
)

// The expected order was confirmed with the pinned TLC 1.8.0 UniqueString
// table: cfg values first, then SANY's static names, then module tokens in
// parse order, then the remaining strings in semantic node order.
func TestNativeValueOrderFollowsTLCInternPhases(t *testing.T) {
	src := `---- MODULE OrderRoot ----
EXTENDS Naturals
CONSTANTS Proc, Nil
VARIABLE x
Init == x = [state |-> "idle", who |-> "Proc"]
Next == \/ x' = [x EXCEPT !.state = "busy"]
        \/ x' = [state |-> "state", who |-> "Nat"]
        \/ x' = [state |-> "TRUE", who |-> "p2"]
====
`
	cfg := []byte("CONSTANTS Proc = {p2, p1}\nNil = Nil\nINIT Init\nNEXT Next\n")
	input := modulegraph.Input{Path: "OrderRoot.tla", FileName: "OrderRoot", Text: []byte(src)}
	doc, err := Export(context.Background(), input, nil, "OrderRoot.cfg", cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"p2", "p1", "Nil", "TRUE", "Proc", "state", "who", "Nat", "idle", "busy"}
	if doc.ValueOrder == nil || doc.ValueOrder.Version != 1 || doc.ValueOrder.Source != "native" {
		t.Fatalf("value order header: %+v", doc.ValueOrder)
	}
	if !reflect.DeepEqual(doc.ValueOrder.Values, want) {
		t.Fatalf("value order\n got %q\nwant %q", doc.ValueOrder.Values, want)
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"value_order":{"version":1,"source":"native","values":["p2",`) {
		t.Fatalf("value_order missing from the encoded document")
	}
}

func TestTokenImagesAreInSourceOrder(t *testing.T) {
	src := "---- MODULE T ----\nA == \"s\" \\o B\nB == A\n====\n"
	a, err := modulegraph.AcquireFlatExternal(context.Background(), modulegraph.Input{Path: "T.tla", FileName: "T", Text: []byte(src)}, nil,
		modulegraph.AcquisitionLimits{MaxDepth: 100, MaxVisits: 1000, MaxUnits: 10, MaxEdges: 10, MaxNodes: 10000, MaxSourceBytes: 1 << 20, MaxTotalBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	got := tokenImages(a.Root.Parse.Tree)
	want := []string{"---- MODULE", "T", "----", "A", "==", `"s"`, `\o`, "B", "B", "==", "A", "===="}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tokens\n got %q\nwant %q", got, want)
	}
}

// SANY creates a theorem's string literals while it analyzes the theorem, so
// TLC interns them then even though the export drops the theorem's statement
// and proof. Each case was run on TLC 2026.11.15: the CHOOSE over {"a", "b"}
// picks "b" and the printed set is {"b", "a"}, so "b" is interned first.
func TestValueOrderCountsSkippedTheoremStrings(t *testing.T) {
	const body = "VARIABLES x, y, z\n" +
		"Init == x = \"a\" /\\ y = {\"a\", \"b\"} /\\ z = CHOOSE s \\in {\"a\", \"b\"} : TRUE\n" +
		"Next == x' = \"b\" /\\ UNCHANGED <<y, z>>\n" +
		"Inv == y = {}\n====\n"
	thm := "---- MODULE Thm ----\nTHEOREM \"b\" /= \"a\"\n====\n"
	resolve := func(_ context.Context, name string) (modulegraph.Input, error) {
		if name != "Thm" {
			return modulegraph.Input{}, fs.ErrNotExist
		}
		return modulegraph.Input{Path: "Thm.tla", Text: []byte(thm)}, nil
	}
	for name, head := range map[string]string{
		"statement": "THEOREM T == \"b\" /= \"a\"\n",
		"proof":     "THEOREM T == TRUE\n<1>1. \"b\" = \"b\" OBVIOUS\n<1>2. QED BY <1>1\n",
		"extended":  "EXTENDS Thm\n",
	} {
		src := "---- MODULE B2 ----\n" + head + body
		doc, err := Export(context.Background(), modulegraph.Input{Path: "B2.tla", FileName: "B2", Text: []byte(src)}, resolve, "B2.cfg", []byte("INIT Init\nNEXT Next\nINVARIANT Inv\n"))
		require.NoError(t, err, name)
		assert.Equal(t, []string{"b", "a"}, doc.ValueOrder.Values, name)
	}
}
