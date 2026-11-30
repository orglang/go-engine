package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/descroot"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

func (s *service) Modify(ctx context.Context, snap DefSnap) (_ DefSnap, err error) {
	refAttr := slog.Any("typeID", snap.TypeID)
	s.log.Debug("modification started", refAttr)
	rec, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefRec, error) {
		return s.typeDefRepo.GetRecByID(txCtx, conn, snap.TypeID)
	})
	if err != nil {
		s.log.Error("modification failed", refAttr)
		return DefSnap{}, err
	}
	if snap.DescRef.DescRN != rec.DescRef.DescRN {
		s.log.Error("modification failed", refAttr)
		return DefSnap{}, errConcurrentModification(snap.DescRef.DescRN, rec.DescRef.DescRN)
	}
	curSnap, err := s.snapFromRec(ctx, rec)
	if err != nil {
		s.log.Error("modification failed", refAttr)
		return DefSnap{}, err
	}
	if CheckSpec(snap.DefSpec.TypeExpr, curSnap.DefSpec.TypeExpr) == nil {
		return curSnap, nil
	}
	newExpr, err := ConvertSpecToRec(snap.DefSpec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	expectedRoot := descroot.RootRef{DescID: rec.DescRef.DescID, DescRN: snap.DescRef.DescRN}
	snap.DescRef.DescRN = seqnum.Next(snap.DescRef.DescRN)
	rec.ExprCK = newExpr.Key()
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.ModifyRec(txCtx, conn, rec)
	})
	if err != nil {
		s.log.Error("modification failed", refAttr)
		return DefSnap{}, err
	}
	s.log.Debug("modification succeed", refAttr)
	return snap, nil
}
