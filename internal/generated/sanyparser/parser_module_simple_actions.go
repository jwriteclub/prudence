// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0
// Derived from tla+.jj, Copyright (c) 2003 Compaq Corporation, MIT license; see NOTICE.
package generated

func sanyRecursiveDecl_8bf65726(r *recognizer, f *FrameRecursive) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Recursive")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("RECURSIVE")
	return nil
}
func sanyRecursiveAction_a2abedb8(r *recognizer, f *FrameRecursive) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier, operator or _")
	return false, nil
}
func sanyRecursiveAction_c7bdba04(r *recognizer, f *FrameRecursive) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf(",")
	return false, nil
}
func sanyRecursiveAction_00eead9e(r *recognizer, f *FrameRecursive) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier, operator or _")
	return false, nil
}
func sanyRecursiveAction_20658179(r *recognizer, f *FrameRecursive) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("`,' or `)'")
	return false, nil
}
func sanyRecursiveAction_afeb7302(r *recognizer, f *FrameRecursive) (bool, error) {
	{
		v, e := r.state.getLastHeirs(r.c.Check)
		if e != nil {
			return false, e
		}
		f.Sn = v
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_Recursive, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyConstantDeclarationItemsDecl_1a38be4f(r *recognizer, f *FrameConstantDeclarationItems) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Constant declaration items")); e != nil {
		return e
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier, _ or prefix op")
	return nil
}
func sanyConstantDeclarationItemsAction_f20a1f8a(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	f.Kind = int32(N_IdentDecl)
	r.state.expecting = r.state.UniqueStringOf("(, comma, or Module Body")
	return false, nil
}
func sanyConstantDeclarationItemsAction_4acf93b5(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("_")
	return false, nil
}
func sanyConstantDeclarationItemsAction_6262d5e5(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("comma or )")
	return false, nil
}
func sanyConstantDeclarationItemsAction_4acf93b5_2(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("_")
	return false, nil
}
func sanyConstantDeclarationItemsAction_6262d5e5_2(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("comma or )")
	return false, nil
}
func sanyConstantDeclarationItemsAction_cb649d18(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_1cb70d22(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("_")
	f.Kind = int32(N_PrefixDecl)
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_cb649d18_2(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_75755fce(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("prefix or postfix operator")
	return false, nil
}
func sanyConstantDeclarationItemsAction_e3954abe(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("_")
	f.Kind = int32(N_InfixDecl)
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_cb649d18_3(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_7326b44e(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	f.Kind = int32(N_PostfixDecl)
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyConstantDeclarationItemsAction_580caf15(r *recognizer, f *FrameConstantDeclarationItems) (bool, error) {
	{
		v, e := r.state.getLastHeirs(r.c.Check)
		if e != nil {
			return false, e
		}
		f.Sn = v
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, int(f.Kind), f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyIdentifierTupleDecl_b8006f13(r *recognizer, f *FrameIdentifierTuple) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Identifier tuple")); e != nil {
		return e
	}
	return nil
}
func sanyIdentifierTupleAction_84275838(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier or >>")
	return false, nil
}
func sanyIdentifierTupleAction_2d78a7e5(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or >>")
	return false, nil
}
func sanyIdentifierTupleAction_8659eec5(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or >>")
	return false, nil
}
func sanyIdentifierTupleAction_2d78a7e5_2(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or >>")
	return false, nil
}
func sanyIdentifierTupleAction_1a96508e(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyIdentifierTupleAction_f77d1260(r *recognizer, f *FrameIdentifierTuple) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_IdentifierTuple, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyIdentLHSDecl_cc4367f3(r *recognizer, f *FrameIdentLHS) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Identifier LHS")); e != nil {
		return e
	}
	return nil
}
func sanyIdentLHSAction_a1dfbceb(r *recognizer, f *FrameIdentLHS) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("( or ==")
	return false, nil
}
func sanyIdentLHSAction_7d9c3bd1(r *recognizer, f *FrameIdentLHS) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier Declaration, prefix op, _ or )")
	return false, nil
}
func sanyIdentLHSAction_a2aeb33a(r *recognizer, f *FrameIdentLHS) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or )")
	return false, nil
}
func sanyIdentLHSAction_a9813e7f(r *recognizer, f *FrameIdentLHS) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier Declaration, prefix op or _")
	return false, nil
}
func sanyIdentLHSAction_a2aeb33a_2(r *recognizer, f *FrameIdentLHS) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or )")
	return false, nil
}
func sanyIdentLHSAction_1a96508e(r *recognizer, f *FrameIdentLHS) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyIdentLHSAction_9dcd3b24(r *recognizer, f *FrameIdentLHS) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_IdentLHS, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyIdentDeclDecl_7967f3d2(r *recognizer, f *FrameIdentDecl) error {
	if e := r.state.bpa(r, r.state.UniqueStringOf("Identifier Declation")); e != nil {
		return e
	}
	return nil
}
func sanyIdentDeclAction_ca229e14(r *recognizer, f *FrameIdentDecl) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("( or ...")
	return false, nil
}
func sanyIdentDeclAction_2a2ccdeb(r *recognizer, f *FrameIdentDecl) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("_")
	return false, nil
}
func sanyIdentDeclAction_f351254f(r *recognizer, f *FrameIdentDecl) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or )")
	return false, nil
}
func sanyIdentDeclAction_2a2ccdeb_2(r *recognizer, f *FrameIdentDecl) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("_")
	return false, nil
}
func sanyIdentDeclAction_f351254f_2(r *recognizer, f *FrameIdentDecl) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or )")
	return false, nil
}
func sanyIdentDeclAction_1a96508e(r *recognizer, f *FrameIdentDecl) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyIdentDeclAction_70f2d779(r *recognizer, f *FrameIdentDecl) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_IdentDecl, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyPrefixLHSDecl_7f36593f(r *recognizer, f *FramePrefixLHS) error {
	f.Sn = make([]*SyntaxTreeNode, 2)
	if e := r.state.bpa(r, r.state.UniqueStringOf("Prefix LHS")); e != nil {
		return e
	}
	return nil
}
func sanyPrefixLHSAction_f8111751(r *recognizer, f *FramePrefixLHS) (bool, error) {
	{
		store := sanyNodeSlot(f.Sn, 0)
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = store(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyPrefixLHSAction_225da3ed(r *recognizer, f *FramePrefixLHS) (bool, error) {
	if e := sanyNodeSlot(f.Sn, 1)(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyPrefixLHSAction_8c76e75d(r *recognizer, f *FramePrefixLHS) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_PrefixLHS, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyInfixLHSDecl_3561a346(r *recognizer, f *FrameInfixLHS) error {
	f.Sn = make([]*SyntaxTreeNode, 3)
	if e := r.state.bpa(r, r.state.UniqueStringOf("Infix LHS")); e != nil {
		return e
	}
	return nil
}
func sanyInfixLHSAction_4d838c6f(r *recognizer, f *FrameInfixLHS) (bool, error) {
	if e := sanyNodeSlot(f.Sn, 0)(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyInfixLHSAction_02b74299(r *recognizer, f *FrameInfixLHS) (bool, error) {
	{
		store := sanyNodeSlot(f.Sn, 1)
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = store(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyInfixLHSAction_1536684a(r *recognizer, f *FrameInfixLHS) (bool, error) {
	if e := sanyNodeSlot(f.Sn, 2)(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyInfixLHSAction_568e9005(r *recognizer, f *FrameInfixLHS) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_InfixLHS, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyPostfixLHSDecl_e3961a94(r *recognizer, f *FramePostfixLHS) error {
	f.Sn = make([]*SyntaxTreeNode, 2)
	if e := r.state.bpa(r, r.state.UniqueStringOf("Postfix LHS")); e != nil {
		return e
	}
	return nil
}
func sanyPostfixLHSAction_4d838c6f(r *recognizer, f *FramePostfixLHS) (bool, error) {
	if e := sanyNodeSlot(f.Sn, 0)(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyPostfixLHSAction_02b74299(r *recognizer, f *FramePostfixLHS) (bool, error) {
	{
		store := sanyNodeSlot(f.Sn, 1)
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = store(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyPostfixLHSAction_5cc9e7bd(r *recognizer, f *FramePostfixLHS) (bool, error) {
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNode(r.state.mn, N_PostfixLHS, f.Sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
func sanyOperatorOrFunctionDefinitionDecl_7a760abc(r *recognizer, f *FrameOperatorOrFunctionDefinition) error {
	f.Zn = nil
	if e := r.state.bpa(r, r.state.UniqueStringOf("Definition")); e != nil {
		return e
	}
	f.Kind = 0
	return nil
}
func sanyOperatorOrFunctionDefinitionAction_f7830f40(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("LOCAL, Identifier or Operator Symbol")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_a02f9067(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		f.Zn = n
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_f7830f40_2(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("LOCAL, Identifier or Operator Symbol")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_9b295335(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	f.Kind = int32(N_FunctionDefinition)
	r.state.expecting = r.state.UniqueStringOf("[")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_eddeb5c5(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_a624cef8(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("COMMA or ]")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_96b39b6c(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Identifier")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_66abbc3f(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	r.state.expecting = r.state.UniqueStringOf("==")
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_0ff9dba0(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := BelchDEF(r, r.c.Check); e != nil {
		return false, e
	}
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Expression")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23_2(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_b245206b(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("==")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3da04b16(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := BelchDEF(r, r.c.Check); e != nil {
		return false, e
	}
	f.Kind = int32(N_OperatorDefinition)
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Expression")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23_3(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_b245206b_2(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("==")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_7fd8ee2f(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := BelchDEF(r, r.c.Check); e != nil {
		return false, e
	}
	f.Kind = int32(N_OperatorDefinition)
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Expression")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23_4(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_8a25b1b1(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("==")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_6bd63613(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := BelchDEF(r, r.c.Check); e != nil {
		return false, e
	}
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Expression or Instance")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_44152145(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	f.Kind = int32(N_OperatorDefinition)
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_399fc190(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	f.Kind = int32(N_ModuleDefinition)
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23_5(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_8a25b1b1_2(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	r.state.expecting = r.state.UniqueStringOf("==")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_8764348c(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := BelchDEF(r, r.c.Check); e != nil {
		return false, e
	}
	f.Kind = int32(N_OperatorDefinition)
	{
		n, e := r.state.NewTokenNode(r.state.mn, f.T)
		if e != nil {
			return false, e
		}
		if e = r.state.addHeir(n); e != nil {
			return false, e
		}
	}
	r.state.expecting = r.state.UniqueStringOf("Expression")
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_3f75ef23_6(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	if e := r.state.addHeir(f.Tn); e != nil {
		return false, e
	}
	return false, nil
}
func sanyOperatorOrFunctionDefinitionAction_a00cefce(r *recognizer, f *FrameOperatorOrFunctionDefinition) (bool, error) {
	sn, e := r.state.getLastHeirs(r.c.Check)
	if e != nil {
		return false, e
	}
	if e := r.state.epa(); e != nil {
		return false, e
	}
	n, e := r.state.NewNodeOptional(r.state.mn, int(f.Kind), f.Zn, sn)
	if e != nil {
		return false, e
	}
	f.Result = n
	return true, nil
}
