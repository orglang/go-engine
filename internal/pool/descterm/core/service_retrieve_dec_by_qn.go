package core

import (
    "context"
    "orglang/go-engine/internal/adt/uniqsym"
    "orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecRec, error) {
    return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DecRec, error) {
        term, err := s.termRepo.GetTermByQN(c, x, qn)
        if err != nil { return DecRec{}, err }
        return s.decRepo.GetDecByRef(c, x, term.TermRef)
    })
}
