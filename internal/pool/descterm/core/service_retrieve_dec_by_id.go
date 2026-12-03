package core

import (
	"context"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSpec, error) {
		rec, err := s.decRepo.GetDecByID(txCtx, conn, id)
		if err != nil {
			return DecSpec{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSpec{}, err
		}
		qn, err := s.decRepo.GetTermQNByID(txCtx, conn, rec.TermID)
		if err != nil {
			return DecSpec{}, err
		}
		return DecSpec{TermRef: TermRef{RootRef: rec.DescRef, TermID: rec.TermID}, TermQN: qn, DescRef: rec.DescRef, Sig: sig}, nil
	})
}
