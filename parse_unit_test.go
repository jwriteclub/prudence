// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

package prudence

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A lexical or syntax error in a module MonolithSpecExtractor took from the
// root text carries Diagnostic.Unit: SANY parses the extracted text as its
// own file, prints the parser's position counted in that text, then "In
// module N" with the name the module was extracted under
// (ParseUnit.java:338-345). Each expectation is SANY v1.8.0's printed
// position for the same source.
func TestDiagnosticUnitParseErrors(t *testing.T) {
	for _, c := range []struct {
		name, path, text string
		code             string
		phase            AnalysisLevel
		unit             DiagnosticUnit
		message          string // a prefix of the message
		rootLine         int    // zero-based root line of Span.Start
	}{
		{
			// sany-conformance U-80476a74a4e6: Etl2's extracted text ends at
			// the first "====" line, inside it, so the parser meets EOF.
			// SANY: Encountered "<EOF>" at line 4, column 5; In module Etl2.
			name: "second-level extraction at end of text",
			path: "ExtTwoLevelInner.tla",
			text: "---- MODULE ExtTwoLevelInner ----\nEXTENDS Etl1\n---- MODULE X ----\nEXTENDS EtlInn\n====\n====\n" +
				"(*@FILE Etl1*)\n---- MODULE Etl1 ----\nEXTENDS Etl2\n====\n" +
				"(*@FILE Etl2*)\n---- MODULE Etl2 ----\n---- MODULE EtlInn ----\nA == 1\n====\n====\n",
			code: CodeSyntax, phase: LevelSyntax,
			unit:     DiagnosticUnit{Module: "Etl2", Line: 4, Column: 5},
			message:  "***Parse Error***\nWas expecting \"==== or more Module body\"\nEncountered \"<EOF>\" at line 4, column 5",
			rootLine: 15,
		},
		{
			// SANY: Encountered "==" at line 3, column 6; In module B.
			name: "syntax error in a module extracted for an extracted module",
			path: "R2.tla",
			text: "---- MODULE R2 ----\nEXTENDS A\n====\n---- MODULE A ----\nEXTENDS B\n====\n---- MODULE B ----\n\nX == == 1\n====\n",
			code: CodeSyntax, phase: LevelSyntax,
			unit:     DiagnosticUnit{Module: "B", Line: 3, Column: 6},
			message:  "***Parse Error***\nWas expecting \"Expression or Instance\"\nEncountered \"==\" at line 3, column 6",
			rootLine: 8,
		},
		{
			// SANY: Encountered ")" at line 3, column 17; the column counts
			// UTF-16 units and tab stops.
			name: "syntax error column after a supplementary scalar and a tab",
			path: "R5.tla",
			text: "---- MODULE R5 ----\nEXTENDS A\n====\n---- MODULE A ----\nX == 1\nY == (* \U0001F600 *)\t)\n====\n",
			code: CodeSyntax, phase: LevelSyntax,
			unit:     DiagnosticUnit{Module: "A", Line: 3, Column: 17},
			message:  "***Parse Error***\nWas expecting \"Expression or Instance\"\nEncountered \")\" at line 3, column 17",
			rootLine: 5,
		},
		{
			// SANY: Lexical error at line 3, column 13; In module A.
			name: "lexical error in an extracted module",
			path: "R1.tla",
			text: "---- MODULE R1 ----\nEXTENDS A\n====\n---- MODULE A ----\n\nX ==\t\"abc\n====\n",
			code: CodeLexical, phase: LevelLexical,
			unit:     DiagnosticUnit{Module: "A", Line: 3, Column: 13},
			message:  "Lexical error at line 3, column 13.",
			rootLine: 5,
		},
		{
			// SANY: Lexical error at line 3, column 9.
			name: "lexical error at a supplementary scalar after a tab",
			path: "R4.tla",
			text: "---- MODULE R4 ----\nEXTENDS A\n====\n---- MODULE A ----\n\n  \t\U0001F600 == 1\n====\n",
			code: CodeLexical, phase: LevelLexical,
			unit:     DiagnosticUnit{Module: "A", Line: 3, Column: 9},
			message:  "Lexical error at line 3, column 9.",
			rootLine: 5,
		},
		{
			// SANY: Lexical {error: EOF reached, possibly open comment
			// starting around line 2. The extracted text ends inside the
			// comment; SANY prints only the comment's line, and the column is
			// the comment's start.
			name: "EOF inside a comment the extracted text cuts",
			path: "R6.tla",
			text: "---- MODULE R6 ----\nEXTENDS A\n====\n---- MODULE A ----\nX == 1 (* open\n====\n*)\n====\n",
			code: CodeLexical, phase: LevelLexical,
			unit:     DiagnosticUnit{Module: "A", Line: 2, Column: 8},
			message:  "Lexical {error: EOF reached, possibly open comment starting around line 2",
			rootLine: 4,
		},
		{
			// SANY's rejection has no position of its own; it prints the
			// step's location: line 6, col 1 to line 6, col 5 of module A.
			name: "rejection citing a location at the start of a line",
			path: "R7.tla",
			text: "---- MODULE R7 ----\nEXTENDS A\n====\n---- MODULE A ----\nTHEOREM T == TRUE\n<1>1. TRUE\n<1>2. QED\n  <2>1. TRUE OBVIOUS\n<1>3. TRUE\n====\n",
			code: CodeSyntax, phase: LevelSyntax,
			unit:     DiagnosticUnit{Module: "A", Line: 6, Column: 1},
			message:  "***Parse Error***\nWas expecting \"Step number\"\nline 6, col 1 to line 6, col 5 of module A: step's number has bad level.",
			rootLine: 3,
		},
		{
			// SANY: declared symbol with arguments before \in at line 3, col
			// 14 to line 3, col 18 of module A.
			name: "rejection citing a location inside its text",
			path: "R8.tla",
			text: "---- MODULE R8 ----\nEXTENDS A\n====\n---- MODULE A ----\nTHEOREM T ==\n  ASSUME NEW Op(_) \\in BOOLEAN PROVE TRUE\n====\n",
			code: CodeSyntax, phase: LevelSyntax,
			unit:     DiagnosticUnit{Module: "A", Line: 3, Column: 14},
			message:  "***Parse Error***\ndeclared symbol with arguments before \\in at line 3, col 14 to line 3, col 18 of module A\n",
			rootLine: 3,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := checkText(t, "", c.path, c.text, noModules)
			require.Equal(t, CompletionComplete, r.Completion, "%+v", r.Diagnostics)
			require.False(t, r.Aborted)
			var errs []Diagnostic
			for _, d := range r.Diagnostics {
				if d.Severity == SeverityError {
					errs = append(errs, d)
				}
			}
			require.Len(t, errs, 1, "%+v", r.Diagnostics)
			d := errs[0]
			require.Equal(t, c.code, d.Code)
			require.Equal(t, c.phase, d.Phase)
			require.Equal(t, c.path, d.Path)
			require.True(t, strings.HasPrefix(d.Message, c.message), "%q", d.Message)
			require.NotNil(t, d.Unit)
			require.Equal(t, c.unit, *d.Unit)
			require.Equal(t, c.rootLine, d.Span.Start.Line)
			for _, other := range r.Diagnostics {
				if other.Severity != SeverityError {
					require.Nil(t, other.Unit, "%+v", other)
				}
			}
		})
	}
}

