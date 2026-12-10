package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/symbol"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) EditDesc(ctx context.Context, ref descroot.RootRef, spec DescSpec) (descroot.RootPtr, error) {
	return tx.Explicit(ctx, s.transactor, func(ctx context.Context, conn tx.Conn) (descroot.RootPtr, error) {
		root, created, err := s.resolveRoot(ctx, conn, ref)
		if err != nil { return descroot.RootPtr{}, err }

		targetNS := root.DescNS
		if spec.Decl != nil && spec.Decl.DescNS != (uniqsym.ADT{}) {
			targetNS = spec.Decl.DescNS
		}
		namespaceChanged := !targetNS.Equal(root.DescNS)
		if namespaceChanged {
			if _, err := s.rootRepo.GetRecByNS(ctx, conn, targetNS); err == nil {
				return descroot.RootPtr{}, fmt.Errorf("Description namespace already exists: %s", uniqsym.ConvertToString(targetNS))
			} else if !errors.Is(err, descroot.ErrDoesNotExist) {
				return descroot.RootPtr{}, err
			}
			if !created {
				if err := s.rootRepo.TouchPtr(ctx, conn, root.RootPtr); err != nil { return descroot.RootPtr{}, err }
				root.RootPtr.DescRN = root.RootPtr.DescRN.Next()
			}
			if err := s.rootRepo.UpdateDescNS(ctx, conn, root.RootPtr, root.DescNS, targetNS); err != nil { return descroot.RootPtr{}, err }
			root.DescNS = targetNS
		}

		changed := created || namespaceChanged
		if spec.Decl != nil && spec.Decl.Imports != nil {
			if len(spec.Decl.Imports) == 0 { return descroot.RootPtr{}, errors.New("an explicit empty import list is not allowed") }
			changedImports, err := s.replaceImports(ctx, conn, root, targetNS, spec.Decl.Imports)
			if err != nil { return descroot.RootPtr{}, err }
			changed = changed || changedImports
		}
		if spec.Def != nil {
			if spec.Def.Types != nil && len(spec.Def.Types) == 0 { return descroot.RootPtr{}, errors.New("an explicit empty Type collection is not allowed") }
			if spec.Def.Terms != nil && len(spec.Def.Terms) == 0 { return descroot.RootPtr{}, errors.New("an explicit empty Term collection is not allowed") }
			seen := make(map[string]struct{}, len(spec.Def.Types)+len(spec.Def.Terms))
			for _, item := range spec.Def.Types {
				name, ok := typeSpecName(item)
				if !ok { return descroot.RootPtr{}, errors.New("Type Declaration and Definition names must match") }
				key := string(name)
				if _, exists := seen[key]; exists { return descroot.RootPtr{}, fmt.Errorf("duplicate local Type or Term name %q", key) }
				seen[key] = struct{}{}
				mutated, err := s.editType(ctx, conn, root, targetNS, item)
				if err != nil { return descroot.RootPtr{}, err }
				changed = changed || mutated
			}
			for _, item := range spec.Def.Terms {
				name, ok := termSpecName(item)
				if !ok { return descroot.RootPtr{}, errors.New("Term Declaration and Definition names must match") }
				key := string(name)
				if _, exists := seen[key]; exists { return descroot.RootPtr{}, fmt.Errorf("duplicate local Type or Term name %q", key) }
				seen[key] = struct{}{}
				mutated, err := s.editTerm(ctx, conn, root, targetNS, item)
				if err != nil { return descroot.RootPtr{}, err }
				changed = changed || mutated
			}
		}
		if !created && changed && !namespaceChanged {
			if err := s.rootRepo.TouchPtr(ctx, conn, root.RootPtr); err != nil { return descroot.RootPtr{}, err }
			root.RootPtr.DescRN = root.RootPtr.DescRN.Next()
		}
		return root.RootPtr, nil
	})
}

