package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/qualsym"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDec(ctx context.Context, descRootRef descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	typeQNs := make([]qualsym.ADT, 0, len(spec.AssetVars)+1)
	for _, assetVar := range spec.AssetVars {
		typeQNs = append(typeQNs, assetVar.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)
	var createdTermRef TermRef
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, txConn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, txConn, descRootRef); err != nil {
			return err
		}
		descRootRec, err := s.descRootRepo.GetRecByID(txCtx, txConn, descRootRef.DescID)
		if err != nil {
			return err
		}
		descRoots, err := s.resolveDescRoots(txCtx, txConn, descRootRec, typeQNs)
		if err != nil {
			return err
		}
		queryTypeQNs := make([]uniqsym.ADT, 0, len(descRoots))
		seenTypeQNs := make(map[uniqsym.ADT]struct{}, len(descRoots))
		for _, typeQN := range typeQNs {
			scope := descRoots[typeQN]
			resolvedQN := descroot.TypeQN(scope.DescNS, typeQN.Name())
			if _, ok := seenTypeQNs[resolvedQN]; ok {
				continue
			}
			seenTypeQNs[resolvedQN] = struct{}{}
			queryTypeQNs = append(queryTypeQNs, resolvedQN)
		}
		typeDefsByQN, err := s.typeRepo.GetTypesByQNs(txCtx, txConn, queryTypeQNs)
		if err != nil {
			return err
		}
		liabScope := descRoots[spec.LiabVar.TypeQN]
		liabTypeDef, ok := typeDefsByQN[descroot.TypeQN(liabScope.DescNS, spec.LiabVar.TypeQN.Name())]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v (resolved QN: %v)", spec.LiabVar.TypeQN, descroot.TypeQN(liabScope.DescNS, spec.LiabVar.TypeQN.Name()))
		}
		if liabTypeDef.DescID != liabScope.DescRef.DescID {
			return fmt.Errorf("provider type belongs to another Description: %v (type Description: %v, expected: %v)", spec.LiabVar.TypeQN, liabTypeDef.DescID, liabScope.DescRef.DescID)
		}
		if liabTypeDef.ExprCK.IsEmpty() {
			return fmt.Errorf("provider type Definition is missing: %v (type ID: %v)", spec.LiabVar.TypeQN, liabTypeDef.TypeID)
		}
		assetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, assetVar := range spec.AssetVars {
			scope := descRoots[assetVar.TypeQN]
			typeDef, ok := typeDefsByQN[descroot.TypeQN(scope.DescNS, assetVar.TypeQN.Name())]
			if !ok || typeDef.DescID != scope.DescRef.DescID || typeDef.ExprCK.IsEmpty() {
				return fmt.Errorf("asset type definition does not exist or is not imported: %v", assetVar.TypeQN)
			}
			assetVars = append(assetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: assetVar.ChnlPH, ExprCK: typeDef.ExprCK.Get()})
		}
		sigRec, err := termsig.NewSigRec(spec.TermName, assetVars, termvar.VarRec{TypeID: liabTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabTypeDef.ExprCK.Get()})
		if err != nil {
			return err
		}
		sigCK, _, err := termsig.ContentKey(sigRec.TermName, sigRec.ValExprs, sigRec.ContExpr)
		if err != nil {
			return err
		}
		if err = s.sigRepo.AddSig(txCtx, txConn, sigCK, sigRec); err != nil {
			return err
		}
		termQN := descRootRec.DescNS.New(spec.TermName)
		termRec, err := s.termRepo.GetTermByQN(txCtx, txConn, termQN)
		if err != nil {
			if !errors.Is(err, ErrTermMissing) {
				return err
			}
			termRec = TermRec{RootRef: descRootRec.DescRef, TermID: identity.New(), TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if err = s.termRepo.AddTerm(txCtx, txConn, termRec); err != nil {
				return err
			}
		} else if termRec.DescID != descRootRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		}
		if !termRec.SigCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrAlreadyExists, termRec.TermID)
		}
		createdTermRef = TermRef{RootRef: descRootRec.DescRef, TermID: termRec.TermID}
		return s.decRepo.SaveDec(txCtx, txConn, DecRec{RootRef: createdTermRef.RootRef, TermID: createdTermRef.TermID, SigCK: sigCK})
	})
	if err != nil {
		return TermRef{}, err
	}
	return createdTermRef, nil
}
