package core

import (
    "context"
    identity "orglang/go-engine/internal/adt/identity/core"
    "orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error) {
    return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DefRec, error) {
        term, err := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
        if err != nil { return DefRec{}, err }
        return s.defRepo.GetDefByRef(c, x, term.TermRef)
    })
}

// RetrieveDefSpecByID loads the Definition payload for presentation.
func (s *service) RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
    return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DefSpec, error) {
        term, err := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
        if err != nil { return DefSpec{}, err }
        rec, err := s.defRepo.GetDefByRef(c, x, term.TermRef)
        if err != nil { return DefSpec{}, err }
        expr, err := s.exprRepo.GetExprByCK(c, x, rec.ExprCK)
        if err != nil { return DefSpec{}, err }
        return DefSpec{Expr: expr}, nil
    })
}
