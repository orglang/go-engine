package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/symbol"
)

func (s *service) RetrieveSnap(ctx context.Context, id identity.ADT) (_ DefSnap, err error) {
	rec, getErr := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefRec, error) {
		return s.typeDefRepo.GetRecByID(txCtx, conn, id)
	})
	if getErr != nil {
		s.log.Error("retrieval failed", slog.Any("typeID", id))
		return DefSnap{}, getErr
	}
	return s.snapFromRec(ctx, rec)
}

func (s *service) snapFromRec(ctx context.Context, rec DefRec) (_ DefSnap, err error) {
	exprRec, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (ExprRec, error) {
		return s.typeDefRepo.SelectExprRecByCK(txCtx, conn, rec.ExprCK)
	})
	if err != nil {
		s.log.Error("retrieval failed", slog.Any("typeID", rec.TypeID))
		return DefSnap{}, err
	}
	return DefSnap{TypeID: rec.TypeID, ProgRef: rec.ProgRef, DefSpec: DefSpec{TypeName: symbol.ADT(rec.TypeQN.Sym()), TypeExpr: ConvertRecToSpec(exprRec)}}, nil
}

func (s *service) RetreiveRefs(ctx context.Context) (refs []identity.ADT, err error) {
	refs, err = tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]identity.ADT, error) {
		return s.typeDefRepo.GetIDs(txCtx, conn)
	})
	if err != nil {
		s.log.Error("retrieval failed")
		return nil, err
	}
	return refs, nil
}
