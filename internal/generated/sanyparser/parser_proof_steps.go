// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

import "github.com/jwriteclub/prudence/internal/lexer"

func sanyCorrectProofStep(r *recognizer, t *lexer.Token, n *SyntaxTreeNode, message string) error {
	ok, e := r.state.ProofState.CorrectLevel(t)
	if e != nil {
		return e
	}
	if !ok {
		return reject(n.Location().String() + message)
	}
	if t.Kind == sanyTok_ProofImplicitStepLexeme || t.Kind == tokenProofStepLexeme || t.Kind == tokenProofStepDotLexeme {
		n.originalImage = n.image
		u, e := r.state.ProofState.CorrectedStepNum(t)
		if e != nil {
			return e
		}
		n.image = u
	}
	return nil
}
func sanyQEDStepDecl_5218fa14(r *recognizer, f *FrameQEDStep) error {
	f.Level = -1
	if e := r.state.bpa(r, r.state.UniqueStringOf("QED step")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("Step number")
	return nil
}
func sanyQEDStepAction_81459c5d(r *recognizer, f *FrameQEDStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	if e = sanyCorrectProofStep(r, f.T, f.Tn, ": QED step's number has bad level."); e != nil {
		return false, e
	}
	if e = r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("QED")
	return false, nil
}
func sanyQEDStepAction_82461997(r *recognizer, f *FrameQEDStep) (bool, error) {
	f.Sn = make([]*SyntaxTreeNode, 1)
	store := sanyNodeSlot(f.Sn, 0)
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = store(n); e != nil {
		return false, e
	}
	n, e = r.state.NewNode(r.state.mn, N_QEDStep, f.Sn)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyQEDStepPred_a2a3c6e4(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	return r.state.ProofState.BeginsProof(t)
}
func sanyQEDStepAction_752bb3b6(r *recognizer, f *FrameQEDStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyQEDStepAction_8b994dc0(r *recognizer, f *FrameQEDStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_ProofStep, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyStepDecl_02087b1d(r *recognizer, f *FrameStep) error {
	f.T = nil
	f.Tn = nil
	f.MayHaveProof = false
	if e := r.state.bpa(r, r.state.UniqueStringOf("Step")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("Step number")
	return nil
}
func sanyStepAction_6533590d(r *recognizer, f *FrameStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	f.Tn = n
	if e = sanyCorrectProofStep(r, f.T, f.Tn, ": step's number has bad level."); e != nil {
		return false, e
	}
	if e = r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("proof step")
	return false, nil
}
func sanyStepPred_65861a2c(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind == sanyTok_USE {
		return true, nil
	}
	t, e = r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == sanyTok_HIDE, nil
}
func sanyStepAction_d6d7e522(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepPred_d412d0fb(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == sanyTok_INSTANCE, nil
}
func sanyStepAction_d6d7e522_2(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepPred_fe7def29(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind == tokenDEFBREAK {
		return true, nil
	}
	t, e = r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == sanyTok_DEFINE, nil
}
func sanyStepAction_d6d7e522_3(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepAction_d6d7e522_4(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepAction_d6d7e522_5(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepAction_d6d7e522_6(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepAction_8c4ea602(r *recognizer, f *FrameStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	f.MayHaveProof = true
	return false, nil
}
func sanyStepAction_8c4ea602_2(r *recognizer, f *FrameStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	f.MayHaveProof = true
	return false, nil
}
func sanyStepAction_d83fb21f(r *recognizer, f *FrameStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	f.MayHaveProof = true
	return false, nil
}
func sanyStepPred_a2a3c6e4(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	return r.state.ProofState.BeginsProof(t)
}
func sanyStepAction_7d6f1511(_ *recognizer, f *FrameStep) (bool, error) {
	if !f.MayHaveProof {
		if f.Tn == nil {
			return false, errProofBindingToken
		}
		return false, reject(f.Tn.Location().String() + ": proof of step that does not take a proof.")
	}
	return false, nil
}
func sanyStepAction_752bb3b6(r *recognizer, f *FrameStep) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyStepAction_0caa0830(r *recognizer, f *FrameStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_ProofStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
