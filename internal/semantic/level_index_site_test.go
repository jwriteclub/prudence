// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import "testing"

// An operator-argument level array read out of range, or a node without a
// location, stops at a named level site, not an unattributed "unknown"
// origin. Model-hunt E-6098155ded5f reached levelMin this way before
// OpDefNode.match reported its error during generation.
func TestLevelArrayIndexSites(t *testing.T) {
	n := &userOpDefNode{arity: 1}
	state := &levelState{maxLevels: []int{}, minMax: [][]int{{}}, conditions: [][][]bool{{}}}
	cases := []struct {
		site string
		read func(c *levelChecker) error
	}{
		{"level.precondition.min-max-level-index", func(c *levelChecker) error { _, e := c.levelMin(state, 0, 0); return e }},
		{"level.precondition.op-level-cond-index", func(c *levelChecker) error { _, e := c.levelCond(state, 0, 0, 0); return e }},
		{"level.precondition.max-level-index", func(c *levelChecker) error { _, e := c.levelMax(state, n, 0); return e }},
		{"level.precondition.location-node", func(c *levelChecker) error { _, e := c.levelTreeLocation(nil); return e }},
	}
	for _, tc := range cases {
		c := &levelChecker{}
		err := tc.read(c)
		if err != ErrPortIncomplete {
			t.Fatalf("%s: err %v", tc.site, err)
		}
		if got := c.incomplete.attribute(err); got != tc.site || !siteFormat.MatchString(got) {
			t.Fatalf("site %q, want %q", got, tc.site)
		}
	}
	c := &levelChecker{}
	if v, err := c.levelMin(&levelState{}, 3, 4); err != nil || v != 0 {
		t.Fatalf("absent minMax: %d %v", v, err)
	}
}