func (s *service) resolveRoot(ctx context.Context, conn tx.Conn, ref descroot.RootRef) (descroot.RootRec, bool, error) {
	if ref.DescNS == (uniqsym.ADT{}) { return descroot.RootRec{}, false, errors.New("Description namespace is empty") }
	root, err := s.rootRepo.GetRecByNS(ctx, conn, ref.DescNS)
	if ref.DescRN == 0 {
		if err == nil { return descroot.RootRec{}, false, descroot.ErrConcurrentModification }
		if !errors.Is(err, descroot.ErrDoesNotExist) { return descroot.RootRec{}, false, err }
		rootPtr := descroot.New()
		root = descroot.RootRec{RootPtr: rootPtr, DescNS: ref.DescNS}
		if err := s.rootRepo.AddRec(ctx, conn, root); err != nil { return descroot.RootRec{}, false, err }
		return root, true, nil
	}
	if err != nil { return descroot.RootRec{}, false, descroot.ErrConcurrentModification }
	if err := root.ValidateRef(ref); err != nil { return descroot.RootRec{}, false, err }
	return root, false, nil
}

func (s *service) replaceImports(ctx context.Context, conn tx.Conn, root descroot.RootRec, namespace uniqsym.ADT, specs []descroot.VarSpec) (bool, error) {
	seen := make(map[string]struct{}, len(specs))
	target := make([]descimp.VarRec, 0, len(specs))
	for _, spec := range specs {
		alias := string(spec.AliasName)
		if alias == "" { return false, errors.New("import alias is empty") }
		if spec.DescNS == (uniqsym.ADT{}) { return false, errors.New("imported Description namespace is empty") }
		if _, ok := seen[alias]; ok { return false, fmt.Errorf("duplicate import alias %q", alias) }
		seen[alias] = struct{}{}
		aliasQN := namespace.New(spec.AliasName)
		if _, err := s.typeRepo.GetTypeByQN(ctx, conn, aliasQN); err == nil {
			return false, fmt.Errorf("import alias %q conflicts with a local Type", alias)
		} else if !errors.Is(err, desctype.ErrTypeMissing) { return false, err }
		if _, err := s.termRepo.GetTermByQN(ctx, conn, aliasQN); err == nil {
			return false, fmt.Errorf("import alias %q conflicts with a local Term", alias)
		} else if !errors.Is(err, descterm.ErrTermMissing) { return false, err }
		importee, err := s.rootRepo.GetRecByNS(ctx, conn, spec.DescNS)
		if err != nil { return false, fmt.Errorf("resolve imported Description %s: %w", uniqsym.ConvertToString(spec.DescNS), err) }
		if importee.RootPtr.DescID == root.RootPtr.DescID { return false, errors.New("a Description cannot import itself") }
		nested, err := s.importRepo.GetVarRecsByImporter(ctx, conn, importee.RootPtr)
		if err != nil { return false, err }
		if len(nested) != 0 { return false, errors.New("transitive and cyclic Description imports are not supported") }
		target = append(target, descimp.VarRec{
			ImportID: identity.New(), ImporterPtr: root.RootPtr, ImporteePtr: importee.RootPtr,
			DescNS: importee.DescNS, AliasQN: aliasQN,
		})
	}
	current, err := s.importRepo.GetVarRecsByImporter(ctx, conn, root.RootPtr)
	if err != nil { return false, err }
	if sameImports(current, target) { return false, nil }
	if err := s.importRepo.ReplaceVarRecs(ctx, conn, root.RootPtr, target); err != nil { return false, err }
	return true, nil
}

func sameImports(a, b []descimp.VarRec) bool {
	if len(a) != len(b) { return false }
	byAlias := make(map[string]identity.ADT, len(a))
	for _, rec := range a { byAlias[uniqsym.ConvertToString(rec.AliasQN)] = rec.ImporteePtr.DescID }
	for _, rec := range b {
		id, ok := byAlias[uniqsym.ConvertToString(rec.AliasQN)]
		if !ok || id != rec.ImporteePtr.DescID { return false }
	}
	return true
}

