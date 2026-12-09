// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

const errProofBindingNode supportError = "sany: nil proof binding node"

func sanyNewSymbDecl_ae20c5ea(r *recognizer, _ *FrameNewSymb) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("NEW symbol declaration")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("NEW, CONSTANT, VARIABLE, STATE, ACTION, or TEMPORAL")
	return nil
}
func sanyNewSymbAction_e06f3eda(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_e06f3eda_2(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_e06f3eda_3(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_e06f3eda_4(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_c50d7453(r *recognizer, _ *FrameNewSymb) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("Constant declaration")
	return false, nil
}
func sanyNewSymbAction_f1bda00b(r *recognizer, f *FrameNewSymb) (bool, error) {
	if f.Tn == nil {
		return false, errProofBindingNode
	}
	f.HasArgs = len(f.Tn.Heirs()) > 1
	return false, r.state.addHeir(f.Tn)
}
func sanyNewSymbAction_7a35e3e9(r *recognizer, f *FrameNewSymb) (bool, error) {
	if f.HasArgs {
		if f.Tn == nil {
			return false, errProofBindingNode
		}
		return false, reject("declared symbol with arguments before \\in at " + f.Tn.Location().String())
	}
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("Expression")
	return false, nil
}
func sanyNewSymbAction_c7efbcfe(r *recognizer, f *FrameNewSymb) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyNewSymbAction_c7efbcfe_2(r *recognizer, f *FrameNewSymb) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyNewSymbAction_58951fa3(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_ffa72405(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyNewSymbAction_7c987f79(r *recognizer, f *FrameNewSymb) (bool, error) {
	sn := make([]*SyntaxTreeNode, 1)
	sn[0] = f.Tn
	n, e := r.state.NewNode(r.state.mn, N_IdentDecl, sn)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_943246b3(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyNewSymbAction_2d7964b1(r *recognizer, f *FrameNewSymb) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("Declaration")
	return false, nil
}
func sanyNewSymbAction_b8dc14e5(r *recognizer, f *FrameNewSymb) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyNewSymbAction_b8dc14e5_2(r *recognizer, f *FrameNewSymb) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyNewSymbAction_ccc306db(r *recognizer, f *FrameNewSymb) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_NewSymb, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
