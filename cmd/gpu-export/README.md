<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# GPU compiler input

Run the following command from the repository root.

```sh
go run ./cmd/gpu-export [-unapplied-overrides] [-lib DIR]... MODULE.tla MODEL.cfg > export.json
```

The command reads dependencies beside the root module, then consults the bundled standard modules, then each `-lib DIR` in the order given (repeatable; the order of TLC's class path with `tla2tools.jar` first, so a standard module wins over a library copy such as tlapm's `FiniteSets.tla`), then the bundled CommunityModules release (`internal/community`, revision 1805e9d), then the bundled tlapm proof-library modules (`internal/tlapm`, revision 5687222: `TLAPS`, `FiniteSetTheorems`, `NaturalsInduction`, `SequenceTheorems`, `WellFoundedInduction`), and last a later module of the root module's own file, as SANY falls back to `MonolithSpecExtractor` when no file resolves (for example `---- MODULE H ----` after the root module's `====`; its source path is the root's file). A module found through `-lib` is a `workspace` source, so a workspace copy of a bundled module wins over the bundled one; a bundled module is a `community` or `tlapm` source. Operators of either are exported from their TLA+ definitions, never from a Java override. A module found in none of these places is refused with its name (`module "M" is not in the workspace, the standard modules, the bundled CommunityModules release, the bundled tlapm modules or the root module's file`). To match a TLC run given `-DTLA-Library=DIR` (for example the tlapm library, for a module that is not bundled, such as `BagsTheorems`), pass the same directories as `-lib`; the one difference is that a standard module still wins over a library copy (tlapm's `FiniteSets`, `Bags` and `RealTime` differ from the standard ones only in comments and layout), so standard-module operators keep their `standard` origin. With `-unapplied-overrides` the graph keeps every `<-` override unapplied (see `cfg_overrides_unapplied`). A successful call writes one JSON document to stdout. A rejected or unsupported input produces a nonzero exit code and a reason on stderr.

## Document identity

| Field | Meaning |
| --- | --- |
| `schema`, `version` | `"prudence.resolved"` and `1` |
| `root`, `modules` | Root module ID and external module IDs in dependency order |
| `nodes` | Flat array of semantic objects with positive IDs local to the document |
| `sources` | One record per acquired module with `module`, `path`, `origin` (`workspace`, `standard`, `community` or `tlapm`) and `sha256` |
| `root_source_sha256`, `cfg_sha256` | Lowercase SHA-256 of the exact root and cfg bytes |
| `cfg` | Parsed directives in input order. A list keyword with no names (`PROPERTIES` followed by another keyword) yields no directive, as in TLC. A repeated `Name = v` (or `Name = [M] v`) keeps only the last, as TLC's constant table does. An operator table line `F(a1, ..., an) = v` adds `args` (the argument values, in the `value` shape); every line of `F` is one directive and must have `F`'s arity. A module-scoped assignment `Name = [M] v` yields one `CONSTANT` record per definition it assigns, each with `module` (M), `scope` (M's node ID) and `target` (the definition's node ID): TLC gives the value to the body of M's definition `Name`, so M's definition and every INSTANCE copy of it evaluate to `v` (as for `<-[M]` below), except a definition that a root assignment or an override already replaces. TLC checks neither that M exists nor that `Name` is a definition of M, and then assigns nothing, so no record is written; a definition with parameters or above constant level is refused. `_POSSIBLE` names are `_POSSIBLE` directives (TLC checks that each holds in some reachable state). The two sides of `<-` may be operator symbols (`++ <- PlusPlus`, `Plus <- +`), looked up by name as TLC does |
| `value_order` | `{"version":1,"source":"native","values":[...]}`: every cfg model or string value and every string literal value, in predicted TLC intern order (see below) |
| `cfg_overrides` | Optional. One record per resolved `CONSTANT Name <- Definition` substitution: `name`, `override`, `target` (the replaced constant or definition node ID), `definition` (the root definition every former use of `target` now references) and `span`. The graph is already rewritten; the records are for reporting only. A module-scoped `CONSTANT Name <-[M] Definition` adds `module` (M) and `scope` (M's node ID) and yields one record per replaced definition: TLC attaches the replacement to the body of M's `Name`, and its lookup descends INSTANCE `substIn` wrappers to that body, so M's definition and every INSTANCE copy of it (`I!Name`, in any module or LET) are replaced, each recorded under its own `name`. A replacement that reaches its own target is recursive under the override, so every definition on that cycle is marked `recursive`; TLC overflows its stack when it precomputes such a constant, but the consumer evaluates it lazily and bounds a recursion that does not stop |
| `cfg_overrides_unapplied` | Optional, `true` under `-unapplied-overrides`: the graph and `root.symbols` are left as parsed, every use of an override's `target` still references it, and `cfg_overrides` is the only record of the substitution (for a consumer that applies overrides itself) |
| `cfg_ignored` | Optional. Directives dropped because they cannot change a verdict or a state count (currently `ALIAS`), in the same shape as `cfg` records |

The CLI supplies basenames as path labels. Each source span has a `source` string and one-based inclusive `start` and `end` line/column pairs in SANY coordinates. Synthetic nodes can lack a span. A numeric `level` records the checked TLA+ level where available. After an override of a definition the applied graph carries the levels SANY's level check gives with the override applied; `-unapplied-overrides` keeps the levels as written.

## Semantic objects

A reference is a numeric ID. An omitted list is empty. Array order follows the corresponding semantic vector. The following fields describe the executable graph.

| Kind | Fields |
| --- | --- |
| `module` | `name`, `standard`, `symbols`, `variables`, `constants`, `definitions`, `extends`, `instances`, `assumptions`, `statements`, `nestedModules` |
| `definition`, `moduleInstanceDefinition` | `name`, `arity`, `params`, `module`, optional `sourceDefinition`, `local`, `recursive`, `labels`. An ordinary definition has a `body` |
| `builtin`, `variable`, `constant`, `formal` | `name` and `arity`. Variable, constant and formal records can reference their `module` |
| `apply` | Resolved `operator`, ordered `args` and `binders` |
| `opArg` | Resolved `operator` and `module` for an operator passed as an argument |
| `integer`, `decimal`, `string` | String `value`. Integers use decimal notation, decimals preserve their parts, and strings carry the value from SANY |
| `let` | Local `definitions`, `instances` and `body` |
| `instance` | `toModule`, `params`, `substitutions`, optional `name` and `local` |
| `substIn` | `fromModule` (instantiating), `toModule` (instantiated), `substitutions` and `body`. Also the body of a named assumption that INSTANCE copies (SANY's `APSubstInNode`, which TLC evaluates exactly as a `SubstInNode`) |
| `at` | Links back to the enclosing `except` application and update `component` |
| `label` | `name`, `params`, `body` and nested `labels` |
| `assume`, `assumeDefinition` | `body` and `module`. An assumption can reference its named declaration via `sourceDefinition` |
| `theorem`, `theoremDefinition` | `module` and optional `sourceDefinition` (a `theoremDefinition` also has `name` and `local`). Markers only: TLC checks neither, so the statement and proof are not exported. A `theoremDefinition` that an exported expression references (TLC evaluates such a reference as the theorem's statement) also has `body`, its statement; the theorems no expression names keep theirs out |

Use `root.symbols` to look up cfg names in the root's resolved context. After a `cfg_overrides` substitution only `root.symbols` names the replacement, as TLC rebinds only the root name: another module's `symbols` and `constants` still list the override's `target`, which no exported expression references any more. A module's `definitions` includes generated body definitions for local LETs. The declaration lists follow SANY's module accessors. A formal's ID distinguishes it from every other declaration with the same spelling.

The following application binds two formals as a tuple over domain 80.

```json
{"id":90,"kind":"apply","operator":22,"args":[87],"binders":[{"params":[81,82],"domain":80,"tuple":true}],"level":1}
```

An unbounded binder omits `domain`. The missing test of a CASE OTHER arm has ID zero in its pair's operand list. An `at` reference can create a cycle. INSTANCE substitutions carry a declaration `target` ID, an expression or operator argument `value` ID, an `implicit` flag and an optional `span`. After a `cfg_overrides` substitution whose target an INSTANCE substitution also binds, that substitution's `target` is the override's `definition`: a cfg override replaces the root module's declaration, while the substitution still binds the instantiated copy, so inside the instance the replacement stands for the substituted value. An implicit substitution of the target for itself keeps its `target`. Where that would bind more than the overridden declaration (the instantiated module can name the replacement itself, another override target shares the replacement, or an implicit forwarding substitution's replacement reads a declaration the same instance substitutes), the export adds a synthetic root definition named after the target with a `$override` suffix, no span and the body `definition(p1, ..., pk)`, listed in the root's `definitions` but not in its `symbols`; every use and substitution of the target, forwarding ones included, then names that definition, as TLC attaches the replacement to the declaration's own node. Under `-unapplied-overrides` every substitution keeps its `target`, and the consumer reads it before the override.

## Configuration

Plural list directives normalize to their singular spelling. Each constant assignment or selected operator gets a separate record. Every record carries its own `span`.

```json
[
  {"kind":"CONSTANT","name":"Nodes","value":{"kind":"set","text":"","items":[{"kind":"model","text":"n1"}]},"span":{"source":"run.cfg","start":[2,3],"end":[2,14]}},
  {"kind":"SPECIFICATION","name":"Spec","span":{"source":"run.cfg","start":[3,15],"end":[3,18]}},
  {"kind":"CHECK_DEADLOCK","value":{"kind":"boolean","text":"FALSE"},"span":{"source":"run.cfg","start":[4,16],"end":[4,20]}}
]
```

Supported value tags are `integer`, `string`, `boolean`, `model` and `set`. Set items retain lexical order and multiplicity. The parser accepts named selectors for INIT, NEXT, SPECIFICATION, INVARIANT, CONSTRAINT, ACTION_CONSTRAINT, PROPERTY, VIEW and SYMMETRY. The Rust consumer elaborates constants, validates selector arity and checks which operators and directives it supports.

## Value order

TLC 1.8.0 compares strings and model values by the order in which it interns their spellings as `UniqueString`s. `value_order` predicts that order without a JVM; only the relative order of its `values` is meaningful. TLC interns in four phases, and a spelling keeps the position of the first phase that reaches it.

1. The cfg: model and string values in lexical order.
2. SANY class initialization: the built-in operator names and the parser's operator table, in a fixed order.
3. The parse: every token image (identifiers, keywords, numbers, operators), module by module in SANY's parse order, each module in source order. A string that is also spelled as a token anywhere in the closure, such as a declared name, a record field or a standard-module identifier, takes this position.
4. Semantic analysis: the remaining string literals in node ID order, which follows SANY's node creation order. Literals under skipped THEOREM and proof units count here too, although only values of the graph and the cfg are listed.

The prediction ignores names that no value can share: SyntaxTreeNode kind images (`N_...`), parser-synthesized names and the Java override method names TLC interns afterwards. Strings computed while TLC evaluates constants are not predicted; a consumer that meets a value outside `values` must refuse rather than guess. The field is additive within version 1.

The v1 frontend accepts separate cfg and TLA+ files. It resolves root-level operator overrides (`C <- D`) into the graph and skips THEOREM and proof units. It resolves module-scoped overrides (`<-[M]`) the same way, keeps the last of a repeated override as TLC does, and rejects chained, arity-changing or two different module-scoped overrides of one definition. A replacement may have a higher level than its target, as TLC allows (tlaplus/Examples MCNano replaces `CONSTANT CalculateHash(_,_,_)` with an action); the target then has the replacement's level at every use, an INSTANCE substitution of it included. It rejects an override of a definition, or one that raises a declaration's level, whose specification, level-checked again with every use of the target redirected to the replacement, fails SANY's level check (SANY's rule that a substitution for a constant parameter is constant is waived only where the override raised it; the bounds the parameter's uses set, such as a prime, still apply), raises the level of a cfg directive's definition above what TLC evaluates there (INIT, INVARIANT, CONSTRAINT, VIEW and _POSSIBLE: state; NEXT and ACTION_CONSTRAINT: action; SYMMETRY, POSTCONDITION and _PERIODIC: constant), makes an ASSUME non-constant, or moves a conjunct of a SPECIFICATION or PROPERTY to another level class (TLC splits those by the levels as written), a cfg name that is a theorem, `_RL_REWARD` and other unsupported cfg syntax (`_PERIODIC` is exported in `cfg` for the consumer, which may refuse it; as in TLC, it must name a definition of arity 0, or a constant replaced by one, with no cfg value), semantic errors, resource stops and incomplete checks for the whole request.
