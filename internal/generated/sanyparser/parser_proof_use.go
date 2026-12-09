// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

func sanyUseOrHideOrByDecl_006e09e7(r *recognizer, f *FrameUseOrHideOrBy) error {
	f.Kind = int32(N_UseOrHide)
	return r.state.bpa(r, r.state.UniqueStringOf("UseOrHideOrBy"))
}
func sanyUseOrHideOrByAction_0d1906ed(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_75e57e8d(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	f.Kind = int32(N_TerminalProof)
	return false, nil
}
func sanyUseOrHideOrByAction_587fdd5c(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_0d1906ed_2(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_587fdd5c_2(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_0d1906ed_3(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_587fdd5c_3(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_b8bd6316(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("an expression, `MODULE' or `DEF'")
	return false, nil
}
func sanyUseOrHideOrByAction_3dc4960f(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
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
func sanyUseOrHideOrByAction_068bd727(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_b8dc14e5(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_565808f0(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("MODULE or expression")
	return false, nil
}
func sanyUseOrHideOrByAction_3351f8aa(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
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
func sanyUseOrHideOrByAction_068bd727_2(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_b8dc14e5_2(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_0b8347d5(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if f.Kind == int32(N_TerminalProof) {
		r.state.expecting = r.state.UniqueStringOf("comma, DEF, or [.]")
	} else {
		r.state.expecting = r.state.UniqueStringOf("comma, DEF, or proof step")
	}
	return false, nil
}
func sanyUseOrHideOrByAction_88316b10(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("MODULE or expression")
	return false, nil
}
func sanyUseOrHideOrByAction_2d20baad(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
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
func sanyUseOrHideOrByAction_068bd727_3(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_b8dc14e5_3(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_73dc1473(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	if e = r.state.addHeir(n); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("MODULE or expression")
	return false, nil
}
func sanyUseOrHideOrByAction_3351f8aa_2(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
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
func sanyUseOrHideOrByAction_068bd727_4(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_b8dc14e5_4(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyUseOrHideOrByAction_8553f48d(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if f.Kind == int32(N_TerminalProof) {
		r.state.expecting = r.state.UniqueStringOf("comma or [.]")
	} else {
		r.state.expecting = r.state.UniqueStringOf("comma or proof step")
	}
	return false, nil
}
func sanyUseOrHideOrByAction_181e9a29(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
	if f.Kind == int32(N_TerminalProof) {
		r.state.expecting = r.state.UniqueStringOf("[.]")
	}
	return false, nil
}
func sanyUseOrHideOrByAction_d1a2f1db(r *recognizer, f *FrameUseOrHideOrBy) (bool, error) {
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
