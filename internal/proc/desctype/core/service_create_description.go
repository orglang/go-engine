package core

import (
	"context"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDescription(ctx context.Context, descNS uniqsym.ADT) (descroot.RootPtr, error) {
	rootPtr := descroot.New()
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.descRootRepo.AddRec(txCtx, conn, descroot.RootRec{DescRef: rootPtr, DescNS: descNS})
	})
	if err != nil {
		return descroot.RootPtr{}, err
	}
	return rootPtr, nil
}
