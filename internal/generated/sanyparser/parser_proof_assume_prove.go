// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

func sanyAssumeProveDecl_9756b1f2(r *recognizer, _ *FrameAssumeProve) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Assume-Prove"))
}
func sanyAssumeProveAction_c336d77b(r *recognizer, f *FrameAssumeProve) (bool, error) {
	prefix, e := r.state.NewNode(r.state.mn, N_IdPrefix, make([]*SyntaxTreeNode, 0))
	if e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_GeneralId, []*SyntaxTreeNode{prefix, f.Tn})
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyAssumeProveAction_e06f3eda(r *recognizer, f *FrameAssumeProve) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyAssumeProveAction_b8dc14e5(r *recognizer, f *FrameAssumeProve) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyAssumeProveAction_fa9c1ddd(r *recognizer, f *FrameAssumeProve) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Label, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyAssumeProveAction_a6d08d1a(r *recognizer, f *FrameAssumeProve) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("Expression, Declaration, or AssumeProve")
	return false, nil
}
func sanyAssumeProveAhead(r *recognizer) (bool, error) {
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
	if t.Kind == sanyTok_BOXASSUME {
		return true, nil
	}
	t, e = r.Token(2)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind != sanyTok_COLONCOLON {
		return false, nil
	}
	t, e = r.Token(3)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind == sanyTok_ASSUME {
		return true, nil
	}
	t, e = r.Token(3)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == sanyTok_BOXASSUME, nil
}
func sanyAssumeProvePred_971a1d88(r *recognizer) (bool, error)                    { return sanyAssumeProveAhead(r) }
func sanyAssumeProveAction_257c1be9(*recognizer, *FrameAssumeProve) (bool, error) { return false, nil }
func sanyAssumeProveAction_18597ea6(r *recognizer, f *FrameAssumeProve) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("PROVE or `,'")
	return false, nil
}
func sanyAssumeProveAction_a6d08d1a_2(r *recognizer, f *FrameAssumeProve) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("Expression, Declaration, or AssumeProve")
	return false, nil
}
func sanyAssumeProvePred_e857ba8a(r *recognizer) (bool, error) { return sanyAssumeProveAhead(r) }
func sanyAssumeProveAction_18597ea6_2(r *recognizer, f *FrameAssumeProve) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("PROVE or `,'")
	return false, nil
}
func sanyAssumeProveAction_e7d06a14(r *recognizer, f *FrameAssumeProve) (bool, error) {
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
func sanyAssumeProveAction_3f75ef23(r *recognizer, f *FrameAssumeProve) (bool, error) {
	return false, r.state.addHeir(f.Tn)
}
func sanyAssumeProveAction_86ddb86f(r *recognizer, f *FrameAssumeProve) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	f.Sn = sn
	if e = r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_AssumeProve, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
