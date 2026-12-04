package core

import (
	"context"
	"errors"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecsByIDs(ctx context.Context, ids []identity.ADT) ([]DecSpec, error) {
	return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) ([]DecSpec, error) {
		out := make([]DecSpec, 0, len(ids))
		for _, id := range ids {
			term, e := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
			if e != nil {
				return nil, e
			}
			rec, e := s.decRepo.GetDecByRef(c, x, term.TermRef)
			if errors.Is(e, ErrDecMissing) {
				continue
			}
			if e != nil {
				return nil, e
			}
			sig, e := s.sigRepo.GetSigByCK(c, x, rec.SigCK)
			if e != nil {
				return nil, e
			}
			out = append(out, DecSpec{TermRef: term.TermRef, TermQN: term.TermQN, Sig: sig})
		}
		return out, nil
	})
}
