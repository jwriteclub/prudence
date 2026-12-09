// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	"strings"
	"testing"
)

func TestResolvedProjectionRejectsLossyLabelAndInstanceNames(t *testing.T) {
	pool := newNamePool()
	lossy := pool.internUnits([]uint16{0xd800})
	replacement := pool.intern("\ufffd")
	if lossy == replacement || lossy.text != replacement.text || lossy.displayExact || !replacement.displayExact {
		t.Fatal("test requires distinct UTF-16 names with the same displayed text")
	}
	for _, c := range []struct {
		kind string
		node func(*name) levelNode
	}{
		{"label", func(n *name) levelNode { return &labelNode{name: n, labels: newLabelSet(pool)} }},
		{"instance", func(n *name) levelNode { return &instanceNode{name: n} }},
	} {
		t.Run(c.kind, func(t *testing.T) {
			projector := &resolvedProjector{checker: &levelChecker{}, seen: make(map[levelNode]bool)}
			if _, err := projector.project(c.node(lossy)); err == nil || !strings.Contains(err.Error(), "unrepresentable UTF-16 "+c.kind+" name") {
				t.Fatalf("lossy name must fail explicitly, got %v", err)
			}
			value, err := projector.project(c.node(replacement))
			if err != nil || value.Kind != c.kind || value.Name != replacement.text {
				t.Fatalf("valid replacement character must remain representable: %#v, %v", value, err)
			}
		})
	}
	projector := &resolvedProjector{checker: &levelChecker{}, seen: make(map[levelNode]bool)}
	value, err := projector.project(&instanceNode{})
	if err != nil || value.Kind != "instance" || value.Name != "" {
		t.Fatalf("unnamed instance must remain valid: %#v, %v", value, err)
	}
}
