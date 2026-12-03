package core

import (
	"context"

	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByQN(ctx context.Context, qn uniqsym.ADT) (DecSpec, error) {
	return implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSpec, error) {
		rec, err := s.decRepo.GetDecByQN(txCtx, conn, qn)
		if err != nil {
			return DecSpec{}, err
		}
		sig, err := s.sigRepo.GetSigByCK(txCtx, conn, rec.SigCK)
		if err != nil {
			return DecSpec{}, err
		}
		return DecSpec{TermRef: TermRef{RootRef: rec.DescRef, TermID: rec.TermID}, TermQN: rec.TermQN, DescRef: rec.DescRef, Sig: sig}, nil
	})
}
