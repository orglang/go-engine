package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DecSpec, error) {
		term, e := s.termRepo.GetTermByRef(c, x, TermRef{TermID: id})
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
