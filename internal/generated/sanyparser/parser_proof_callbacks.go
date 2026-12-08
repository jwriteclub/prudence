// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

const errProofBindingToken supportError = "sany: nil proof predicate token"

func sanyStepStartTokenDecl_9745cc54(r *recognizer, f *FrameStepStartToken) error { return nil }
func sanyStepStartTokenAction_a1b09d17(r *recognizer, f *FrameStepStartToken) (bool, error) {
	f.Result = f.T
	return true, nil
}
func sanyDefStepDecl_0d8f624f(r *recognizer, f *FrameDefStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("DefStep"))
}
func sanyDefStepAction_943246b3(r *recognizer, f *FrameDefStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyDefStepAction_752bb3b6(r *recognizer, f *FrameDefStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyDefStepAction_7a68ab60(r *recognizer, f *FrameDefStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_DefStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyHaveStepDecl_68515cda(r *recognizer, f *FrameHaveStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("HaveStep"))
}
func sanyHaveStepAction_cd1dd2ee(r *recognizer, f *FrameHaveStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression")
	return false, nil
}
func sanyHaveStepAction_8196fad8(r *recognizer, f *FrameHaveStep) (bool, error) {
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
	n, e := r.state.NewNode(r.state.mn, N_HaveStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyTakeStepDecl_e7b47af8(r *recognizer, f *FrameTakeStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("TakeStep"))
}
func sanyTakeStepAction_423cc99c(r *recognizer, f *FrameTakeStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier")
	return false, nil
}
func sanyTakeStepAction_28aafb72(r *recognizer, f *FrameTakeStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or step")
	return false, nil
}
func sanyTakeStepAction_9b9a795e(r *recognizer, f *FrameTakeStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier or tuple of identifiers")
	return false, nil
}
func sanyTakeStepAction_b3e12e44(r *recognizer, f *FrameTakeStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or proof step")
	return false, nil
}
func sanyTakeStepAction_1bb44749(r *recognizer, f *FrameTakeStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or proof step")
	return false, nil
}
func sanyTakeStepAction_007b4fbf(r *recognizer, f *FrameTakeStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier")
	return false, nil
}
func sanyTakeStepAction_b3e12e44_2(r *recognizer, f *FrameTakeStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or proof step")
	return false, nil
}
func sanyTakeStepAction_aaf453eb(r *recognizer, f *FrameTakeStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_TakeStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyWitnessStepDecl_12d2ff61(r *recognizer, f *FrameWitnessStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("WitnessStep"))
}
func sanyWitnessStepAction_f5cea7d5(r *recognizer, f *FrameWitnessStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression")
	return false, nil
}
func sanyWitnessStepAction_752bb3b6(r *recognizer, f *FrameWitnessStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyWitnessStepAction_8aafbe12(r *recognizer, f *FrameWitnessStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression")
	return false, nil
}
func sanyWitnessStepAction_bd8c5f6a(r *recognizer, f *FrameWitnessStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or colon")
	return false, nil
}
func sanyWitnessStepAction_9f5a2808(r *recognizer, f *FrameWitnessStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_WitnessStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyPickStepDecl_458d4a72(r *recognizer, f *FramePickStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("PickStep"))
}
func sanyPickStepAction_77fb7e75(r *recognizer, f *FramePickStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier")
	return false, nil
}
func sanyPickStepAction_c36bdb7f(r *recognizer, f *FramePickStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma, or colon")
	return false, nil
}
func sanyPickStepAction_908aaec9(r *recognizer, f *FramePickStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier")
	return false, nil
}
func sanyPickStepAction_bd8c5f6a(r *recognizer, f *FramePickStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or colon")
	return false, nil
}
func sanyPickStepAction_57b21ec9(r *recognizer, f *FramePickStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or colon")
	return false, nil
}
func sanyPickStepAction_7ccd6043(r *recognizer, f *FramePickStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("identifier or tuple of identifiers")
	return false, nil
}
func sanyPickStepAction_bd8c5f6a_2(r *recognizer, f *FramePickStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("comma or colon")
	return false, nil
}
func sanyPickStepAction_0457115e(r *recognizer, f *FramePickStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression")
	return false, nil
}
func sanyPickStepAction_752bb3b6(r *recognizer, f *FramePickStep) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyPickStepAction_b2ddc719(r *recognizer, f *FramePickStep) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_PickStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyCaseStepDecl_7fedaac4(r *recognizer, f *FrameCaseStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("CaseStep"))
}
func sanyCaseStepAction_cd1dd2ee(r *recognizer, f *FrameCaseStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression")
	return false, nil
}
func sanyCaseStepAction_8744683a(r *recognizer, f *FrameCaseStep) (bool, error) {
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
	n, e := r.state.NewNode(r.state.mn, N_CaseStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyAssertStepDecl_6637fcf0(r *recognizer, f *FrameAssertStep) error {
	f.T = nil
	f.Tn = nil
	return r.state.bpa(r, r.state.UniqueStringOf("AssertStep"))
}
func sanyAssertStepAction_2a579987(r *recognizer, f *FrameAssertStep) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("expression or ASSUME/PROVE")
	return false, nil
}
func sanyAssertStepPred_111830c7(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind == sanyTok_ASSUME {
		return true, nil
	}
	t, e = r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == sanyTok_BOXASSUME, nil
}
func sanyAssertStepAction_2f691df6(r *recognizer, f *FrameAssertStep) (bool, error) {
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
	n, e := r.state.NewNode(r.state.mn, N_AssertStep, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
