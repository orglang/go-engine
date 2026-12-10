package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefRec, error) {
		return s.defRepo.GetDefByPtr(txCtx, conn, TypePtr{TypeID: id})
	})
}

func (s *service) RetrieveDefSnapByID(ctx context.Context, id identity.ADT) (DefSnap, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefSnap, error) {
		rec, err := s.defRepo.GetDefByPtr(txCtx, conn, TypePtr{TypeID: id})
		if err != nil {
			return DefSnap{}, err
		}
		expr, err := s.exprRepo.GetExprByCK(txCtx, conn, rec.ExprCK)
		if err != nil {
			return DefSnap{}, err
		}
		return DefSnap{RootPtr: rec.RootPtr, TypeID: rec.TypeID, TypeQN: rec.TypeQN, ExprCK: rec.ExprCK, TypeExpr: expr}, nil
	})
}

func (s *service) RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
	snap, err := s.RetrieveDefSnapByID(ctx, id)
	if err != nil {
		return DefSpec{}, err
	}
	return DefSpec{TypeName: snap.TypeQN.Sym(), TypeExpr: snap.TypeExpr}, nil
}
