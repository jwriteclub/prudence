// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// Result.Aborted reports a semantic error that SANY throws (Generator's
// `throw errors.addMessage`), after which SANY prints "Fatal errors in
// semantic processing" and -error-codes exits 255. The sources are the
// sany-conformance model-hunt cases named in each subtest; the expected
// records and exit statuses are SANY v1.8.0's.
func TestResultAborted(t *testing.T) {
	m := "---- MODULE M ----\nTHEOREM T == TRUE\n====\n"
	library := func(_ context.Context, name string) (Source, error) {
		if name == "M" {
			return Source{Path: "M.tla", Text: []byte(m), Origin: OriginWorkspace}, nil
		}
		return Source{}, ErrModuleNotFound
	}
	for _, c := range []struct {
		name, path, text string
		resolve          Resolver
		aborted          bool
		message          string // the last error SANY prints; empty for none
	}{
		{
			// E-5ff90b9a8b1b: thrown, exit 255.
			name:    "unexpected node kind after FindingOpName",
			path:    "Root.tla",
			text:    "---- MODULE Root ----\nOp(x) == LET I == INSTANCE M IN x\nTHEOREM TRUE BY Op(1)!:!I\n====\n",
			resolve: library, aborted: true,
			message: "Internal Error: Found unexpected node kind after FindingOpName",
		},
		{
			// E-64f3fd08d44d: thrown, exit 255.
			name:    "could not find module",
			path:    "A.tla",
			text:    "---- MODULE A ----\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS C, P\n====\n====\n",
			resolve: noModules, aborted: true,
			message: "Could not find module C",
		},
		{
			// E-3c90c1b83ace: also semantic/4003, but recorded, exit 4.
			name:    "module without a context is recorded",
			path:    "A.tla",
			text:    "---- MODULE A ----\nX == LET Z == INSTANCE C IN TRUE\n---- MODULE C ----\n====\nY == INSTANCE C\n====\n",
			resolve: noModules, aborted: false,
			message: "Module C does not have a context.",
		},
		{
			name:    "plain semantic error",
			path:    "P.tla",
			text:    "---- MODULE P ----\nX == y\n====\n",
			resolve: noModules, aborted: false,
			message: "Unknown operator: `y'.",
		},
		{
			name:    "accepted module",
			path:    "Ok.tla",
			text:    "---- MODULE Ok ----\nEXTENDS M\nX == 1\n====\n",
			resolve: library, aborted: false,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := checkText(t, "", c.path, c.text, c.resolve)
			require.Equal(t, CompletionComplete, r.Completion, "%+v", r.Diagnostics)
			require.Equal(t, c.aborted, r.Aborted)
			var errs []Diagnostic
			for _, d := range r.Diagnostics {
				if d.Severity == SeverityError {
					errs = append(errs, d)
				}
			}
			if c.message == "" {
				require.Empty(t, errs)
				return
			}
			require.NotEmpty(t, errs)
			last := errs[len(errs)-1]
			require.Equal(t, c.message, last.Message)
			require.Equal(t, LevelSemantic, last.Phase)
		})
	}
}

// Aborted stays false when the result is not a semantic verdict: a syntax
// error, a syntax-only request and an incomplete check.
func TestResultAbortedFalseWithoutSemanticVerdict(t *testing.T) {
	thrown := "---- MODULE A ----\n---- MODULE P ----\n---- MODULE C ----\n====\n====\n---- MODULE L ----\nEXTENDS C, P\n====\n====\n"

	r := checkText(t, LevelSyntax, "A.tla", thrown, noModules)
	require.Equal(t, CompletionComplete, r.Completion)
	require.False(t, r.Aborted)

	r = checkText(t, "", "S.tla", "---- MODULE S ----\nX == == 1\n====\n", noModules)
	require.Equal(t, CompletionComplete, r.Completion)
	require.NotEmpty(t, r.Diagnostics)
	require.False(t, r.Aborted)

	r, err := Check(context.Background(), Request{Path: "A.tla", Text: []byte(thrown), Resolve: noModules, Options: Options{MaxAcquisitionVisits: 1}})
	require.NoError(t, err)
	require.Equal(t, CompletionIncomplete, r.Completion)
	require.False(t, r.Aborted)
}
