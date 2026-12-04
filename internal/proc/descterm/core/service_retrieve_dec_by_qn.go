package core

import (
	"context"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DecSpec, error) {
		term, e := s.termRepo.GetTermByQN(c, x, qn)
		if e != nil {
			return DecSpec{}, e
		}
		rec, e := s.decRepo.GetDecByRef(c, x, term.TermRef)
		if e != nil {
			return DecSpec{}, e
		}
		sig, e := s.sigRepo.GetSigByCK(c, x, rec.SigCK)
		if e != nil {
			return DecSpec{}, e
		}
		return DecSpec{TermRef: term.TermRef, TermQN: term.TermQN, Sig: sig}, nil
	})
}
