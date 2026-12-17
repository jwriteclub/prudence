<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Bundled tlapm library modules

These unmodified files are from `library/` of the TLA+ proof system
(https://github.com/tlaplus/tlapm) at revision
`568722253719604cea2cbfaff537c58208084a87`, under the BSD-2-Clause license in
`licenses/tlapm.txt`.

A spec that carries TLAPS proofs extends these modules, and it must parse and
resolve them to be model checked. The set is closed: what the five extend
beyond each other is a standard module or the CommunityModules `Functions`.
The rest of the library is left out:

- `FiniteSets`, `Bags` and `RealTime` are copies of standard modules.
- The `*_proofs` modules are extended by no other module.
- `BagsTheorems` is needed by no model we have met.

gpu-export resolves a module from here last of the bundled sets: after the
spec's directory, the standard modules, the `-lib` directories and the
CommunityModules release. Its sources have origin `tlapm` in the
export; the graph is the one `-lib` with the same files gives.

None of these modules declares a constant, a variable, an assumption or an
axiom, and TLC has no Java override for any of them, so they add no check and
their operators mean their TLA+ definitions. The TLAPS pragmas (`SMT`,
`Zenon`, `PTL`, ...) are all `TRUE`.

The following hashes were generated from the files:

```
484bf0f9ab6a69ef45f7282f7f92dcf1e6ae139e44117b0d5a4427635818e773  FiniteSetTheorems.tla
08f52420cdaaf11292ed366782b5ce5b596bb7cbe789526a1cfd8806dbf98624  NaturalsInduction.tla
1fdbed9077bba9db329e499535be29f8d2e6fba3a2b338e364c3b0ec56596bf9  SequenceTheorems.tla
9afe54984062748a0568966434cc0945d682f8cd89fdbc38f73b5579751b0c55  TLAPS.tla
6f2f274c2e987d1edcf004d8e37b053f1f82b912e66d6a51bae0af8012ddcbec  WellFoundedInduction.tla
```
