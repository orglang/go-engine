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
	var createdTermRef TermRef
	err := s.transactor.ExplicitTx(ctx, func(txContext context.Context, txConn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txContext, txConn, descRootRef); err != nil {
			return err
		}
		descRootRec, err := s.descRootRepo.GetRec(txContext, txConn, descRootRef.DescID)
		if err != nil {
			return err
		}
		typeDefsByQN, err := s.typeDefRepo.GetRecsByQNs(txContext, txConn, typeQNs)
		if err != nil {
			return err
		}
		liabilityTypeDef, ok := typeDefsByQN[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liabilityTypeDef.DescRef.DescID != descRootRef.DescID {
			return fmt.Errorf("provider type definition does not belong to description %v", descRootRef.DescID)
		}
		assetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, assetVar := range spec.AssetVars {
			typeDef, ok := typeDefsByQN[assetVar.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", assetVar.TypeQN)
			}
			if typeDef.DescRef.DescID != descRootRef.DescID {
				return fmt.Errorf("asset type definition does not belong to description %v", descRootRef.DescID)
			}
			assetVars = append(assetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: assetVar.ChnlPH, ExprCK: typeDef.ExprCK})
		}
		signature, err := termsig.NewSigRec(spec.TermName, assetVars, termvar.VarRec{TypeID: liabilityTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabilityTypeDef.ExprCK})
		if err != nil {
			return err
		}
		signatureContentKey, _, err := termsig.ContentKey(signature.TermName, signature.ValExprs, signature.ContExpr)
		if err != nil {
			return err
		}
		if err = s.sigRepo.AddSig(txContext, txConn, signatureContentKey, signature); err != nil {
			return err
		}
		termQN := descRootRec.DescNS.New(spec.TermName)
		termRec, err := s.termRepo.GetTermByQN(txContext, txConn, termQN)
		if err != nil {
			if !errors.Is(err, ErrTermMissing) {
				return err
			}
			termRec = TermRec{TermRef: TermRef{RootRef: descRootRec.DescRef, TermID: identity.New()}, TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if err = s.termRepo.AddTerm(txContext, txConn, termRec); err != nil {
				return err
			}
		} else if termRec.DescID != descRootRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		}
		if !termRec.SigCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrAlreadyExists, termRec.TermID)
		}
		createdTermRef = TermRef{RootRef: descRootRec.DescRef, TermID: termRec.TermID}
		return s.decRepo.SaveDec(txContext, txConn, createdTermRef, DecRec{SigCK: signatureContentKey})
	})
	if err != nil {
		return TermRef{}, err
	}
	return createdTermRef, nil
}
