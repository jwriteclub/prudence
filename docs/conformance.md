<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# How conformance was measured

We compared Prudence with stock SANY v1.8.0 (tlaplus `7c00e6c`, Linux,
Temurin 17) on a corpus of 9,543 TLA+ modules. There are 4,198 from the TLA+
project and other open-source projects, and 5,345 generated (fuzz outputs,
mechanical mutants and model-written modules). A module matches when both give
the same result (accept, parse error, semantic error, missing module or cycle)
and, for a rejection, the same error count, line, column, module and message
text. The comparison called the public `Check` with the full semantic and
level check.

SANY reaches a verdict on 9,514 modules. Prudence agrees with it on
all 9,514 and disagrees on none. One of the 9,514 matches after sorting a list
that SANY prints in hash-set order; the other 9,513 match as printed. Prudence
returns `CompletionIncomplete` on none of them. The scored cases include
4,086 acceptances and 5,428 rejections. All 4,196 scored upstream modules
match. SANY crashes on 29 modules in this comparison. Prudence returns
`CompletionIncomplete` for 16 of them and rejects the other 13.

The stock oracle records all 9,549 cases. The scoreboard omits five
large inputs generated at run time and excludes 30 SANY crashes. The
diagnostic comparison also omits a case requiring a file timestamp
change, one of those 30 crashes. Both comparisons score the same 9,514
cases.

One large file, `TE.tla` (about 2.9 MB, from the TLA+ test-model suite), needs
about 2.04 million acquisition visits, more than the default limit (see
[Options](api.md#options)). The run set `MaxAcquisitionVisits` to 3,000,000 for that
file only, and the run's report records the override. With the default, `TE.tla` returns `CompletionIncomplete`.

Limits of this result:

- Prudence was developed and fixed against this corpus, so it is not an
  independent test. There is no holdout set yet.
- The corpus is not a random sample of TLA+ files, and many cases are
  related: mutants come from upstream parents, and test models share modules.
- The comparison does not cover warnings, error codes, the syntax tree, the
  semantic graph, end positions or SANY's stderr.
- The oracle is one SANY build on one platform.
- The last differences we found and fixed were in error reporting, and we
  expect any that remain to be there too.

The corpus and the comparison harness are public in
[sany-conformance](https://github.com/jwriteclub/sany-conformance), and its
[results for prudence](https://github.com/jwriteclub/sany-conformance/blob/main/docs/results-prudence.md)
link each published run's report and per-case results. Its `cmd/compare` runs
the comparison against a prudence checkout; this run used
`-deep-cuts -jobs 4 -timeout 120s -info -no-3d`.

At v0.2.0 Prudence matched all 9,514 scored cases at `5073dc5`, where
SANY accepted 4,102 and rejected 5,412. (Earlier versions of this page
said 4,103 and 5,411, which was a miscount, and reported 20 incomplete
results and 9 rejections on the SANY crashes. This run gives 16 and 13.)
Only three standard modules changed under `tla2sany/` between that
commit and `7c00e6c`. Removing `TLCExt!Trace` turned 16 acceptances into
semantic errors, giving 4,086 and 5,428. It also moved the first error in
one rejected case and added a second error in another.

Prudence v0.1.0 (source `b801ed2`) agreed with SANY at
`dc6a944`, a development state between v1.7.4 and v1.8.0, on all 9,425
modules of the 9,453-module corpus where SANY reached a verdict.
