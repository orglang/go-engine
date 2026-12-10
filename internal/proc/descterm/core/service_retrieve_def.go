package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

// RetrieveDefByID loads Definition metadata for a Term.
func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, txConn tx.Conn) (DefRec, error) {
		return s.defRepo.GetDefByPtr(txCtx, txConn, TermPtr{TermID: id})
	})
}

// RetrieveDefSpecByID loads the self-contained Definition specification.
func (s *service) RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
	return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, txConn tx.Conn) (DefSpec, error) {
		defRec, err := s.defRepo.GetDefByPtr(txCtx, txConn, TermPtr{TermID: id})
		if err != nil {
			return DefSpec{}, err
		}
		exprSpec, err := s.exprRepo.GetExprByCK(txCtx, txConn, defRec.ExprCK)
		if err != nil {
			return DefSpec{}, err
		}
		return DefSpec{TermName: defRec.TermQN.Sym(), TermExpr: exprSpec}, nil
	})
}
