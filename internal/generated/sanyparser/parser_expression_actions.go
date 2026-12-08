// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license; see NOTICE.
// Source SHA-256: bfc981f31c205333f478b773ab108159b5e2d339b659d33b0f920d56ebf4253d
package generated

import (
	"errors"
	"fmt"
	"github.com/jwriteclub/prudence/internal/parserrt"
)

const errExpressionNilToken supportError = "sany expression: nil token"

func sanyParenthesesExpressionDecl_2a1cf356(*recognizer, *FrameParenthesesExpression) error {
	return nil
}
func sanyParenthesesExpressionAction_5449655f(_ *recognizer, f *FrameParenthesesExpression) (bool, error) {
	f.Result = f.Tn
	return true, nil
}
func sanyOpenExpressionDecl_2a1cf356(*recognizer, *FrameOpenExpression) error { return nil }
func sanyOpenExpressionAction_c1aacc5c(_ *recognizer, f *FrameOpenExpression) (bool, error) {
	f.Result = f.Tn
	return true, nil
}

func sanyStringDecl_8a6188f3(r *recognizer, _ *FrameString) error {
	return r.state.bpa(r, r.state.UniqueStringOf("String"))
}
func sanyStringAction_e1138e4a(r *recognizer, f *FrameString) (bool, error) {
	n, e := r.state.NewTokenNodeKind(r.state.mn, N_String, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	image, e := r.state.ReduceString(f.Tn.image, r.c.Check)
	if e != nil {
		return false, e
	}
	f.Tn.image = image
	if e = r.state.epa(); e != nil {
		return false, e
	}
	f.Result = f.Tn
	return true, nil
}
func sanyNumberDecl_f836460e(_ *recognizer, f *FrameNumber) error {
	f.Sn = nil
	f.Kind = N_Number
	return nil
}
func sanyNumberAction_a14e7bdf(r *recognizer, f *FrameNumber) (bool, error) {
	f.Kind = N_Real
	r.state.decimalFlag = true
	f.Sn = make([]*SyntaxTreeNode, 3)
	store := sanyNodeSlot(f.Sn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T1)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	store = sanyNodeSlot(f.Sn, 1)
	n, e = r.state.NewTokenNode(r.state.mn, f.T2)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyNumberAction_84325702(r *recognizer, f *FrameNumber) (bool, error) {
	store := sanyNodeSlot(f.Sn, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T1)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyNumberAction_579f74ed(r *recognizer, f *FrameNumber) (bool, error) {
	if f.Sn == nil {
		r.state.numberFlag = true
		f.Sn = make([]*SyntaxTreeNode, 1)
		store := sanyNodeSlot(f.Sn, 0)
		n, e := r.state.NewTokenNode(r.state.mn, f.T1)
		if e != nil {
			return false, e
		}
		if e = store(n); e != nil {
			return false, e
		}
		f.Kind = N_Number
	}
	n, e := r.state.NewNode(r.state.mn, int(f.Kind), f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyOpArgsDecl_93075f4c(r *recognizer, _ *FrameOpArgs) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Optional Arguments"))
}
func sanyOpArgsAction_1a96508e(r *recognizer, f *FrameOpArgs) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyOpArgsAction_1a96508e_2(r *recognizer, f *FrameOpArgs) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyOpArgsAction_1a96508e_3(r *recognizer, f *FrameOpArgs) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyOpArgsAction_40352df2(r *recognizer, f *FrameOpArgs) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_OpArgs, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyOpSuiteDecl_391c103c(*recognizer, *FrameOpSuite) error { return nil }
func sanyOpSuiteAction_b8dc14e5(r *recognizer, f *FrameOpSuite) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyParenExprDecl_87b7c0cc(_ *recognizer, f *FrameParenExpr) error {
	f.Zn = make([]*SyntaxTreeNode, 3)
	return nil
}
func sanyParenExprAction_d995d3b7(r *recognizer, f *FrameParenExpr) (bool, error) {
	store := sanyNodeSlot(f.Zn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyParenExprAssign_da335817(_ *recognizer, f *FrameParenExpr) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 1), nil
}
func sanyParenExprAction_c50c1383(r *recognizer, f *FrameParenExpr) (bool, error) {
	store := sanyNodeSlot(f.Zn, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyParenExprAction_191e3088(r *recognizer, f *FrameParenExpr) (bool, error) {
	n, e := r.state.NewNode(r.state.mn, N_ParenExpr, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanyFieldValDecl_f946fd7e(r *recognizer, f *FrameFieldVal) error {
	f.Zn = make([]*SyntaxTreeNode, 3)
	return r.state.bpa(r, r.state.UniqueStringOf("Field Value"))
}
func sanyFieldValAssign_aa16c3a8(_ *recognizer, f *FrameFieldVal) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 0), nil
}
func sanyFieldValAssign_c13c9382(_ *recognizer, f *FrameFieldVal) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 2), nil
}
func sanyFieldValAction_cf20840f(r *recognizer, f *FrameFieldVal) (bool, error) {
	store := sanyNodeSlot(f.Zn, 1)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyFieldValAction_32b49179(r *recognizer, f *FrameFieldVal) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_FieldVal, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyFieldSetDecl_13333d7b(r *recognizer, f *FrameFieldSet) error {
	f.Zn = make([]*SyntaxTreeNode, 3)
	return r.state.bpa(r, r.state.UniqueStringOf("Field Set"))
}
func sanyFieldSetAssign_aa16c3a8(_ *recognizer, f *FrameFieldSet) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 0), nil
}
func sanyFieldSetAssign_c13c9382(_ *recognizer, f *FrameFieldSet) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 2), nil
}
func sanyFieldSetAction_cf20840f(r *recognizer, f *FrameFieldSet) (bool, error) {
	store := sanyNodeSlot(f.Zn, 1)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyFieldSetAction_4e71536a(r *recognizer, f *FrameFieldSet) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_FieldSet, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyIfThenElseDecl_c5c2aa24(r *recognizer, f *FrameIfThenElse) error {
	f.Zn = make([]*SyntaxTreeNode, 6)
	return r.state.bpa(r, r.state.UniqueStringOf("IF THEN ELSE"))
}
func sanyIfThenElseAssign_da335817(_ *recognizer, f *FrameIfThenElse) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 1), nil
}
func sanyIfThenElseAssign_4b634ff4(_ *recognizer, f *FrameIfThenElse) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 3), nil
}
func sanyIfThenElseAssign_b475479b(_ *recognizer, f *FrameIfThenElse) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 5), nil
}
func sanyIfThenElseAction_022d597f(r *recognizer, f *FrameIfThenElse) (bool, error) {
	store := sanyNodeSlot(f.Zn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyIfThenElseAction_d1d3f70a(r *recognizer, f *FrameIfThenElse) (bool, error) {
	store := sanyNodeSlot(f.Zn, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyIfThenElseAction_48dc8929(r *recognizer, f *FrameIfThenElse) (bool, error) {
	store := sanyNodeSlot(f.Zn, 4)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyIfThenElseAction_62adb8be(r *recognizer, f *FrameIfThenElse) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_IfThenElse, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyCaseArmDecl_2ad3b6f5(r *recognizer, f *FrameCaseArm) error {
	f.Zn = make([]*SyntaxTreeNode, 3)
	return r.state.bpa(r, r.state.UniqueStringOf("Case Arm"))
}
func sanyCaseArmAssign_aa16c3a8(_ *recognizer, f *FrameCaseArm) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 0), nil
}
func sanyCaseArmAssign_c13c9382(_ *recognizer, f *FrameCaseArm) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 2), nil
}
func sanyCaseArmAction_cf20840f(r *recognizer, f *FrameCaseArm) (bool, error) {
	store := sanyNodeSlot(f.Zn, 1)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyCaseArmAction_229f50a5(r *recognizer, f *FrameCaseArm) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_CaseArm, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyOtherArmDecl_b4932864(r *recognizer, f *FrameOtherArm) error {
	f.Zn = make([]*SyntaxTreeNode, 3)
	return r.state.bpa(r, r.state.UniqueStringOf("Case Other Arm"))
}
func sanyOtherArmAssign_c13c9382(_ *recognizer, f *FrameOtherArm) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 2), nil
}
func sanyOtherArmAction_d995d3b7(r *recognizer, f *FrameOtherArm) (bool, error) {
	store := sanyNodeSlot(f.Zn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyOtherArmAction_cf20840f(r *recognizer, f *FrameOtherArm) (bool, error) {
	store := sanyNodeSlot(f.Zn, 1)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyOtherArmAction_06b300b9(r *recognizer, f *FrameOtherArm) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_OtherArm, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyLetInDecl_8a4ae5ed(r *recognizer, f *FrameLetIn) error {
	f.Zn = make([]*SyntaxTreeNode, 4)
	return r.state.bpa(r, r.state.UniqueStringOf("Case Other Arm"))
}
func sanyLetInAssign_da335817(_ *recognizer, f *FrameLetIn) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 1), nil
}
func sanyLetInAssign_4b634ff4(_ *recognizer, f *FrameLetIn) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 3), nil
}
func sanyLetInAction_d995d3b7(r *recognizer, f *FrameLetIn) (bool, error) {
	store := sanyNodeSlot(f.Zn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyLetInAction_c50c1383(r *recognizer, f *FrameLetIn) (bool, error) {
	store := sanyNodeSlot(f.Zn, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyLetInAction_68449363(r *recognizer, f *FrameLetIn) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_LetIn, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyReducedExpressionDecl_3b6df0b9(r *recognizer, _ *FrameReducedExpression) error {
	return r.state.bpa(r, r.state.UniqueStringOf("restricted form of expression"))
}
func sanyReducedExpressionAction_7362657c(r *recognizer, f *FrameReducedExpression) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	f.Result = f.Expr
	return true, nil
}
func sanyLetDefinitionsDecl_e1fb5ea1(r *recognizer, _ *FrameLetDefinitions) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Let Definitions"))
}
func sanyLetDefinitionsAction_3f75ef23(r *recognizer, f *FrameLetDefinitions) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyLetDefinitionsAction_3f75ef23_2(r *recognizer, f *FrameLetDefinitions) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyLetDefinitionsAction_8423193c(r *recognizer, f *FrameLetDefinitions) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_LetDefinitions, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanySomeQuantDecl_dc5e7afb(r *recognizer, f *FrameSomeQuant) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Quantified form"))
}
func sanySomeQuantAction_c5da3af8(r *recognizer, f *FrameSomeQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeQuantAction_1a96508e(r *recognizer, f *FrameSomeQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeQuantAction_1a96508e_2(r *recognizer, f *FrameSomeQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeQuantAction_1a96508e_3(r *recognizer, f *FrameSomeQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeQuantAction_7860676a(r *recognizer, f *FrameSomeQuant) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySomeQuantAction_3f75ef23(r *recognizer, f *FrameSomeQuant) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySomeQuantAction_3f75ef23_2(r *recognizer, f *FrameSomeQuant) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySomeTQuantDecl_efea30eb(r *recognizer, f *FrameSomeTQuant) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Bound Quantified Expression"))
}
func sanySomeTQuantAction_1a96508e(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeTQuantAction_1a96508e_2(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeTQuantAction_1a96508e_3(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeTQuantAction_6a4227ad(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySomeTQuantAction_b282c30d(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyQuantBoundDecl_2e578f8f(r *recognizer, f *FrameQuantBound) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Quant Bound"))
}
func sanyQuantBoundAction_1a96508e(r *recognizer, f *FrameQuantBound) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyQuantBoundAction_b282c30d(r *recognizer, f *FrameQuantBound) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyQuantBoundAction_b282c30d_2(r *recognizer, f *FrameQuantBound) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptSpecDecl_ac1e3021(r *recognizer, f *FrameExceptSpec) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Except Spec"))
}
func sanyExceptSpecAction_1a96508e(r *recognizer, f *FrameExceptSpec) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExceptSpecAction_3f75ef23(r *recognizer, f *FrameExceptSpec) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyTupleOrActionDecl_ab30f1d5(r *recognizer, f *FrameTupleOrAction) error {
	f.Kind = 0
	return r.state.bpa(r, r.state.UniqueStringOf("Some << -- >> or >>_ Form"))
}
func sanyTupleOrActionAction_1a96508e(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyTupleOrActionAction_1a96508e_2(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyTupleOrActionAction_3f75ef23(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyTupleOrActionAction_3f75ef23_2(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyTupleOrActionAction_3f75ef23_3(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyCaseDecl_3a585066(r *recognizer, f *FrameCase) error {
	return r.state.bpa(r, r.state.UniqueStringOf("CASE Expression"))
}
func sanyCaseAction_1a96508e(r *recognizer, f *FrameCase) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyCaseAction_1a96508e_2(r *recognizer, f *FrameCase) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyCaseAction_1a96508e_3(r *recognizer, f *FrameCase) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyCaseAction_3f75ef23(r *recognizer, f *FrameCase) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyCaseAction_3f75ef23_2(r *recognizer, f *FrameCase) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyCaseAction_3f75ef23_3(r *recognizer, f *FrameCase) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySomeQuantAction_51e1ef92(r *recognizer, f *FrameSomeQuant) (bool, error) {
	f.Kind = N_UnboundQuant
	return false, r.state.addHeir(f.Tn)
}
func sanySomeQuantAction_55cd292a(r *recognizer, f *FrameSomeQuant) (bool, error) {
	f.Kind = N_BoundQuant
	return false, r.state.addHeir(f.Tn)
}
func sanyTupleOrActionAction_01da1b84(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	f.Kind = N_Tuple
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyTupleOrActionAction_baa3db8a(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	f.Kind = N_ActionExpr
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySomeQuantAction_5b0a323f(r *recognizer, f *FrameSomeQuant) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, int(f.Kind), sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanySomeTQuantAction_9ddb519e(r *recognizer, f *FrameSomeTQuant) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_UnboundQuant, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyQuantBoundAction_d2e825c7(r *recognizer, f *FrameQuantBound) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_QuantBound, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyExceptSpecAction_df240d22(r *recognizer, f *FrameExceptSpec) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_ExceptSpec, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyTupleOrActionAction_8998d269(r *recognizer, f *FrameTupleOrAction) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, int(f.Kind), sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyCaseAction_1457f10b(r *recognizer, f *FrameCase) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Case, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyQuantBoundAction_1dbb2d93(r *recognizer, f *FrameQuantBound) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf(", or \\in")
	return false, nil
}
func sanyQuantBoundAction_43b85e34(r *recognizer, f *FrameQuantBound) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	f.Tn.SetKind(T_IN)
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptSpecAction_ec52cd3d(r *recognizer, f *FrameExceptSpec) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	f.Tn.SetKind(T_EQUAL)
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptSpecAction_f6725ec1(r *recognizer, f *FrameExceptSpec) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("= or ,")
	return false, nil
}
func sanyCasePred_5ab02b81(r *recognizer) (bool, error) {
	ok, e := r.state.caseSep(r)
	if e != nil || !ok {
		return false, e
	}
	t, e := r.Token(2)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errExpressionNilToken
	}
	return t.Kind != sanyTok_OTHER, nil
}
func sanyCasePred_25f9d252(r *recognizer) (bool, error) { return r.state.caseSep(r) }

func sanyOpOrExprDecl_fdf8e5e4(*recognizer, *FrameOpOrExpr) error { return nil }
func sanyOpOrExprPred_672430f6(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errExpressionNilToken
	}
	return r.state.junctionListCtx.IsAboveCurrent(int32(t.Begin.Column)), nil
}
func sanyOpOrExprAction_75b0d027(_ *recognizer, f *FrameOpOrExpr) (bool, error) {
	f.Kind = N_GenNonExpPrefixOp
	return false, nil
}
func sanyOpOrExprAction_9477884f(r *recognizer, f *FrameOpOrExpr) (bool, error) {
	f.Kind = N_GenInfixOp
	if f.Tn == nil {
		return false, errors.New("sany expression: nil infix node")
	}
	if f.Tn.image == r.state.UniqueStringOf("\\X") || f.Tn.image == r.state.UniqueStringOf("\\times") {
		return false, parserrt.NewBindingRejection(f.Tn.Location().String()+": \\X may not be used as an infix operator.", nodePosition(f.Tn), nil)
	}
	return false, nil
}
func sanyOpOrExprAction_a7fbf728(_ *recognizer, f *FrameOpOrExpr) (bool, error) {
	f.Kind = N_GenPostfixOp
	return false, nil
}
func sanyOpOrExprAction_a66cc48f(r *recognizer, f *FrameOpOrExpr) (bool, error) {
	heirs := make([]*SyntaxTreeNode, 2)
	n, e := r.state.NewNode(r.state.mn, N_IdPrefix, nil)
	if e != nil {
		return false, e
	}
	heirs[0] = n
	heirs[1] = f.Tn
	n, e = r.state.NewNode(r.state.mn, int(f.Kind), heirs)
	if e != nil {
		return false, e
	}
	f.Tn = n
	return false, nil
}
func sanyOpOrExprPred_f527257b(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errExpressionNilToken
	}
	return r.state.junctionListCtx.IsAboveCurrent(int32(t.Begin.Column)), nil
}
func sanyOpOrExprAction_a1322a82(_ *recognizer, f *FrameOpOrExpr) (bool, error) {
	f.Result = f.Tn
	return true, nil
}
func sanyNoOpExtensionDecl_12be6c3c(_ *recognizer, f *FrameNoOpExtension) error {
	f.Last = nil
	f.Top = nil
	f.T = nil
	return nil
}
func sanyNoOpExtensionAction_78999b22(r *recognizer, f *FrameNoOpExtension) (bool, error) {
	var heirs []*SyntaxTreeNode
	if f.Top == nil {
		heirs = make([]*SyntaxTreeNode, 2)
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		heirs[1] = n
	} else {
		heirs = make([]*SyntaxTreeNode, 3)
		heirs[1] = f.Top
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		heirs[2] = n
	}
	heirs[0] = f.Tid
	n, e := r.state.NewNode(r.state.mn, N_IdPrefixElement, heirs)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNoOpExtensionAction_9e1373c8(r *recognizer, f *FrameNoOpExtension) (bool, error) {
	if f.Last == nil {
		if f.Top != nil {
			r.state.FairnessHook = f.Top
		} else {
			r.state.FairnessHook = nil
		}
		zn := make([]*SyntaxTreeNode, 2)
		heirs, e := r.state.getLastHeirs(r.c.Check)
		if e != nil {
			return false, e
		}
		n, e := r.state.NewNode(r.state.mn, N_IdPrefix, heirs)
		if e != nil {
			return false, e
		}
		zn[0] = n
		zn[1] = f.Tid
		n, e = r.state.NewNode(r.state.mn, N_GeneralId, zn)
		if e != nil {
			return false, e
		}
		f.Last = n
	}
	return false, nil
}
func sanyNoOpExtensionAction_d3a69c81(_ *recognizer, f *FrameNoOpExtension) (bool, error) {
	f.Result = f.Last
	return true, nil
}
func sanyExceptComponentDecl_aaae5140(r *recognizer, _ *FrameExceptComponent) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Except Component"))
}
func sanyExceptComponentAction_9255e1b0(r *recognizer, f *FrameExceptComponent) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	next, e := r.Token(1)
	if e != nil {
		return false, e
	}
	ok, e := IsFieldNameToken(next)
	if e != nil {
		return false, e
	}
	if ok {
		next.Kind = tokenIdentifier
	}
	return false, nil
}
func sanyExceptComponentAction_7c46dfb6(r *recognizer, f *FrameExceptComponent) (bool, error) {
	if f.Tn == nil || f.Tn.image == nil {
		return false, errors.New("sany expression: null identifier image")
	}
	if f.Tn.image == r.state.At {
		r.state.PErrors.Push(positionedError(r.state.NewSimpleParseError(r.state.UniqueStringOf("@ used in !.@")), f.Tn))
	}
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptComponentAction_1a96508e(r *recognizer, f *FrameExceptComponent) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExceptComponentAction_3f75ef23(r *recognizer, f *FrameExceptComponent) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptComponentAction_1a96508e_2(r *recognizer, f *FrameExceptComponent) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExceptComponentAction_3f75ef23_2(r *recognizer, f *FrameExceptComponent) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyExceptComponentAction_1a96508e_3(r *recognizer, f *FrameExceptComponent) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyExceptComponentAction_aebc3b95(r *recognizer, f *FrameExceptComponent) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_ExceptComponent, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyFairnessExprDecl_79b79e4f(r *recognizer, f *FrameFairnessExpr) error {
	f.Zn = make([]*SyntaxTreeNode, 5)
	r.state.FairnessHook = nil
	return r.state.bpa(r, r.state.UniqueStringOf("Fairness Expression"))
}
func sanyFairnessExprAction_d995d3b7(r *recognizer, f *FrameFairnessExpr) (bool, error) {
	store := sanyNodeSlot(f.Zn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyFairnessExprAction_7ebed596(r *recognizer, f *FrameFairnessExpr) (bool, error) {
	if e := sanyNodeSlot(f.Zn, 1)(f.Expr); e != nil {
		return false, e
	}
	f.Expr = nil
	store := sanyNodeSlot(f.Zn, 2)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyFairnessExprAssign_4b634ff4(_ *recognizer, f *FrameFairnessExpr) (func(*SyntaxTreeNode) error, error) {
	return sanyNodeSlot(f.Zn, 3), nil
}
func sanyFairnessExprAction_474680fc(r *recognizer, f *FrameFairnessExpr) (bool, error) {
	store := sanyNodeSlot(f.Zn, 4)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, store(n)
}
func sanyFairnessExprAction_8f425c65(r *recognizer, f *FrameFairnessExpr) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	if f.Expr != nil {
		if r.state.FairnessHook == nil {
			if len(f.Zn) < 1 || f.Zn[0] == nil {
				return false, errors.New("sany fairness: missing first node")
			}
			loc := f.Zn[0].location
			return false, parserrt.NewBindingRejection(fmt.Sprintf("Ill-structured fairness expression at line %d, column %d", loc[0], loc[1]), nodePosition(f.Zn[0]), nil)
		}
		parameters := r.state.FairnessHook.Heirs()
		if parameters != nil && len(parameters) == 3 {
			if e := sanyNodeSlot(f.Zn, 1)(f.Expr); e != nil {
				return false, e
			}
			for i := 0; i < 3; i++ {
				if e := sanyNodeSlot(f.Zn, i+2)(parameters[i]); e != nil {
					return false, e
				}
			}
		} else {
			if len(f.Zn) < 1 || f.Zn[0] == nil {
				return false, errors.New("sany fairness: missing first node")
			}
			loc := f.Zn[0].location
			r.state.PErrors.Push(positionedError(NewParseError(r.state.UniqueStringOf(fmt.Sprintf("Error in fairness expression at %d: %d\n", loc[0], loc[1])), r.state.UniqueStringOf("-- --")), f.Zn[0]))
			f.Result = f.Expr
			return true, nil
		}
	} else {
		if len(f.Zn) < 2 || f.Zn[1] == nil {
			return false, errors.New("sany fairness: missing expression")
		}
		if f.Zn[1].IsKind(N_GeneralId) && r.state.FairnessHook != nil {
			ozn := make([]*SyntaxTreeNode, 2)
			ozn[0] = f.Zn[1]
			ozn[1] = r.state.FairnessHook
			store := sanyNodeSlot(f.Zn, 1)
			n, e := r.state.NewNode(r.state.mn, N_OpApplication, ozn)
			if e != nil {
				return false, e
			}
			if e = store(n); e != nil {
				return false, e
			}
		} else if !(f.Zn[1].IsKind(N_Tuple) || f.Zn[1].IsKind(N_ParenExpr) || f.Zn[1].IsKind(N_SetEnumerate) || f.Zn[1].IsKind(N_SubsetOf) || f.Zn[1].IsKind(N_SetOfAll) || f.Zn[1].IsKind(N_SetOfFcns) || f.Zn[1].IsKind(N_RcdConstructor) || f.Zn[1].IsKind(N_SetOfRcds) || f.Zn[1].IsKind(N_Except) || f.Zn[1].IsKind(N_FcnConst) || f.Zn[1].IsKind(N_ActionExpr)) {
			if len(f.Zn) < 1 || f.Zn[0] == nil {
				return false, errors.New("sany fairness: missing first node")
			}
			loc := f.Zn[0].location
			r.state.PErrors.Push(positionedError(NewParseError(r.state.UniqueStringOf(fmt.Sprintf("Error in fairness expression at %d: %d: could not link arguments\n", loc[0], loc[1])), r.state.UniqueStringOf("-- --")), f.Zn[0]))
			f.Result = f.Zn[1]
			return true, nil
		}
	}
	n, e := r.state.NewNode(r.state.mn, N_FairnessExpr, f.Zn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanySBracketCasesDecl_6207e1fc(r *recognizer, f *FrameSBracketCases) error {
	f.Kind = 0
	return r.state.bpa(r, r.state.UniqueStringOf("Some [] Form"))
}
func sanySBracketCasesPred_1f97ddbe(r *recognizer) (bool, error) { return matchFcnConst(r, r.c.Check) }
func sanySBracketCasesAction_1a96508e(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_2(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_3(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_4(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_5(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_6(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_7(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_8(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_9(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_10(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_11(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_12(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_13(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_1a96508e_14(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_3f75ef23(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_2(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_3(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_4(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_5(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_6(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_7(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_8(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_9(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_10(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_3f75ef23_11(r *recognizer, f *FrameSBracketCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_2df5d8f3(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_FcnConst
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_fb9b7dfa(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_RcdConstructor
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_fb9b7dfa_2(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_RcdConstructor
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_a960f216(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_SetOfRcds
	return false, r.state.addHeir(f.Tn)
}
func sanySBracketCasesAction_14178acc(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_SetOfFcns
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_9ea58637(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_Except
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_0fbc5551(r *recognizer, f *FrameSBracketCases) (bool, error) {
	f.Kind = N_ActionExpr
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanySBracketCasesAction_79dd0aaf(r *recognizer, f *FrameSBracketCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	f.Kind = N_FcnAppl
	r.state.lastOp = r.state.FcnOp
	return false, nil
}
func sanySBracketCasesPred_606c34cd(r *recognizer) (bool, error) {
	t, e := r.Token(2)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errExpressionNilToken
	}
	if t.Kind != sanyTok_MAPTO {
		return false, nil
	}
	t, e = r.Token(1)
	if e != nil {
		return false, e
	}
	return IsFieldNameToken(t)
}
func sanySBracketCasesAction_ace28795(r *recognizer, _ *FrameSBracketCases) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errExpressionNilToken
	}
	t.Kind = tokenIdentifier
	return false, nil
}
func sanySBracketCasesAction_aa73207e(r *recognizer, f *FrameSBracketCases) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if f.Kind == 0 {
		return false, errors.New("sany: assertion failed in SBracketCases")
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, int(f.Kind), sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}

func sanyBraceCasesDecl_7d3af777(r *recognizer, f *FrameBraceCases) error {
	f.Kind = N_SetEnumerate
	f.Htn = nil
	f.Te = false
	return r.state.bpa(r, r.state.UniqueStringOf("Some { } form"))
}
func sanyBraceCasesPred_1f97ddbe(r *recognizer) (bool, error) { return matchFcnConst(r, r.c.Check) }
func sanyBraceCasesAction_1a96508e(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_1a96508e_2(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_1a96508e_3(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_1a96508e_4(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_1a96508e_5(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_3f75ef23(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_2(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_3(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_b282c30d(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_dfabf6c2(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_4(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_5(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_dfabf6c2_2(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_6(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_3f75ef23_7(r *recognizer, f *FrameBraceCases) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_9bdc3098(r *recognizer, f *FrameBraceCases) (bool, error) {
	f.Tn_0 = f.Tn
	r.state.expecting = r.state.UniqueStringOf("\\in")
	return false, nil
}
func sanyBraceCasesAction_17d17152(r *recognizer, f *FrameBraceCases) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn_1 = n
	f.Tn_1.SetKind(T_IN)
	return false, nil
}
func sanyBraceCasesAction_cd150389(r *recognizer, f *FrameBraceCases) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("':', ',' or '}'")
	zn := make([]*SyntaxTreeNode, 3)
	wn := make([]*SyntaxTreeNode, 2)
	n, e := r.state.NewNode(r.state.mn, N_IdPrefix, make([]*SyntaxTreeNode, 0))
	if e != nil {
		return false, e
	}
	wn[0] = n
	wn[1] = f.Tn_0
	n, e = r.state.NewNode(r.state.mn, N_GeneralId, wn)
	if e != nil {
		return false, e
	}
	zn[0] = n
	wn = make([]*SyntaxTreeNode, 2)
	n, e = r.state.NewNode(r.state.mn, N_IdPrefix, make([]*SyntaxTreeNode, 0))
	if e != nil {
		return false, e
	}
	wn[0] = n
	wn[1] = f.Tn_1
	n, e = r.state.NewNode(r.state.mn, N_GenInfixOp, wn)
	if e != nil {
		return false, e
	}
	zn[1] = n
	zn[2] = f.Tn_2
	n, e = r.state.NewNode(r.state.mn, N_InfixExpr, zn)
	if e != nil {
		return false, e
	}
	f.Htn = n
	return false, nil
}
func sanyBraceCasesAction_9bb200b8(r *recognizer, f *FrameBraceCases) (bool, error) {
	f.Htn = nil
	if e := r.state.addHeir(f.Tn_0); e != nil {
		return false, e
	}
	if e := r.state.addHeir(f.Tn_1); e != nil {
		return false, e
	}
	if e := r.state.addHeir(f.Tn_2); e != nil {
		return false, e
	}
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	f.Kind = N_SubsetOf
	return false, nil
}
func sanyBraceCasesAction_684bfa8c(r *recognizer, f *FrameBraceCases) (bool, error) {
	if f.Htn != nil {
		if e := r.state.addHeir(f.Htn); e != nil {
			return false, e
		}
		f.Htn = nil
	}
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_d4ec808d(r *recognizer, f *FrameBraceCases) (bool, error) {
	f.Kind = N_SetEnumerate
	return false, r.state.addHeir(f.Tn)
}
func sanyBraceCasesAction_e8261ef2(_ *recognizer, f *FrameBraceCases) (bool, error) {
	f.Te = true
	f.Kind = N_SetOfAll
	return false, nil
}
func sanyBraceCasesAction_3591cdec(r *recognizer, f *FrameBraceCases) (bool, error) {
	f.Te = true
	f.Kind = N_SetOfAll
	if f.Tn == nil {
		return false, errors.New("sany brace: nil expression")
	}
	hone := f.Tn.Heirs()
	if len(hone) > 1 {
		if hone[1] == nil {
			return false, errors.New("sany brace: nil second heir")
		}
		hone = hone[1].Heirs()
		if f.Tn.IsKind(N_InfixExpr) {
			if len(hone) < 2 || hone[1] == nil || hone[1].image == nil {
				return false, errors.New("sany brace: missing infix image")
			}
			if hone[1].image == r.state.UniqueStringOf("\\in") {
				if f.T == nil {
					return false, errExpressionNilToken
				}
				return false, parserrt.NewBindingRejection(fmt.Sprintf("Form {a \\in b : c \\in d }, at line %d, is not allowed", f.T.Begin.Line), f.T.Begin, nil)
			}
		}
	}
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_20767e4d(r *recognizer, f *FrameBraceCases) (bool, error) {
	f.Kind = N_SetEnumerate
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyBraceCasesAction_b86ecac7(r *recognizer, f *FrameBraceCases) (bool, error) {
	if f.Htn != nil {
		if e := r.state.addHeir(f.Htn); e != nil {
			return false, e
		}
	}
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e = r.state.NewNode(r.state.mn, int(f.Kind), sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
