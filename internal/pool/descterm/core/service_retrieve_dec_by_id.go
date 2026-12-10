package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, txConn tx.Conn) (DecRec, error) {
		return s.decRepo.GetDecByPtr(txCtx, txConn, TermPtr{TermID: id})
	})
}

func (s *service) RetrieveDecSnapByID(ctx context.Context, id identity.ADT) (DecSnap, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSnap, error) {
		rec, err := s.decRepo.GetDecByPtr(txCtx, conn, TermPtr{TermID: id})
		if err != nil {
			return DecSnap{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSnap{}, err
		}
		typeIDs := make([]identity.ADT, 0, len(sig.ValExprs)+1)
		for _, variable := range sig.ValExprs {
			typeIDs = append(typeIDs, variable.TypeID)
		}
		typeIDs = append(typeIDs, sig.ContExpr.TypeID)
		typeQNs := make(map[identity.ADT]uniqsym.ADT, len(typeIDs))
		for _, typeID := range typeIDs {
			if _, ok := typeQNs[typeID]; ok {
				continue
			}
			typeRec, err := s.typeRepo.GetTypeByID(txCtx, conn, typeID)
			if err != nil {
				return DecSnap{}, err
			}
			typeQNs[typeID] = typeRec.TypeQN
		}
		return DecSnap{DecRec: rec, Sig: sig, TypeQNs: typeQNs}, nil
	})
}
