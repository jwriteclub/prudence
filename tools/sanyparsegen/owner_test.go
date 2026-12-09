// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package sanyparsegen

import (
	"strings"
	"testing"
)

func TestSourcePinBeforeDiscovery(t *testing.T) {
	_, err := Generate("missing-jigo", []byte("not the pinned grammar"), OwnerRuntime)
	if err == nil || err.Error() != "SANY grammar source drift" {
		t.Fatalf("got %v", err)
	}
}

func TestReviewedFrameAndCallbackIdentity(t *testing.T) {
	var schema frameSchema
	if err := strict(schemaData, &schema); err != nil {
		t.Fatal(err)
	}
	if len(schema.Productions) != 89 {
		t.Fatalf("%d frames", len(schema.Productions))
	}
	first := schema.Productions[0]
	if first.Production.Name != "PrefixOpToken" || first.Declarations.Occurrence != 0 {
		t.Fatalf("unexpected initial frame %+v", first)
	}
	want := "sanyPrefixOpTokenDecl_" + first.Declarations.SHA256[:8]
	item := refBinding{Region: first.Declarations, Callback: want}
	if err := validateBinding(nil, first.Production, item, javaRegion{Role: "declarations", Production: "PrefixOpToken"}); err != nil {
		t.Fatal(err)
	}
	item.Callback = want + "_2"
	if err := validateBinding(nil, first.Production, item, javaRegion{Role: "declarations", Production: "PrefixOpToken"}); err == nil || !strings.Contains(err.Error(), "invalid declarations") {
		t.Fatalf("changed callback: %v", err)
	}
}

func TestCallbackNameIgnoresPosition(t *testing.T) {
	ref := regionRef{Role: "action", Production: "ExtendableExpr", SHA256: strings.Repeat("ab", 32)}
	if got := callbackName(ref); got != "sanyExtendableExprAction_abababab" {
		t.Fatalf("got %s", got)
	}
	ref.Occurrence = 2
	if got := callbackName(ref); got != "sanyExtendableExprAction_abababab_3" {
		t.Fatalf("occurrence: got %s", got)
	}
}
