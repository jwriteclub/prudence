// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
// Source SHA-256: 5d283fb6b1f4b94e52ae5e291dbb923c2b52dd67accdad4aa00343607140040a
package generated

import "errors"

// Capture the array and index before evaluating a child production. Java checks
// the array store only after the child returns successfully.
func sanyNodeSlot(a []*SyntaxTreeNode, i int) func(*SyntaxTreeNode) error {
	return func(n *SyntaxTreeNode) error {
		if i < 0 || i >= len(a) {
			return errors.New("sany: node array store out of bounds")
		}
		a[i] = n
		return nil
	}
}
func sanyCompilationUnitDecl_562ce825(r *recognizer, f *FrameCompilationUnit) error {
	f.State = r.state
	r.state.out = f.Logger
	return BelchDEF(r, r.c.Check)
}
func sanyCompilationUnitAction_3c859364(r *recognizer, _ *FrameCompilationUnit) (bool, error) {
	sw, ok := r.Source().(interface{ SwitchToDefault() error })
	if !ok {
		return false, errors.New("sany: token source lacks default lexical-state switch")
	}
	return false, sw.SwitchToDefault()
}
func sanyCompilationUnitAction_e265bbeb(_ *recognizer, f *FrameCompilationUnit) (bool, error) {
	f.Result = f.TempASTN
	return true, nil
}
func sanyPreludeDecl_257c1be9(*recognizer, *FramePrelude) error { return nil }
func sanyModuleDecl_2dfa9a83(r *recognizer, f *FrameModule) error {
	f.LSTN = make([]*SyntaxTreeNode, 4)
	if e := r.state.bpa(r, r.state.UniqueStringOf("Module definition")); e != nil {
		return e
	}
	f.StackLevel = int32(len(r.state.internals))
	f.Pop = nil
	return nil
}
func sanyModuleAction_60502efc(r *recognizer, _ *FrameModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("---- MODULE")
	return false, nil
}
func sanyModuleAssign_b9c18f4b(_ *recognizer, f *FrameModule) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.LSTN, 0), nil
}
func sanyModuleAction_9f336ddd(r *recognizer, _ *FrameModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("EXTENDS clause or module body")
	return false, nil
}
func sanyModuleAssign_82dfe249(_ *recognizer, f *FrameModule) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.LSTN, 1), nil
}
func sanyModuleAction_b6a3a1c5(r *recognizer, _ *FrameModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Module body")
	return false, nil
}
func sanyModuleAssign_c0dd62ba(_ *recognizer, f *FrameModule) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.LSTN, 2), nil
}
func sanyModuleAction_dd485347(r *recognizer, _ *FrameModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("==== or more Module body")
	return false, nil
}
func sanyModuleAssign_0fbbacf5(_ *recognizer, f *FrameModule) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.LSTN, 3), nil
}
func sanyModuleAction_67682c6f(r *recognizer, f *FrameModule) (bool, error) {
	for int32(len(r.state.internals)) > f.StackLevel {
		if e := r.c.Check(); e != nil {
			return false, e
		}
		r.state.internals = r.state.internals[1:]
	}
	if len(f.LSTN) == 0 || f.LSTN[0] == nil {
		return false, errors.New("sany: nil module header")
	}
	z := f.LSTN[0].zero
	if len(z) <= 1 || z[1] == nil {
		return false, errors.New("sany: missing module name")
	}
	u := z[1].image
	if u == nil {
		return false, errors.New("sany: null module name in internals")
	}
	r.state.internals = append([]*UniqueString{u}, r.state.internals...)
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Module, f.LSTN)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyBeginModuleDecl_b37271e9(r *recognizer, f *FrameBeginModule) error {
	f.LSTN = make([]*SyntaxTreeNode, 3)
	return r.state.bpa(r, r.state.UniqueStringOf("Begin module"))
}
func sanyBeginModuleAction_0b27054b(r *recognizer, _ *FrameBeginModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("---- MODULE (beginning of module)")
	return false, nil
}
func sanyBeginModuleAction_2b4dde99(r *recognizer, f *FrameBeginModule) (bool, error) {
	store := sanyNodeSlot(f.LSTN, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyBeginModuleAction_82023bec(r *recognizer, f *FrameBeginModule) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	f.T = t
	ok, e := IsFieldNameToken(t)
	if e != nil {
		return false, e
	}
	if ok {
		t.Kind = tokenIdentifier
	}
	return false, nil
}
func sanyBeginModuleAssign_82dfe249(_ *recognizer, f *FrameBeginModule) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.LSTN, 1), nil
}
func sanyBeginModuleAction_1dc1ced7(r *recognizer, f *FrameBeginModule) (bool, error) {
	if r.state.mn == nil {
		if len(f.LSTN) <= 1 || f.LSTN[1] == nil {
			return false, errors.New("sany: missing module name node")
		}
		r.state.mn = f.LSTN[1].image
	}
	r.state.expecting = r.state.UniqueStringOf("----")
	return false, nil
}
func sanyBeginModuleAction_12cb50c8(r *recognizer, f *FrameBeginModule) (bool, error) {
	store := sanyNodeSlot(f.LSTN, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyBeginModuleAction_aed95a6d(r *recognizer, f *FrameBeginModule) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_BeginModule, f.LSTN)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyEndModuleDecl_753cb6d1(_ *recognizer, f *FrameEndModule) error {
	f.LSTN = make([]*SyntaxTreeNode, 1)
	return nil
}
func sanyEndModuleAction_4692c9d9(r *recognizer, f *FrameEndModule) (bool, error) {
	store := sanyNodeSlot(f.LSTN, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	n, e = r.state.NewNode(r.state.mn, N_EndModule, f.LSTN)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanyExtendsDecl_332e1a88(r *recognizer, _ *FrameExtends) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Extends"))
}
func sanyExtendsAction_c5da3af8(r *recognizer, f *FrameExtends) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExtendsAction_82023bec(r *recognizer, f *FrameExtends) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	f.T = t
	ok, e := IsFieldNameToken(t)
	if e != nil {
		return false, e
	}
	if ok {
		t.Kind = tokenIdentifier
	}
	return false, nil
}
func sanyExtendsAction_c23ee18d(r *recognizer, f *FrameExtends) (bool, error) {
	if f.Tn == nil {
		return false, errors.New("sany: nil dependency node")
	}
	if e := r.state.addDependency(f.Tn.image, r.c.Check); e != nil {
		return false, e
	}
	return false, r.state.addHeir(f.Tn)
}
func sanyExtendsAction_1719ffa7(r *recognizer, _ *FrameExtends) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("comma or module body")
	return false, nil
}
func sanyExtendsAction_1a96508e(r *recognizer, f *FrameExtends) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExtendsAction_3c2c0070(r *recognizer, f *FrameExtends) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	f.T = t
	ok, e := IsFieldNameToken(t)
	if e != nil {
		return false, e
	}
	if ok {
		t.Kind = tokenIdentifier
	}
	return false, nil
}
func sanyExtendsAction_c23ee18d_2(r *recognizer, f *FrameExtends) (bool, error) {
	if f.Tn == nil {
		return false, errors.New("sany: nil dependency node")
	}
	if e := r.state.addDependency(f.Tn.image, r.c.Check); e != nil {
		return false, e
	}
	return false, r.state.addHeir(f.Tn)
}
func sanyExtendsAction_9f4bf3c3(r *recognizer, f *FrameExtends) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Extends, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanyParamDeclarationDecl_96cd77f0(r *recognizer, _ *FrameParamDeclaration) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Parameter declaration")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("CONSTANT")
	return nil
}
func sanyParamDeclarationAction_068bd727(r *recognizer, f *FrameParamDeclaration) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyParamDeclarationAction_36a1f122(r *recognizer, _ *FrameParamDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier, operator or _")
	return false, nil
}
func sanyParamDeclarationAction_068bd727_2(r *recognizer, f *FrameParamDeclaration) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyParamDeclarationAction_2087a2a7(r *recognizer, _ *FrameParamDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf(",")
	return false, nil
}
func sanyParamDeclarationAction_a1d882ec(r *recognizer, f *FrameParamDeclaration) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyParamDeclarationAction_36a1f122_2(r *recognizer, _ *FrameParamDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier, operator or _")
	return false, nil
}
func sanyParamDeclarationAction_068bd727_3(r *recognizer, f *FrameParamDeclaration) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyParamDeclarationAction_caf49f78(r *recognizer, f *FrameParamDeclaration) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_ParamDeclaration, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanyBodyDecl_9f6a74a4(r *recognizer, _ *FrameBody) error {
	r.state.partialBodyDepth++
	if e := r.state.bpa(r, r.state.UniqueStringOf("Module body")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("LOCAL, INSTANCE, PROOF, ASSUMPTION, THEOREM, RECURSIVE, declaration, or definition")
	return nil
}
func sanyBodyAction_4200aa2f(r *recognizer, f *FrameBody) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	return false, nil
}
func sanyBodyAction_ae765678(r *recognizer, _ *FrameBody) (bool, error) {
	return false, BelchDEF(r, r.c.Check)
}
func sanyBodyPred_f4b02ec4(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errors.New("sany: nil predicate token")
	}
	if t.Kind == tokenUse {
		u, e := r.Token(2)
		if e != nil {
			return false, e
		}
		if u == nil {
			return false, errors.New("sany: nil predicate token")
		}
		if u.Kind != tokenOnly {
			return true, nil
		}
	}
	t, e = r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errors.New("sany: nil predicate token")
	}
	return t.Kind == tokenHide, nil
}
func sanyBodyAction_068bd727(r *recognizer, f *FrameBody) (bool, error) {
	if err := r.state.addHeir(f.Tn); err != nil {
		return false, err
	}
	if r.state.partialBodyDepth == 1 && f.Tn != nil {
		r.state.partialBody = append(r.state.partialBody, f.Tn)
	}
	return false, nil
}
func sanyBodyAction_8f961131(r *recognizer, f *FrameBody) (bool, error) {
	r.state.partialBodyDepth--
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Body, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyVariableDeclarationDecl_8ee3ab28(r *recognizer, f *FrameVariableDeclaration) error {
	f.LSTN = make([]*SyntaxTreeNode, 1)
	return r.state.bpa(r, r.state.UniqueStringOf("variable declaration"))
}
func sanyVariableDeclarationAction_f2661b11(r *recognizer, f *FrameVariableDeclaration) (bool, error) {
	store := sanyNodeSlot(f.LSTN, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyVariableDeclarationAction_97192e4f(r *recognizer, _ *FrameVariableDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyVariableDeclarationAction_3f75ef23(r *recognizer, f *FrameVariableDeclaration) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyVariableDeclarationAction_1719ffa7(r *recognizer, _ *FrameVariableDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("comma or module body")
	return false, nil
}
func sanyVariableDeclarationAction_cb649d18(r *recognizer, f *FrameVariableDeclaration) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyVariableDeclarationAction_97192e4f_2(r *recognizer, _ *FrameVariableDeclaration) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyVariableDeclarationAction_3f75ef23_2(r *recognizer, f *FrameVariableDeclaration) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyVariableDeclarationAction_4b5ac35f(r *recognizer, f *FrameVariableDeclaration) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNodeParts(r.state.mn, N_VariableDeclaration, f.LSTN, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyParamSubDeclDecl_76667004(r *recognizer, _ *FrameParamSubDecl) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Parameter declaration item"))
}
func sanyParamSubDeclAction_c96f7383(r *recognizer, f *FrameParamSubDecl) (bool, error) {
	f.Sn = make([]*SyntaxTreeNode, 1)
	store := sanyNodeSlot(f.Sn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	n, e = r.state.NewNode(r.state.mn, N_ConsDecl, f.Sn)
	if e != nil {
		return false, e
	}
	f.Tn = n
	return false, nil
}
func sanyParamSubDeclAction_63f3b73e(r *recognizer, f *FrameParamSubDecl) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	f.Result = f.Tn
	return true, nil
}
