package core

import (
	"context"
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDec(ctx context.Context, descRootRef descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	typeQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, assetVar := range spec.AssetVars {
		typeQNs = append(typeQNs, assetVar.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)
	var out TermRef
	e := s.transactor.ExplicitTx(ctx, func(c context.Context, x tx.Conn) error {
		if e := s.descRootRepo.TouchRef(c, x, descRootRef); e != nil {
			return e
		}
		descRootRec, e := s.descRootRepo.GetRec(c, x, descRootRef.DescID)
		if e != nil {
			return e
		}
		defs, e := s.typeDefRepo.GetRecsByQNs(c, x, typeQNs)
		if e != nil {
			return e
		}
		liabilityTypeDef, ok := defs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %assetVar", spec.LiabVar.TypeQN)
		}
		if liabilityTypeDef.DescRef.DescID != descRootRef.DescID {
			return fmt.Errorf("provider type definition does not belong to description %assetVar", descRootRef.DescID)
		}
		assetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, assetVar := range spec.AssetVars {
			typeDef, ok := defs[assetVar.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %assetVar", assetVar.TypeQN)
			}
			if typeDef.DescRef.DescID != descRootRef.DescID {
				return fmt.Errorf("asset type definition does not belong to description %assetVar", descRootRef.DescID)
			}
			assetVars = append(assetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: assetVar.ChnlPH, ExprCK: typeDef.ExprCK})
		}
		signature, e := termsig.NewSigRec(spec.TermName, assetVars, termvar.VarRec{TypeID: liabilityTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabilityTypeDef.ExprCK})
		if e != nil {
			return e
		}
		signatureContentKey, _, e := termsig.ContentKey(signature.TermName, signature.ValExprs, signature.ContExpr)
		if e != nil {
			return e
		}
		if e = s.sigRepo.AddSig(c, x, signatureContentKey, signature); e != nil {
			return e
		}
		termQN := descRootRec.DescNS.New(spec.TermName)
		term, e := s.termRepo.GetTermByQN(c, x, termQN)
		if e != nil {
			if !errors.Is(e, ErrTermMissing) {
				return e
			}
			term = TermRec{TermRef: TermRef{RootRef: descRootRec.DescRef, TermID: identity.New()}, TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if e = s.termRepo.AddTerm(c, x, term); e != nil {
				return e
			}
		} else if term.DescID != descRootRef.DescID {
			return fmt.Errorf("%w: %assetVar belongs to another description", ErrTermMissing, termQN)
		}
		if !term.SigCK.IsEmpty() {
			return fmt.Errorf("%w: %assetVar", ErrAlreadyExists, term.TermID)
		}
		out = TermRef{RootRef: descRootRec.DescRef, TermID: term.TermID}
		return s.decRepo.SaveDec(c, x, out, DecRec{SigCK: signatureContentKey})
	})
	if e != nil {
		return TermRef{}, e
	}
	return out, nil
}
