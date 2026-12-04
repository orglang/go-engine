package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
	return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DefSpec, error) {
		term, e := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
		if e != nil {
			return DefSpec{}, e
		}
		rec, e := s.defRepo.GetDefByRef(c, x, term.TermRef)
		if e != nil {
			return DefSpec{}, e
		}
		expr, e := s.exprRepo.GetExprByCK(c, x, rec.ExprCK)
		if e != nil {
			return DefSpec{}, e
		}
		return DefSpec{TermRef: term.TermRef, TermQN: term.TermQN, Expr: expr}, nil
	})
}