func (s *service) editType(ctx context.Context, conn tx.Conn, root descroot.RootRec, namespace uniqsym.ADT, spec TypeSpec) (bool, error) {
	name, ok := typeSpecName(spec)
	if !ok { return false, errors.New("Type edit has neither Declaration nor Definition") }
	if err := s.ensureNameDoesNotShadowAlias(ctx, conn, root, name); err != nil { return false, err }
	qn := descroot.TypeQN(namespace, name)
	if _, err := s.termRepo.GetTermByQN(ctx, conn, qn); err == nil { return false, fmt.Errorf("Type and Term names must be unique: %s", uniqsym.ConvertToString(qn)) } else if !errors.Is(err, descterm.ErrTermMissing) { return false, err }
	rec, err := s.typeRepo.GetTypeByQN(ctx, conn, qn)
	missing := errors.Is(err, desctype.ErrTypeMissing)
	if err != nil && !missing { return false, err }
	if missing {
		rec = desctype.TypeRec{RootPtr: root.RootPtr, TypeID: identity.New(), TypeQN: qn, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
		if err := s.typeRepo.AddType(ctx, conn, rec); err != nil { return false, err }
	}
	changed := missing
	if spec.Decl != nil {
		sigRec, err := typesig.ConvertSpecToRec(*spec.Decl)
		if err != nil { return false, err }
		ck, _, err := typesig.ContentKey(sigRec.TypeName, sigRec.Vars)
		if err != nil { return false, err }
		if rec.SigCK.IsEmpty() || rec.SigCK.Get() != ck {
			if err := s.typeSigRepo.AddSig(ctx, conn, ck, sigRec); err != nil { return false, err }
			if err := s.typeDecRepo.SaveDec(ctx, conn, desctype.DecRec{TypePtr: desctype.TypePtr{RootPtr: root.RootPtr, TypeID: rec.TypeID}, TypeQN: qn, SigCK: ck}); err != nil { return false, err }
			changed = true
		}
	}
	if spec.Def != nil {
		exprRec, err := desctype.ConvertSpecToRec(spec.Def.TypeExpr)
		if err != nil { return false, err }
		if exprRec == nil { return false, errors.New("Type Definition expression is empty") }
		ck := exprRec.Key()
		if rec.ExprCK.IsEmpty() || rec.ExprCK.Get() != ck {
			if err := s.typeExprRepo.AddExpr(ctx, conn, spec.Def.TypeExpr); err != nil { return false, err }
			if err := s.typeDefRepo.SaveDef(ctx, conn, desctype.DefRec{TypePtr: desctype.TypePtr{RootPtr: root.RootPtr, TypeID: rec.TypeID}, TypeQN: qn, ExprCK: ck}); err != nil { return false, err }
			changed = true
		}
	}
	return changed, nil
}

func typeSpecName(spec TypeSpec) (symbol.ADT, bool) {
	if spec.Decl != nil && spec.Def != nil {
		if spec.Decl.TypeName != spec.Def.TypeName { return symbol.Zero, false }
		return spec.Decl.TypeName, spec.Decl.TypeName != symbol.Zero
	}
	if spec.Decl != nil { return spec.Decl.TypeName, spec.Decl.TypeName != symbol.Zero }
	if spec.Def != nil { return spec.Def.TypeName, spec.Def.TypeName != symbol.Zero }
	return symbol.Zero, false
}

func (s *service) editTerm(ctx context.Context, conn tx.Conn, root descroot.RootRec, namespace uniqsym.ADT, spec TermSpec) (bool, error) {
	name, ok := termSpecName(spec)
	if !ok { return false, errors.New("Term edit has neither Declaration nor Definition") }
	if err := s.ensureNameDoesNotShadowAlias(ctx, conn, root, name); err != nil { return false, err }
	qn := namespace.New(name)
	if _, err := s.typeRepo.GetTypeByQN(ctx, conn, qn); err == nil { return false, fmt.Errorf("Type and Term names must be unique: %s", uniqsym.ConvertToString(qn)) } else if !errors.Is(err, desctype.ErrTypeMissing) { return false, err }
	rec, err := s.termRepo.GetTermByQN(ctx, conn, qn)
	missing := errors.Is(err, descterm.ErrTermMissing)
	if err != nil && !missing { return false, err }
	if missing {
		rec = descterm.TermRec{TermPtr: descterm.TermPtr{RootPtr: root.RootPtr, TermID: identity.New()}, TermQN: qn, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
		if err := s.termRepo.AddTerm(ctx, conn, rec); err != nil { return false, err }
	}
	changed := missing
	if spec.Decl != nil {
		sigRec, err := s.resolveTermSig(ctx, conn, root, namespace, *spec.Decl)
		if err != nil { return false, err }
		ck, _, err := termsig.ContentKey(sigRec.TermName, sigRec.ValExprs, sigRec.ContExpr)
		if err != nil { return false, err }
		if rec.SigCK.IsEmpty() || rec.SigCK.Get() != ck {
			if err := s.termSigRepo.AddSig(ctx, conn, ck, sigRec); err != nil { return false, err }
			if err := s.termDecRepo.SaveDec(ctx, conn, descterm.DecRec{TermPtr: descterm.TermPtr{RootPtr: root.RootPtr, TermID: rec.TermID}, TermQN: qn, SigCK: ck}); err != nil { return false, err }
			changed = true
		}
	}
	if spec.Def != nil {
		exprRec, err := descterm.ConvertSpecToRec(spec.Def.TermExpr)
		if err != nil { return false, err }
		if exprRec == nil { return false, errors.New("Term Definition expression is empty") }
		ck := exprRec.ContentKey()
		if rec.ExprCK.IsEmpty() || rec.ExprCK.Get() != ck {
			if err := s.termExprRepo.AddExpr(ctx, conn, spec.Def.TermExpr); err != nil { return false, err }
			if err := s.termDefRepo.SaveDef(ctx, conn, descterm.DefRec{TermPtr: descterm.TermPtr{RootPtr: root.RootPtr, TermID: rec.TermID}, TermQN: qn, ExprCK: ck}); err != nil { return false, err }
			changed = true
		}
	}
	return changed, nil
}

func termSpecName(spec TermSpec) (symbol.ADT, bool) {
	if spec.Decl != nil && spec.Def != nil {
		if spec.Decl.TermName != spec.Def.TermName { return symbol.Zero, false }
		return spec.Decl.TermName, spec.Decl.TermName != symbol.Zero
	}
	if spec.Decl != nil { return spec.Decl.TermName, spec.Decl.TermName != symbol.Zero }
	if spec.Def != nil { return spec.Def.TermName, spec.Def.TermName != symbol.Zero }
	return symbol.Zero, false
}

func (s *service) resolveTermSig(ctx context.Context, conn tx.Conn, root descroot.RootRec, namespace uniqsym.ADT, spec termsig.SigSpec) (termsig.SigRec, error) {
	resolve := func(ref qualsym.ADT) (termvar.VarRec, error) {
		scope := root
		scope.DescNS = namespace
		if qualifier := ref.Qualifier(); qualifier != symbol.Zero {
			alias := namespace.New(qualifier)
			importee, err := s.importRepo.GetImporteeRootRecByAliasQN(ctx, conn, alias)
			if err != nil { return termvar.VarRec{}, err }
			scope = importee
		}
		typeQN := descroot.TypeQN(scope.DescNS, ref.Name())
		typeRec, err := s.typeRepo.GetTypeByQN(ctx, conn, typeQN)
		if err != nil || typeRec.DescID != scope.RootPtr.DescID || typeRec.ExprCK.IsEmpty() {
			return termvar.VarRec{}, fmt.Errorf("Type Definition does not exist or is not imported: %s", uniqsym.ConvertToString(typeQN))
		}
		return termvar.VarRec{TypeID: typeRec.TypeID, ChnlPH: symbol.Zero, ExprCK: typeRec.ExprCK.Get()}, nil
	}
	liab, err := resolve(spec.LiabVar.TypeQN)
	if err != nil { return termsig.SigRec{}, err }
	liab.ChnlPH = spec.LiabVar.ChnlPH
	values := make([]termvar.VarRec, 0, len(spec.AssetVars))
	for _, asset := range spec.AssetVars {
		v, err := resolve(asset.TypeQN)
		if err != nil { return termsig.SigRec{}, err }
		v.ChnlPH = asset.ChnlPH
		values = append(values, v)
	}
	return termsig.NewSigRec(spec.TermName, values, liab)
}


func (s *service) ensureNameDoesNotShadowAlias(ctx context.Context, conn tx.Conn, root descroot.RootRec, name symbol.ADT) error {
	imports, err := s.importRepo.GetVarRecsByImporter(ctx, conn, root.RootPtr)
	if err != nil { return err }
	for _, item := range imports {
		if item.AliasQN.Sym() == name {
			return fmt.Errorf("local Type or Term name %q conflicts with an import alias", name)
		}
	}
	return nil
}
