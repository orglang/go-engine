package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

// RetrieveDefByID loads Definition metadata for a Term.
func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txContext context.Context, txConn tx.Conn) (DefRec, error) {
		return s.defRepo.GetDefByRef(txContext, txConn, TermRef{TermID: id})
	})
}

// RetrieveDefSpecByID loads the Definition payload for presentation.
func (s *service) RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
	return tx.Implicit(ctx, s.transactor, func(txContext context.Context, txConn tx.Conn) (DefSpec, error) {
		defRec, err := s.defRepo.GetDefByRef(txContext, txConn, TermRef{TermID: id})
		if err != nil {
			return DefSpec{}, err
		}
		exprSpec, err := s.exprRepo.GetExprByCK(txContext, txConn, defRec.ExprCK)
		if err != nil {
			return DefSpec{}, err
		}
		return DefSpec{Expr: exprSpec}, nil
	})
}
