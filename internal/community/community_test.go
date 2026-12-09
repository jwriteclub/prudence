// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package community

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookup(t *testing.T) {
	a := Lookup("SequencesExt")
	require.NotEmpty(t, a)
	assert.Contains(t, string(a), "MODULE SequencesExt")
	assert.Nil(t, Lookup("../SequencesExt"))
	assert.Nil(t, Lookup(""))
	assert.Nil(t, Lookup("Naturals"))
	a[0] ^= 1
	assert.NotEqual(t, a, Lookup("SequencesExt"), "a lookup returns a fresh copy")
}

func TestNames(t *testing.T) {
	names := Names()
	assert.Len(t, names, 35)
	for _, n := range []string{"BagsExt", "CSV", "Folds", "Functions", "Graphs", "IOUtils", "SequencesExt", "UndirectedGraphs"} {
		assert.Contains(t, names, n)
	}
	for _, n := range names {
		assert.NotNil(t, Lookup(n), n)
	}
}

// TestPinnedHashes checks every embedded module against the hash README.md records for the pinned release, so a
// local edit to the bundled text fails.
func TestPinnedHashes(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	pinned := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^([0-9a-f]{64})  (\w+)\.tla$`).FindAllStringSubmatch(string(readme), -1) {
		pinned[m[2]] = m[1]
	}
	names := Names()
	assert.Len(t, pinned, len(names))
	for _, n := range names {
		assert.Equal(t, pinned[n], fmt.Sprintf("%x", sha256.Sum256(Lookup(n))), n)
	}
}
