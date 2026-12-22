<!-- Copyright 2026 Christopher O'Connell -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Pinned standard resources

The 21 modules here are byte-for-byte copies of `tla2sany/StandardModules/*.tla`
at TLA+ revision `7c00e6c4f31e587b17fdd8a9a619ddd150d2bd6e`,
the final v1.8.0 release. They match the entries of the reference
`tla2tools.jar` build (SANY class digest
`1dfe1ed8eff9a146a09ee8fff32df1c6457a64ca3e47f15ef25cdb738d656614`).

Compared with `5073dc59fc5b1e90558b178f034f910a0d1aab2d`, `TLCExt`
no longer declares `Trace`. `_JsonTrace` and `_TLCTrace` now define
`_TLCState` without a level argument. The other 18 files are unchanged.
The original notices remain under the TLA+ MIT license in
`licenses/TLAplus.txt`. SHA-256 digests follow.

```
a2b668a8cf375b9ef9f2c14fdba742137ab8722ade0f41f11965c67acba76c39  Bags.tla
d94cb545256539bf782fc1914842dfe8c19c1d3d4e48b8327dd0c47b74922e1e  FiniteSets.tla
071da69e5eea383d361ef308ba12ecc931bf968fcea98175c3bca419bbd8cbf2  Integers.tla
52e38eeed89c35ef9d65ac7f6e884a8ae761c7302a52c35c0f0658035ddca0b8  Json.tla
73f2a68412039aa86f37ad08f0d0fef50fa8327d0ad8806f515548c75e9d9d84  Naturals.tla
998209fcb33bac3c9b4d6851dc5df5ca83d33722201cc5280b51a1f58fffaebf  Randomization.tla
9052ccc8a150c93ae13a4d136da7b83dc68d1d8e9a0eee6f787db02b755f6682  RealTime.tla
33cc699c0139b39fcee903d4dde255b64a0b430291630aa4825c6dd32b2f2fa2  Reals.tla
f613cffe14133769f0972b6f6e0139aaf0773004a51bac88ada382426e3eb7f4  Sequences.tla
86382b81fdf63d2b7d3fdfd28002b46377c63c5673dba8f9500373ee989bdecf  TLC.tla
8134103eee44d71c19053e555674fc94a4c9ceccf52acce7dc57e8043c311d28  TLCExt.tla
9deac1facb0b71809714229dace116da75f80bf4c65b707ff40026f380c7804a  Toolbox.tla
05eb4ad026b9d73be5ebe9d882740c8330a760d5535e870f738281dcc6002519  _CBORTrace.tla
c2f4b13446298c026decf0b3867134d2a176355344db05af7270e31981f0c8bc  _DotTrace.tla
79b4ebe10a8543bb2bf351ad7a0993049c1d452d10ec683446a649f7e35bf89e  _JsonTrace.tla
3c360af74043d85a0399376aa2b1553ca9d230d06a34bd46cbae1f1e02109a13  _Possible.tla
ebc408fd614b832d2f8eab1a4dae7ae67c6d5a7958e0233c7da702c1a0e29705  _TLAPlusCounterExample.tla
4cb2f1e02109cee0053f59e72bdfb59edab12a30cddf4bc1765927288db2d134  _TLCActionTrace.tla
ee5b74e29dcd8d64f2a8840c293018a2007371aab14ea0eaa7c542de8f97b4aa  _TLCTESpec.tla
6903cb3ae47e35d040437b2b3d399e4e7b70e670a45a3b0c573e9ffd646557a1  _TLCTrace.tla
4f05472f833eadec96a2ec8cb2f1331ce8902bf08c800b80407d2980809e6d09  _TLCTracePlain.tla
```

At both revisions `SimpleFilenameToStream` searches the user directory or CWD,
then configured filesystem paths, then the `tla2sany/StandardModules/`
classpath prefix, then the bare classpath. `FileUtil` supplies the `.tla`
filename. Prudence delegates user-source lookup to the caller and only embeds
the named standard namespace; it does not search a runtime classpath or disk.
A successful caller result wins and keeps its declared origin. Only a wrapped
or direct missing sentinel allows fallback; operational errors stop resolution.
The namespace inventory is not the separate nine-name standard classifier.
