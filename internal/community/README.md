<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Bundled CommunityModules release

These unmodified files are the `modules/*.tla` entries of the TLA+
CommunityModules repository (https://github.com/tlaplus/CommunityModules) at
revision `1805e9d5e1cef05d74806309fb87788e69b48f26`, under the MIT license in
`licenses/CommunityModules.txt`. The Java overrides (`modules/tlc2`) are not
bundled.

gpu-export resolves a module that is neither a workspace module nor a standard
module from this release (claros wire.spec.md `Wire.CommunityResolution`),
so a workspace copy of one of these modules, beside the spec or in a `-lib`
directory, takes precedence, as on TLC's lookup path. A standard module of the
same name (`Json`) shadows the copy here, as tla2tools.jar does. Its sources
have origin `community` in the export.

The following hashes were generated from the files:

```
f33833f1c20ca97aee90129996180e179fd41cab4362b5a0333fcbb617b4b03c  BagsExt.tla
35e2ba7cd18f83232f1f5b5c6e6b2030aa7927eef5abd64ffffddbde12b3d66a  Bitwise.tla
4183601ffffe0767e9b7d1c0d170d83913f96c117258f23427620121d1d0f801  CBOR.tla
c07c9ab36bb543332573258d57b5e5a1be9d96c982319aa0b92cd218025afc35  Combinatorics.tla
ecb845154f558670d1e432fcb46ee013c6a64eedea8d8656ebbfbca06e63a7a3  CSV.tla
29d2de28dc7e8856d16ddf698aeef78a6191b053b0e6e7a74b85a1fae9d540fe  DifferentialEquations.tla
ba382ab4c561af6f575649a93e050d57d6395a8314925950d0285715763223af  DyadicRationals.tla
dc5d6944395dd18e2f8acf696296808a9460cbbf1b9888f88c5ac4c83a5237f9  FiniteSetsExt.tla
2511f68881282f97914f7468fe879cceeadcef30e7f37488f1c15a38989dacde  FiniteSetsExtTheorems_proofs.tla
89e3578d8014645100c6b1ba0405c759c47f56ac2c793f2b97a86184b36b3635  FiniteSetsExtTheorems.tla
aa59063fd600bb640b2ae24dc85ef770277ef5bf7955092b76b8b471790086da  Folds.tla
61e4c97ba1bba2dd5b71af1846a0d473469fbc897911a2f87fe80d2d0394378e  FoldsTheorems_proofs.tla
099de628fdd243f6f3b35c143b04e243e9fe817745948a9c9e83d367b88473e5  FoldsTheorems.tla
b54ff63b7c76c327525c17c188d5f9f5e53d92f3fd701f5e2ba54f0f54391063  Functions.tla
bf6c7b9f7bf4d7f7ca1f5ddf72ac8b230fbf3ca338e86cf70ea4f9c280191396  FunctionTheorems_proofs.tla
f89871fb5b35d2fc54f583b12adb489dd6660be7aced67ab295fba0d4999c116  FunctionTheorems.tla
df8e76bd5841dec1e578c68f7b41e65c88e30b2670b188c6f09bd1b534eba135  Graphs.tla
aca4d832c2b9f6ceda08b99178fd23293c91abd098db6434f9d8efef94621e21  GraphTheorems_proofs.tla
bf34f1eda4f2f5daed418028f98de0228a19da4bf37ee9185c551d12a467e56f  GraphTheorems.tla
8a09439b36a7ae7820b587f5ca883b91af280d61c875e3d6596d91eeef12d03d  GraphViz.tla
9f95c172147c19ff3795e3b47dbe80ecbb10237925c1757e79cd506c1dc2020f  HTML.tla
c107b97b6fa302f0c84855eaa8b6b6cd536710302e7e2e5ebbbbbd47accad4ad  IOUtils.tla
2c148bc47f20e6d2585029dcbeb9cdfc75fd423c7ce13fee2933cee84154c6cb  Json.tla
1ebfb8e2a58c9ed2b2074e1ac620d315ed96290bedb4267f9f7d822d86f96b11  Quorum.tla
6edfd8170d23c8f4ec6c0710e68d9449bf862877240edddc1eacebeee617412b  QuorumTheorems_proofs.tla
e01d0f6f5bf7950d03deb1d77e5089e8383ff91520b0355ecd25b33191720c13  QuorumTheorems.tla
89807adef4e91e63d1cb54bc91199063ec50c39106aa27373cf49e475dd828af  Relation.tla
8b96d0ff74836cca2adfb7da3b32846ca64c4d466d543b55c8d05c32b64aa0f6  SequencesExt.tla
942aa61eb4384720430f74f81da6f09678c6c992c94c2a228e713ba226a88fc1  SequencesExtTheorems_proofs.tla
165541b28e8fb7cee588bac97639b74df0f74c50a42e47529b13b9ea4ab7b042  SequencesExtTheorems.tla
59b3af020731a856ab48d2e497e302f22f6059d5c18059358117fb32e3f63cf7  ShiViz.tla
0edfb2849a7ce326c49c668d88d6c123d693bfdd7271aa0e6f24f8f927f43005  Statistics.tla
a4d127c92ebc756b9f5c4bee354fd474f83a612e188915989212d197ab17747a  SVG.tla
396a93b959795f3057bed9ee88ffbb76e5f8364bc5c474e01f5a8ce3e1d73875  UndirectedGraphs.tla
69cc7f09a0b1048495843778ba34afd3e1cb11881cd8e1ce7b725b376aeb9a6a  VectorClocks.tla
```

## Finite overrides of the graph path operators

TLC replaces Graphs `SimplePath`, `AreConnectedIn` and `IsStronglyConnected`, and UndirectedGraphs `SimplePath`,
`AreConnectedIn` and `ConnectedComponents`, with Java, because their release text quantifies over `Seq(G.node)`.
`overrides.go` holds a finite TLA+ definition equal to each one, with the equivalence argument, and gpu-export applies
them (`Apply`) to the text it parses for a module of that name, bundled or a workspace copy, only where the module
holds the release definition byte for byte (LF or CRLF). The files here stay unmodified; each override is one line, so
later definitions keep their positions. The export lists the operators replaced in the source's `claros_overrides`, and
its `sha256` stays that of the text as found. `testdata/GraphOverridesTLC.tla` (generated, see
`overrides_tlc_test.go`) compares every override with TLC's Java on random small graphs; run it with TLC and the
CommunityModules Java overrides on the path, and every ASSUME must hold.
