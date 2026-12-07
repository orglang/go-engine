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

func (s *service) CreateDec(ctx context.Context, rootRef descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	var created TermRef
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil { return err }
		next := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		var err error
		created, err = s.CreateDecInTx(txCtx, conn, next, spec)
		return err
	})
	if err != nil { return TermRef{}, err }
	return created, nil
}

// CreateDecInTx creates a Term Declaration without opening a transaction or
// advancing the Description revision.
func (s *service) CreateDecInTx(ctx context.Context, conn tx.Conn, rootRef descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	typeQNs := make([]qualsym.ADT, 0, len(spec.AssetVars)+1)
	for _, assetVar := range spec.AssetVars { typeQNs = append(typeQNs, assetVar.TypeQN) }
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)
	descRootRec, err := s.descRootRepo.GetRecByID(ctx, conn, rootRef.DescID)
	if err != nil { return TermRef{}, err }
	if descRootRec.DescRef.DescRN != rootRef.DescRN { return TermRef{}, descroot.ErrConcurrentModification }
	descRoots, err := s.resolveDescRoots(ctx, conn, descRootRec, typeQNs)
	if err != nil { return TermRef{}, err }
	queryTypeQNs := make([]uniqsym.ADT, 0, len(descRoots))
	resolvedTypeQNs := make(map[qualsym.ADT]uniqsym.ADT, len(descRoots))
	for _, typeQN := range typeQNs {
		scope := descRoots[typeQN]
		resolvedQN := descroot.TypeQN(scope.DescNS, typeQN.Name())
		queryTypeQNs = append(queryTypeQNs, resolvedQN)
		resolvedTypeQNs[typeQN] = resolvedQN
	}
	typeDefsByQN, err := s.typeRepo.GetTypesByQNs(ctx, conn, queryTypeQNs)
	if err != nil { return TermRef{}, err }
	liabScope := descRoots[spec.LiabVar.TypeQN]
	liabTypeDef, ok := typeDefsByQN[resolvedTypeQNs[spec.LiabVar.TypeQN]]
	if !ok { return TermRef{}, fmt.Errorf("provider type definition does not exist: %v (resolved QN: %v)", spec.LiabVar.TypeQN, resolvedTypeQNs[spec.LiabVar.TypeQN]) }
	if liabTypeDef.DescID != liabScope.DescRef.DescID { return TermRef{}, fmt.Errorf("provider type belongs to another Description: %v (type Description: %v, expected: %v)", spec.LiabVar.TypeQN, liabTypeDef.DescID, liabScope.DescRef.DescID) }
	if liabTypeDef.ExprCK.IsEmpty() { return TermRef{}, fmt.Errorf("provider type Definition is missing: %v (type ID: %v)", spec.LiabVar.TypeQN, liabTypeDef.TypeID) }
	assetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
	for _, assetVar := range spec.AssetVars {
		scope := descRoots[assetVar.TypeQN]
		typeDef, ok := typeDefsByQN[resolvedTypeQNs[assetVar.TypeQN]]
		if !ok || typeDef.DescID != scope.DescRef.DescID || typeDef.ExprCK.IsEmpty() { return TermRef{}, fmt.Errorf("asset type definition does not exist or is not imported: %v", assetVar.TypeQN) }
		assetVars = append(assetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: assetVar.ChnlPH, ExprCK: typeDef.ExprCK.Get()})
	}
	sigRec, err := termsig.NewSigRec(spec.TermName, assetVars, termvar.VarRec{TypeID: liabTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabTypeDef.ExprCK.Get()})
	if err != nil { return TermRef{}, err }
	sigCK, _, err := termsig.ContentKey(sigRec.TermName, sigRec.ValExprs, sigRec.ContExpr)
	if err != nil { return TermRef{}, err }
	if err = s.sigRepo.AddSig(ctx, conn, sigCK, sigRec); err != nil { return TermRef{}, err }
	termQN := descRootRec.DescNS.New(spec.TermName)
	termRec, err := s.termRepo.GetTermByQN(ctx, conn, termQN)
	if err != nil {
		if !errors.Is(err, ErrTermMissing) { return TermRef{}, err }
		termRec = TermRec{RootRef: rootRef, TermID: identity.New(), TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
		if err = s.termRepo.AddTerm(ctx, conn, termRec); err != nil { return TermRef{}, err }
	} else if termRec.DescID != rootRef.DescID {
		return TermRef{}, fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
	}
	if !termRec.SigCK.IsEmpty() { return TermRef{}, fmt.Errorf("%w: %v", ErrAlreadyExists, termRec.TermID) }
	created := TermRef{RootRef: rootRef, TermID: termRec.TermID}
	if err := s.decRepo.SaveDec(ctx, conn, DecRec{RootRef: rootRef, TermID: created.TermID, SigCK: sigCK}); err != nil { return TermRef{}, err }
	return created, nil
}
