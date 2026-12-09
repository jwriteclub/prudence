// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"testing"
)

// Inner modules that are not in scope where they are named. An inner module
// enters its parent's symbol table only after generateModule returns
// (Generator.java:2238-2251), and a later INSTANCE of it keeps the module
// analyzer from loading a file of that name, so neither lookup finds it:
// processModuleDefinition records "Module %s does not have a context." and
// returns nullODN without popping its parameter context
// (Generator.java:4802-4812), and processExtendsList throws "Could not find
// module %s" (Generator.java:2341-2352). The first two cases are recorded
// model-hunt cases; the rest are variants whose expected errors were taken
// from the SANY v1.8.0 jar.

type innerContextError struct {
	code           string
	l1, c1, l2, c2 int
	message        string
}

func TestInnerModuleWithoutContext(t *testing.T) {
	cases := []struct {
		name, root string
		want       []innerContextError
	}{
		{
			// model-hunt E-3c90c1b83ace
			name: "E-3c90c1b83ace LET instance before declaration",
			root: "---- MODULE Root ----\nX == LET Z == INSTANCE C IN TRUE\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n",
			want: []innerContextError{{"semantic/4003", 2, 24, 2, 24, "Module C does not have a context."}},
		},
		{
			// model-hunt E-64f3fd08d44d
			name: "E-64f3fd08d44d EXTENDS an inner module of a peer",
			root: "---- MODULE Root ----\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS C, P\n====\n====\n",
			want: []innerContextError{{"semantic/4003", 7, 9, 7, 9, "Could not find module C"}},
		},
		{
			// The leaked parameter context keeps b and then a in scope:
			// W == a is accepted.
			name: "leaked parameter context",
			root: "---- MODULE Root ----\nX(a) == LET Z(b) == INSTANCE C IN b\nW == a\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n",
			want: []innerContextError{{"semantic/4003", 2, 30, 2, 30, "Module C does not have a context."}},
		},
		{
			// A LET definition after the failed one joins the leaked context.
			name: "LET definition after the failed instance",
			root: "---- MODULE Root ----\nX(a) == LET Z(b) == INSTANCE C\n            W == b\n        IN W\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n",
			want: []innerContextError{{"semantic/4003", 2, 30, 2, 30, "Module C does not have a context."}},
		},
		{
			// Generation continues after each nullODN return.
			name: "two failed instances and a later error",
			root: "---- MODULE Root ----\nX == LET Z == INSTANCE C IN TRUE\nV == LET Q == INSTANCE C IN TRUE\n---- MODULE C ----\n====\nY == INSTANCE C\nU == undefinedThing\n====\n",
			want: []innerContextError{
				{"semantic/4003", 2, 24, 2, 24, "Module C does not have a context."},
				{"semantic/4003", 3, 24, 3, 24, "Module C does not have a context."},
				{"semantic/4200", 7, 6, 7, 19, "Unknown operator: `undefinedThing'."},
			},
		},
		{
			// Inside inner module M the leak puts W2 outside M's context,
			// so the outer instance of M does not see it.
			name: "leak hides later definitions from an instancer",
			root: "---- MODULE Root ----\n---- MODULE M ----\nX(a) == LET Z(b) == INSTANCE D IN b\nW2 == a\n---- MODULE D ----\n====\nY == INSTANCE D\n====\nI == INSTANCE M\nT == I!W2\n====\n",
			want: []innerContextError{
				{"semantic/4003", 3, 30, 3, 30, "Module D does not have a context."},
				{"semantic/4200", 10, 6, 10, 9, "Unknown operator: `I!W2'."},
			},
		},
		{
			// Without parameters nothing leaks and W2 stays visible.
			name: "no parameters no leak",
			root: "---- MODULE Root ----\n---- MODULE M ----\nX == LET Z == INSTANCE D IN TRUE\nW2 == 1\n---- MODULE D ----\n====\nY == INSTANCE D\n====\nI == INSTANCE M\nT == I!W2\n====\n",
			want: []innerContextError{{"semantic/4003", 3, 24, 3, 24, "Module D does not have a context."}},
		},
		{
			// A proof DEFINE step keeps the returned nullODN as its
			// definition (Generator.java:5976, 5992).
			name: "proof DEFINE step",
			root: "---- MODULE Root ----\nTHEOREM TRUE\n<1>1. DEFINE Z == INSTANCE C\n<1>2. QED\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n",
			want: []innerContextError{{"semantic/4003", 3, 28, 3, 28, "Module C does not have a context."}},
		},
		{
			// The abort follows the errors already recorded.
			name: "EXTENDS abort after an earlier error",
			root: "---- MODULE Root ----\nX == undefinedThing\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS C, P\n====\n====\n",
			want: []innerContextError{
				{"semantic/4200", 2, 6, 2, 19, "Unknown operator: `undefinedThing'."},
				{"semantic/4003", 8, 9, 8, 9, "Could not find module C"},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := letCheck(t, map[string]string{"Root.tla": c.root}, nil)
			if r.Level != LevelSemantic || len(r.Diagnostics) != len(c.want) {
				t.Fatalf("level %v: %+v", r.Level, r.Diagnostics)
			}
			for i, w := range c.want {
				sanyAt(t, r.Diagnostics[i], w.code, LevelSemantic, "Root.tla", w.l1, w.c1, w.l2, w.c2, w.message)
			}
		})
	}
}

// When the peer is extended first, its context brings module C into scope
// (Context.mergeExtendContext), and SANY accepts the spec.
func TestInnerModuleExtendedThroughPeer(t *testing.T) {
	root := "---- MODULE Root ----\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS P, C\n====\n====\n"
	r, err := Check(context.Background(), Request{Path: "Root.tla", Origin: OriginWorkspace, Text: []byte(root), Resolve: letCaseResolver(nil)})
	if err != nil || r.Completion != CompletionComplete || len(r.Diagnostics) != 0 {
		t.Fatalf("%v %+v", err, r)
	}
}
