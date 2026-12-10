package core

import (
	"context"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDecByID(ctx context.Context, id identity.ADT) (DecRec, error) {
	return tx.Implicit(ctx, s.transactor, func(c context.Context, x tx.Conn) (DecRec, error) {
		return s.decRepo.GetDecByPtr(c, x, TermPtr{TermID: id})
	})
}
