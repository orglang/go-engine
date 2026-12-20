package core

import (
	"context"
	"errors"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

// RetrieveAgcy retrieves an Agency using its symbolic name and expected revision.
func (s *service) RetrieveAgcy(ctx context.Context, ref RootRef) (RootRec, error) {
	if ref.AgcySN == symbol.Zero {
		return RootRec{}, errors.New("agency reference symbolic name is empty")
	}
	return tx.Implicit(ctx, s.transactor, func(ctx context.Context, conn tx.Conn) (RootRec, error) {
		root, err := s.rootRepo.GetRecBySN(ctx, conn, ref.AgcySN)
		if err != nil {
			return RootRec{}, err
		}
		if err := root.ValidateRef(ref); err != nil {
			return RootRec{}, err
		}
		return root, nil
	})
}
