package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, termRef TermRef, spec ExprSpec) (TermRef, error) {\n\texpectedRoot := termRef.RootRef\n\ttermID := termRef.TermID
	rec, err := ConvertSpecToRec(spec)
	if err != nil {
		return TermRef{}, err
	}
	exprCK := rec.ContentKey()
	var updatedRoot descroot.RootRef
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		initialRoot, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		if initialRoot.DescRef.DescRN != expectedRoot.DescRN {
			return descroot.ErrConcurrentModification
		}
		if err := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		rootRec, err := s.descRootRepo.GetRec(txCtx, conn, expectedRoot.DescID)
		if err != nil {
			return err
		}
		termRec, err := s.defRepo.GetDefByID(txCtx, conn, termID)
		if err != nil {
			return err
		}
		if termRec.DescID != expectedRoot.DescID {
			return fmt.Errorf("%w: %v does not belong to description %v", ErrTermDoesNotExist, termID, expectedRoot.DescID)
		}
		if termRec.ExprCK != 0 {
			return fmt.Errorf("%w: %v", ErrDefinitionAlreadyExists, termID)
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec); err != nil {
			return err
		}
		if err := s.defRepo.SetDefExprCK(txCtx, conn, termID, exprCK); err != nil {
			return err
		}
		updatedRoot = rootRec.DescRef
		return nil
	})
	if err != nil {
		return descroot.RootRef{}, err
	}
	return TermRef{RootRef: updatedRoot, TermID: termID}, nil
}
