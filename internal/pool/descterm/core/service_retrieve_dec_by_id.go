package core

import (
    "context"
    identity "orglang/go-engine/internal/adt/identity/core"
    "orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecRec, error) {
    return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DecRec, error) {
        term, err := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
        if err != nil { return DecRec{}, err }
        return s.decRepo.GetDecByRef(c, x, term.TermRef)
    })
}
