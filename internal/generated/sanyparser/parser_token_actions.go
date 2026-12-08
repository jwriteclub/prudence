// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation,
// distributed under the MIT license. See NOTICE.
// Source SHA-256: bfc981f31c205333f478b773ab108159b5e2d339b659d33b0f920d56ebf4253d
package generated

import (
	"errors"
	"github.com/jwriteclub/prudence/internal/lexer"
)

// Each no-op declaration contains only the uninitialized Java local Token t.
func sanyPrefixOpTokenDecl_50e308dd(*recognizer, *FramePrefixOpToken) error     { return nil }
func sanyNEPrefixOpTokenDecl_50e308dd(*recognizer, *FrameNEPrefixOpToken) error { return nil }
func sanyInfixOpTokenDecl_50e308dd(*recognizer, *FrameInfixOpToken) error       { return nil }
func sanyPostfixOpTokenDecl_e7ca9a7a(*recognizer, *FramePostfixOpToken) error   { return nil }
func sanyPrefixOpDecl_50e308dd(*recognizer, *FramePrefixOp) error               { return nil }
func sanyNonExpPrefixOpDecl_50e308dd(*recognizer, *FrameNonExpPrefixOp) error   { return nil }
func sanyPostfixOpDecl_50e308dd(*recognizer, *FramePostfixOp) error             { return nil }
func sanyIdentifierDecl_50e308dd(*recognizer, *FrameIdentifier) error           { return nil }

func sanyInfixOpDecl_667e6431(r *recognizer, _ *FrameInfixOp) error {
	return r.state.bpa(r, r.state.UniqueStringOf("Infix Op"))
}
func sanyPrefixOpTokenAction_d768fc4a(_ *recognizer, f *FramePrefixOpToken) (bool, error) {
	f.Result = f.T
	return true, nil
}
func sanyNEPrefixOpTokenAction_d768fc4a(_ *recognizer, f *FrameNEPrefixOpToken) (bool, error) {
	f.Result = f.T
	return true, nil
}
func sanyInfixOpTokenAction_d768fc4a(_ *recognizer, f *FrameInfixOpToken) (bool, error) {
	f.Result = f.T
	return true, nil
}
func sanyPostfixOpTokenAction_d768fc4a(_ *recognizer, f *FramePostfixOpToken) (bool, error) {
	f.Result = f.T
	return true, nil
}

// lookupImageOperator evaluates the Java t.image dereference before lookup.
// It deliberately does not change lastOp on error.
func (ctx *SupportContext) lookupImageOperator(t *lexer.Token) (*Operator, error) {
	if t == nil {
		return nil, errors.New("sany: nil operator token")
	}
	return ctx.LookupOperator(ctx.UniqueStringOfUnits(tokenUnits(t)))
}
func sanyPrefixOpAction_2a6c7f29(r *recognizer, f *FramePrefixOp) (bool, error) {
	op, err := r.state.lookupImageOperator(f.T)
	if err != nil {
		return false, err
	}
	r.state.lastOp = op
	n, err := r.state.NewTokenNodeKind(r.state.mn, N_PrefixOp, f.T)
	if err != nil {
		return false, err
	}
	f.Result = n
	return true, nil
}
func sanyNonExpPrefixOpAction_386187cd(r *recognizer, f *FrameNonExpPrefixOp) (bool, error) {
	op, err := r.state.lookupImageOperator(f.T)
	if err != nil {
		return false, err
	}
	r.state.lastOp = op
	n, err := r.state.NewTokenNodeKind(r.state.mn, N_NonExpPrefixOp, f.T)
	if err != nil {
		return false, err
	}
	f.Result = n
	return true, nil
}
func sanyInfixOpAction_921c3c2f(r *recognizer, f *FrameInfixOp) (bool, error) {
	op, err := r.state.lookupImageOperator(f.T)
	if err != nil {
		return false, err
	}
	r.state.lastOp = op
	if err = r.state.epa(); err != nil {
		return false, err
	}
	n, err := r.state.NewTokenNodeKind(r.state.mn, N_InfixOp, f.T)
	if err != nil {
		return false, err
	}
	f.Result = n
	return true, nil
}
func sanyPostfixOpAction_bbdad862(r *recognizer, f *FramePostfixOp) (bool, error) {
	op, err := r.state.lookupImageOperator(f.T)
	if err != nil {
		return false, err
	}
	r.state.lastOp = op
	n, err := r.state.NewTokenNodeKind(r.state.mn, N_PostfixOp, f.T)
	if err != nil {
		return false, err
	}
	f.Result = n
	return true, nil
}
func sanyIdentifierAction_3d312155(r *recognizer, f *FrameIdentifier) (bool, error) {
	n, err := r.state.NewTokenNode(r.state.mn, f.T)
	if err != nil {
		return false, err
	}
	f.Result = n
	return true, nil
}
