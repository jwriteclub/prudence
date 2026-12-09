// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package semantic

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

const lisInner = "---- MODULE Inner ----\nk == 1\nTHEOREM Thm == TRUE\n====\n"

// V(1)!:!I!Thm: FindingOpName finds the marker I in V's LET context, keeps
// curName and resolves I!Thm there (Generator.java:734-952). The exit
// applies the theorem to clones of its (no) formals, then wraps it in
// LAMBDA(p) applied to V's argument with subExprOf V (1719-1779,
// 2006-2081). The application, not the theorem, is the selected node, so
// the ASSUME/PROVE checks (1843-1895) do not apply.
func TestLetInstanceSelectorTheoremShape(t *testing.T) {
	g, m, err := esAnalyze(t, lisInner+"V(p) == LET I == INSTANCE Inner IN p\nASSUME V(1)!:!I!Thm = TRUE")
	require.NoError(t, err, "site %q", g.incomplete.site)
	require.NotNil(t, m)
	require.Empty(t, renderedDiagnostics(t, g))
	w, lambda := lcWrapper(t, m)
	root := lcDef(t, g, m, "V")
	require.Equal(t, root, w.subExpressionOf)
	lcParams(t, lambda, root.params[0])
	lcNumerals(t, w, "1")
	body, ok := lambda.body.(*opApplNode)
	require.True(t, ok, "LAMBDA body %T", lambda.body)
	thm, ok := body.operator.(*thmOrAssumpDefNode)
	require.True(t, ok, "operator %T", body.operator)
	require.Equal(t, "I!Thm", thm.name.text)
	require.Empty(t, body.operands)
}

// As a fact after V's parameter, the bare instance name reaches the
// FindingOpName exit's parameter cloning, which accepts only an OpDef or a
// ThmOrAssumpDef and throws INTERNAL_ERROR at the last selector
// (Generator.java:1719-1734).
func TestLetInstanceSelectorFactInternalError(t *testing.T) {
	g, _, err := esAnalyze(t, lisInner+"V(p) == LET I == INSTANCE Inner IN p\nTHEOREM TRUE BY V(1)!:!I")
	var abort *Abort
	require.True(t, errors.As(err, &abort), "err %v (site %q)", err, g.incomplete.site)
	require.Equal(t, []string{"7:24-7:24 Internal Error: Found unexpected node kind after FindingOpName"}, renderedDiagnostics(t, g))
}

// Without parameters or substitution prefixes the same fact is the marker
// itself (Generator.java:1946-1948), which stays incomplete; in an
// expression the instance name is incomplete (944-952).
func TestLetInstanceSelectorInstanceName(t *testing.T) {
	g, _, err := esAnalyze(t, lisInner+"V == LET I == INSTANCE Inner IN 1\nTHEOREM TRUE BY V!:!I")
	require.Equal(t, ErrPortIncomplete, err)
	require.Equal(t, "generator.construct.let-instance-fact", g.incomplete.site)

	g, m, err := esAnalyze(t, lisInner+"V(p) == LET I == INSTANCE Inner IN p\nW == V(1)!:!I")
	require.NoError(t, err, "site %q", g.incomplete.site)
	require.NotNil(t, m)
	require.Equal(t, []string{"7:13-7:13 Operator name I is incomplete."}, renderedDiagnostics(t, g))
}
