// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
package generated

func sanyProofDecl_315fd04a(r *recognizer, f *FrameProof) error {
	f.T = nil
	f.T0 = nil
	if e := r.state.ProofState.Push(); e != nil {
		return e
	}
	return r.state.bpa(r, r.state.UniqueStringOf("Proof"))
}
func sanyProofPred_7aee9bd4(r *recognizer) (bool, error) {
	t, e := r.Token(1)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	if t.Kind == tokenBy {
		return true, nil
	}
	t, e = r.Token(2)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind == tokenBy, nil
}
func sanyProofAction_5f2b039f(r *recognizer, f *FrameProof) (bool, error) {
	var sn []*SyntaxTreeNode
	if f.T0 != nil {
		sn = make([]*SyntaxTreeNode, 2)
		n, e := r.state.NewTokenNode(r.state.mn, f.T0)
		if e != nil {
			return false, e
		}
		sn[0] = n
		n, e = r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		sn[1] = n
	} else {
		sn = make([]*SyntaxTreeNode, 1)
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		sn[0] = n
	}
	n, e := r.state.NewNode(r.state.mn, N_TerminalProof, sn)
	if e != nil {
		return false, e
	}
	f.Tn = n
	return false, nil
}
func sanyProofAction_587fdd5c(r *recognizer, f *FrameProof) (bool, error) {
	n, e := r.state.NewTokenNode(r.state.mn, f.T)
	if e != nil {
		return false, e
	}
	return false, r.state.addHeir(n)
}
func sanyProofPred_10bd9865(r *recognizer) (bool, error) {
	t, e := r.Token(2)
	if e != nil {
		return false, e
	}
	if t == nil {
		return false, errProofBindingToken
	}
	return t.Kind != sanyTok_QED, nil
}
func sanyProofAction_f96ea668(r *recognizer, f *FrameProof) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("a proof step")
	return false, nil
}
func sanyProofAction_766845fc(r *recognizer, f *FrameProof) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Proof, sn)
	if e != nil {
		return false, e
	}
	f.Tn = n
	level, e := r.state.ProofState.Get()
	if e != nil {
		return false, e
	}
	f.Tn.SetProofLevel(level)
	return false, nil
}
func sanyProofAction_790abdb8(r *recognizer, f *FrameProof) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	if e := r.state.ProofState.Pop(); e != nil {
		return false, e
	}
	f.Result = f.Tn
	return true, nil
}
