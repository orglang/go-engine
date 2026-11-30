package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/progroot"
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
	if snap.ProgRef.ProgRN != rec.ProgRef.ProgRN {
		s.log.Error("modification failed", refAttr)
		return DefSnap{}, errConcurrentModification(snap.ProgRef.ProgRN, rec.ProgRef.ProgRN)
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
	expectedRoot := progroot.RootRef{ProgID: rec.ProgRef.ProgID, ProgRN: snap.ProgRef.ProgRN}
	snap.ProgRef.ProgRN = seqnum.Next(snap.ProgRef.ProgRN)
	rec.ExprCK = newExpr.Key()
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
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
