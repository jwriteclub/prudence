// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package community

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOverridesFindReleaseDefinitions checks that every override names a definition of the bundled release and that
// its text is one line defining that operator.
func TestOverridesFindReleaseDefinitions(t *testing.T) {
	for _, o := range Overrides {
		def := releaseDefinition(o.Module, o.Name)
		require.NotNil(t, def, "%s!%s", o.Module, o.Name)
		assert.True(t, bytes.HasPrefix(def, []byte(o.Name)), "%s!%s", o.Module, o.Name)
		assert.NotContains(t, o.Text, "\n", "%s!%s", o.Module, o.Name)
		assert.True(t, strings.HasPrefix(o.Text, o.Name+"("), "%s!%s", o.Module, o.Name)
	}
}

// TestApplyKeepsLines checks that applying the overrides to the release modules keeps every line count and replaces
// exactly the overridden definitions, and that the embedded release stays as it was.
func TestApplyKeepsLines(t *testing.T) {
	for _, m := range []string{"Graphs", "UndirectedGraphs"} {
		before := Lookup(m)
		out, applied := Apply(m, before)
		var want []string
		for _, o := range Overrides {
			if o.Module == m {
				want = append(want, m+"!"+o.Name)
				assert.Contains(t, string(out), "\n"+o.Text+"\r\n", o.Name)
			}
		}
		assert.ElementsMatch(t, want, applied, m)
		assert.Equal(t, bytes.Count(before, []byte("\n")), bytes.Count(out, []byte("\n")), m)
		assert.Equal(t, before, Lookup(m), "the release text is unchanged")
		assert.NotContains(t, string(out), "Path(G) : (p[1] = m)", m)
	}
}

// TestApplyOnlyToTheReleaseText checks that a definition that differs from the release travels as written, that a
// module of another name is untouched, and that a copy with the release definitions gets the overrides.
func TestApplyOnlyToTheReleaseText(t *testing.T) {
	text := Lookup("Graphs")
	changed := bytes.Replace(text, []byte("\\E p \\in Path(G) : (p[1] = m)"), []byte("\\E p \\in SimplePath(G) : (p[1] = m)"), 1)
	require.NotEqual(t, text, changed)
	_, applied := Apply("Graphs", changed)
	assert.ElementsMatch(t, []string{"Graphs!SimplePath", "Graphs!IsStronglyConnected"}, applied)

	same, none := Apply("Relation", text)
	assert.Nil(t, none)
	assert.Equal(t, text, same)

	_, copied := Apply("Graphs", append([]byte(nil), text...))
	assert.Len(t, copied, 3)

	lf := bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
	_, lfApplied := Apply("Graphs", lf)
	assert.Len(t, lfApplied, 3, "a copy with LF line ends gets the overrides")

	mixed := bytes.Replace(text, releaseDefinition("Graphs", "SimplePath"), bytes.ReplaceAll(releaseDefinition("Graphs", "SimplePath"), []byte("\r\n"), []byte("\n")), 1)
	_, mixedApplied := Apply("Graphs", mixed)
	assert.Len(t, mixedApplied, 3, "a definition with other line ends than the rest of the file matches")

	def := releaseDefinition("Graphs", "SimplePath")
	quoted := bytes.Replace(text, def, append(append(append([]byte("(*\r\n"), def...), []byte("\r\n*)\r\n")...), bytes.Replace(def, []byte("i = j }"), []byte("i = j /\\ TRUE }"), 1)...), 1)
	_, quotedApplied := Apply("Graphs", quoted)
	assert.NotContains(t, quotedApplied, "Graphs!SimplePath", "a release definition quoted in a comment is not the definition")

	twice := append(append([]byte(nil), text...), text...)
	_, dup := Apply("Graphs", twice)
	assert.Empty(t, dup, "a definition found twice is left as written")
}