// A parse error in the root's own text, here inside the nested module that
// would later be extracted, stops Check at the root's parse: SANY reports it
// in the root's numbering, "In module R3", and Unit stays nil. So does a
// parse error in a resolver's source.
func TestDiagnosticUnitParseErrorsNilOutsideExtractedUnits(t *testing.T) {
	r := checkText(t, "", "R3.tla", "---- MODULE R3 ----\nEXTENDS A\n---- MODULE A ----\nX == == 1\n====\n====\n", noModules)
	require.Equal(t, CompletionComplete, r.Completion)
	require.Len(t, r.Diagnostics, 1)
	require.Equal(t, CodeSyntax, r.Diagnostics[0].Code)
	require.Contains(t, r.Diagnostics[0].Message, "Encountered \"==\" at line 4, column 6")
	require.Nil(t, r.Diagnostics[0].Unit)

	resolve := func(_ context.Context, name string) (Source, error) {
		if name == "A" {
			return Source{Path: "lib/A.tla", Text: []byte("---- MODULE A ----\nX == == 1\n====\n"), Origin: OriginWorkspace}, nil
		}
		return Source{}, ErrModuleNotFound
	}
	r = checkText(t, "", "R.tla", "---- MODULE R ----\nEXTENDS A\n====\n---- MODULE A ----\nX == 1\n====\n", resolve)
	require.Equal(t, CompletionComplete, r.Completion)
	require.Len(t, r.Diagnostics, 1)
	require.Equal(t, "lib/A.tla", r.Diagnostics[0].Path)
	require.Contains(t, r.Diagnostics[0].Message, "Encountered \"==\" at line 2, column 6")
	require.Nil(t, r.Diagnostics[0].Unit)
}
