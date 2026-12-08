<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Regenerating the SANY parser and lexer

The tools consume the pinned SANY grammar from TLA+ revision
`5073dc59fc5b1e90558b178f034f910a0d1aab2d` (v1.8.0). Its SHA-256 is
`5d283fb6b1f4b94e52ae5e291dbb923c2b52dd67accdad4aa00343607140040a`.
Set `GRAMMAR` to that file and `JIGO` to an executable of Jigo
(`github.com/jwriteclub/jigo`), the JavaCC grammar generator for Go. It must
be a Jigo build with `--header-file` support that puts a blank line between
its generated-code marker and the package clause. Older builds wrote their own
copyright lines into every generated file and reject the flag, or omit that
blank line, so their output fails the checks below.
The following commands run from the Prudence checkout.

```sh
go run ./cmd/sanyparsegen -jigo "$JIGO" -check "$GRAMMAR" internal/generated/sanyparser/parser.go
"$JIGO" generate-lexer --bindings-file=tools/sanyparsegen/lexical.json \
    --runtime-import-prefix=github.com/jwriteclub/prudence/internal \
    --header-file=tools/sanyparsegen/tables_header.go.txt "$GRAMMAR" "$TMPDIR/tables.go"
cmp "$TMPDIR/tables.go" internal/generated/sany/tables.go
```

Jigo writes no copyright or licence lines of its own. The notice at the top
of each generated file comes from a header file passed with `--header-file`,
whose `//` comment lines Jigo writes above its `Code generated` line.
`tables_header.go.txt` is the header of `internal/generated/sany/tables.go`.
`parser_header.go.txt` is the header of
`internal/generated/sanyparser/parser.go`: the copyright lines and the
`tla+.jj` derivation notice that the hand-written files beside it carry.
`sanyparsegen` embeds it and passes
it to Jigo on every run, so it is not a command-line option. Change a header
file and regenerate to change a generated file's notice. Both files are
generator inputs whose bytes are copied verbatim into the generated files.

For lexer generation, `lexical.json` records one token-manager declaration,
two increment actions and one decrement action. Their exact physical source
digests identify the translated callbacks in `internal/internal/sanylex`.

The composer runs `java-regions` on a private snapshot of the grammar. It
compares digests, frame signatures, declarations, callback names and
source-derived simple assignment targets against the schema and the five
contributions. Each frame and region must have one owner.

The schema and contributions name a region by content, not position: its role,
its production, the SHA-256 of its exact source bytes, and `occurrence`, its
index among regions with the same role, production and digest in source order
(omitted when zero). The composer takes spans from the reader on every run and
passes them to Jigo. A region's callback must be named
`sany<Production><Role>_<first 8 hex digits of the digest>`, with `_<n>` added
for the nth identical region, where Role is `Decl`, `Action`, `Pred` or
`Assign`. A grammar edit that only moves Java therefore changes nothing here
except the generated parser; a region whose Java changed gets a new digest, so
its binding and callback must be reviewed and renamed. The review of
the `STATIC=false` class and exact lexical digest multiplicities are included
in the envelope given to `generate-bound-recognizer-experimental`.
Omit `-check` to write the parser after successful generation.
`-runtime-import-prefix github.com/jwriteclub/jigo` produces the copy of the
parser kept in Jigo's `generated/sanyparser`, which imports Jigo's own runtime
packages.

For the source-derived integration tests, provide the real grammar and generator.

```sh
SANY_GRAMMAR="$GRAMMAR" JIGO="$JIGO" go test -tags sany_tooling_integration ./tools/sanyparsegen
```

`cmd/sanytrace` reads checked-in tables through the SANY manager. To exercise
the current reader independently, build a second copy of the command with a
Go overlay containing freshly generated tables. Each manager starts with
fresh translated comment state. Batch mode continues after a lexical error.
Single-input mode emits the JSON record, then reports the error on stderr
and returns a nonzero exit status.

```sh
go build -o "$TMPDIR/sanytrace" ./cmd/sanytrace
python3 -I tools/sanyparsegen/build-reader-trace.py --jigo "$JIGO" "$GRAMMAR" "$TMPDIR/sanytrace-reader"
"$TMPDIR/sanytrace" --state=SPEC manifest.txt
"$TMPDIR/sanytrace-reader" --single --state=SPEC input.tla
```

`generate-token-kinds.py --check TLAplusParserConstants.java internal/generated/sanyparser`
checks all 281 named token constants and 49 aliases against the pinned Java
source. Jigo’s fixture wrapper requests the additional historical test file.

The schema, bindings, token aliases and pinned grammar are derived from TLA+
under the MIT license. The checked-in generated behavior follows JavaCC 4.0.
See `NOTICE`, `licenses/TLAplus.txt`, `licenses/JavaCC.txt` and
`licenses/JavaCC-notice.txt`.
