// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TLC 2026.11.15 (tlaplus 417491ec7) gives SUBSET and UNION precedence 8-8 and
// DOMAIN 9-9, the ranges in the TLA+ Summary. SUBSET and UNION therefore
// conflict with \cup, \cap and \ (8-8), and DOMAIN with .. and ... (9-9). The
// messages are that SANY's, run on each definition alone (2026-11-24).
func TestOperatorPrecedenceTLC20261115(t *testing.T) {
	cases := []struct {
		expr, conflict string // conflict is empty when SANY parses the expression
	}{
		{`SUBSET {0, 1} \cup SUBSET {2}`, "Precedence conflict between ops SUBSET in block line 2, col 6 to line 2, col 11 of module Q and \\union."},
		{`UNION {{1}} \ {2}`, "Precedence conflict between ops UNION in block line 2, col 6 to line 2, col 10 of module Q and \\."},
		{`DOMAIN [x \in {1} |-> x] .. 3`, "Precedence conflict between ops DOMAIN in block line 2, col 6 to line 2, col 11 of module Q and ..."},
		{`DOMAIN <<1>> ... 2`, "Precedence conflict between ops DOMAIN in block line 2, col 6 to line 2, col 11 of module Q and ...."},
		{`SUBSET 1..3`, ""},
		{`SUBSET {1} \X {2}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			src := []byte("---- MODULE Q ----\nA == " + tc.expr + "\n====\n")
			res, err := Parse(context.Background(), "Q.tla", src, Options{})
			require.NoError(t, err)
			var syntax []string
			for _, d := range res.Diagnostics {
				if d.Severity == SeverityError {
					syntax = append(syntax, d.Code+": "+d.Message)
				}
			}
			if tc.conflict == "" {
				require.Empty(t, syntax)
				return
			}
			require.Len(t, syntax, 1)
			require.True(t, strings.Contains(syntax[0], tc.conflict), "got %q", syntax[0])
		})
	}
}
