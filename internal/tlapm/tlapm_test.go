// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package tlapm

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwriteclub/prudence/internal/community"
	"github.com/jwriteclub/prudence/internal/standard"
)

func TestLookup(t *testing.T) {
	a := Lookup("TLAPS")
	require.NotEmpty(t, a)
	assert.Contains(t, string(a), "MODULE TLAPS")
	assert.Nil(t, Lookup("../TLAPS"))
	assert.Nil(t, Lookup(""))
	a[0] ^= 1
	assert.NotEqual(t, a, Lookup("TLAPS"), "a lookup returns a fresh copy")
}

// No bundled module has the name of a standard or CommunityModules module. tlapm's library carries copies of the
// standard FiniteSets, Bags and RealTime; they must not come back with an update.
func TestNames(t *testing.T) {
	names := Names()
	assert.Equal(t, []string{"FiniteSetTheorems", "NaturalsInduction", "SequenceTheorems", "TLAPS", "WellFoundedInduction"}, names)
	for _, n := range names {
		assert.Nil(t, standard.Lookup(n), n)
		assert.Nil(t, community.Lookup(n), n)
	}
}

// TestPinnedHashes checks every embedded module against the hash README.md records for the pinned revision, so a
// local edit to the bundled text fails.
func TestPinnedHashes(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	assert.Contains(t, string(readme), Revision)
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

// NOTICE names the bundled revision, and the license file is tlapm's LICENSE byte for byte.
func TestNotice(t *testing.T) {
	root := filepath.Join("..", "..")
	notice, err := os.ReadFile(filepath.Join(root, "NOTICE"))
	require.NoError(t, err)
	for _, s := range []string{"internal/tlapm", Revision, "licenses/tlapm.txt", "Copyright (c) 2008 INRIA and Microsoft Corporation", "Copyright (c) 2023 Linux Foundation"} {
		assert.Contains(t, string(notice), s)
	}
	license, err := os.ReadFile(filepath.Join(root, "licenses", "tlapm.txt"))
	require.NoError(t, err)
	assert.Equal(t, "a6e4dd639b035596eed1764b6f6f33a610f1d449f5cb632138b9fde65d5e8826", fmt.Sprintf("%x", sha256.Sum256(license)))
}
