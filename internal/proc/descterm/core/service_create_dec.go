package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDec(ctx context.Context, descRef descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	termID := identity.New()
	newRoot := descroot.RootRef{DescID: descRef.DescID, DescRN: seqnum.Next(descRef.DescRN)}
	typeQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, v := range spec.AssetVars {
		typeQNs = append(typeQNs, v.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		descRec, err := s.descRootRepo.GetRec(txCtx, conn, descRef.DescID)
		if err != nil {
			return err
		}
		if err := s.descRootRepo.TouchRef(txCtx, conn, descRef); err != nil {
			return err
		}
		typeDefs, err := s.typeDefRepo.SelectEnv(txCtx, conn, typeQNs)
		if err != nil {
			return err
		}
		liab, ok := typeDefs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liab.DescRef.DescID != descRef.DescID {
			return fmt.Errorf("provider type definition does not belong to description %v", descRef.DescID)
		}
		values := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, v := range spec.AssetVars {
			td, ok := typeDefs[v.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", v.TypeQN)
			}
			if td.DescRef.DescID != descRef.DescID {
				return fmt.Errorf("asset type definition does not belong to description %v", descRef.DescID)
			}
			values = append(values, termvar.VarRec{TypeID: td.TypeID, ChnlPH: v.ChnlPH, ExprCK: td.ExprCK})
		}
		cont := termvar.VarRec{TypeID: liab.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liab.ExprCK}
		sig, err := termsig.NewSigRec(spec.TermName, values, cont)
		if err != nil {
			return err
		}
		sigCK, _, err := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
		if err != nil {
			return err
		}
		if err := s.sigRepo.AddSig(txCtx, conn, sigCK, sig); err != nil {
			return err
		}
		rec := DecRec{DescID: newRoot.DescID, DescRN: newRoot.DescRN, TermID: termID, TermQN: descRec.DescNS.New(spec.TermName), SigCK: sigCK}
		if err := s.decRepo.AddDec(txCtx, conn, rec); err != nil {
			return err
		}
		return s.defRepo.AddDef(txCtx, conn, termID, descRef.DescID)
	})
	if err != nil {
		return TermRef{}, err
	}
	return TermRef{DescID: newRoot.DescID, DescRN: newRoot.DescRN, TermID: termID}, nil
}
