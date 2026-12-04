package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDefByID(ctx context.Context, termID identity.ADT) (DefSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefSpec, error) {
		rec, err := s.defRepo.GetDefByID(txCtx, conn, termID)
		if err != nil {
			return DefSpec{}, err
		}
		if rec.ExprCK == 0 {
			return DefSpec{}, DefinitionMissing(termID)
		}
		qn, err := s.decRepo.GetTermQNByID(txCtx, conn, rec.TermID)
		if err != nil {
			return DefSpec{}, err
		}
		expr, err := s.exprRepo.GetExprByCK(txCtx, conn, rec.ExprCK)
		if err != nil {
			return DefSpec{}, err
		}
		return DefSpec{TermQN: qn, Expr: expr}, nil
	})
}
