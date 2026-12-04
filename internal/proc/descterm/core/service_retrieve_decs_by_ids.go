package core

import (
    "context"
    "errors"
    identity "orglang/go-engine/internal/adt/identity/core"
    "orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecRec, error) {
    return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) ([]DecRec, error) {
        out := make([]DecRec, 0, len(ids))
        for _, id := range ids {
            term, err := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
            if err != nil { return nil, err }
            rec, err := s.decRepo.GetDecByRef(c, x, term.TermRef)
            if errors.Is(err, ErrDecMissing) { continue }
            if err != nil { return nil, err }
            out = append(out, rec)
        }
        return out, nil
    })
}
