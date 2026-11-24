// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package modulegraph

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An index lookup extracts exactly what a scan from byte 0 extracts: the first
// header line for the name through its first ==== line, with the same view.
func TestMonolithIndexMatchesScan(t *testing.T) {
	roots := []string{
		"before\r\n---- MODULE Wanted ----\rA == \t\"λ😀\"\n==== trailing\r---- MODULE Wanted ----\nB == 1\n====",
		"---- MODULE Root ----\nEXTENDS A\n====\n---- MODULE A ----\nEXTENDS B\n====\n----MODULE B-----\nX == 1\n====\n",
		"---- MODULE Root ----\n(* ---- MODULE A ---- *)\n---- MODULE A ----\nY == 2\n",
		"---- MODULE Root ----\n------ \tMODULE\t A \t--------\nZ == 3\n====\n---- MODULE AB ----\n====\n",
		"---- MODULE Root ----\n---- MODULE A\xc2\x85 ----\n---- MODULE A ----\n\xff\xfe == 1\n==== x\xe2\x80\xa8\n====\n",
		"---- MODULE Root ----\n--- MODULE A ----\n---- MODULE A --\n---- MODULEA ----\n---- MODULE  A  ---\nW == 4\n====",
		"",
	}
	for _, src := range roots {
		root := Input{Path: "root.tla", Text: []byte(src)}
		x, err := IndexMonolith(context.Background(), root, 1<<22)
		require.NoError(t, err, "%q", src)
		for _, name := range []string{"Wanted", "Root", "A", "B", "AB", "Missing", "A-B", ""} {
			budget := 1 << 20
			want, wantFound, wantErr := ExtractMonolith(context.Background(), root, name, &budget)
			got, found, err := x.Extract(context.Background(), name)
			assert.Equal(t, wantErr, err, "%q in %q", name, src)
			assert.Equal(t, wantFound, found, "%q in %q", name, src)
			assert.Equal(t, want, got, "%q in %q", name, src)
		}
	}
}

// The index reads the root's file once: lookups, including ones for names it
// does not hold, cost only the extracted module's lines.
func TestMonolithIndexScansOnce(t *testing.T) {
	src := "---- MODULE Root ----\n====\n---- MODULE A ----\nX == 1\n====\n"
	root := Input{Path: "root.tla", Text: []byte(src)}
	x, err := IndexMonolith(context.Background(), root, 2*len(src))
	require.NoError(t, err)
	for range 1000 {
		_, found, err := x.Extract(context.Background(), "Missing")
		require.NoError(t, err)
		assert.False(t, found)
	}
	_, found, err := x.Extract(context.Background(), "A")
	require.NoError(t, err)
	assert.True(t, found)
	_, err = IndexMonolith(context.Background(), root, len(src)-1)
	assert.ErrorIs(t, err, ErrIncomplete)
}
