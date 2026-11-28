package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
)

func (s *service) Create(ctx context.Context, spec DefSpec) (_ DefSnap, err error) {
	qnAttr := slog.Any("qn", spec.TypeQN)
	s.log.Debug("creation started", qnAttr, slog.Any("spec", spec))
	newExpr, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	newDef := DefRec{TypeID: identity.New(), ProgRef: progroot.New(), TypeQN: spec.TypeQN, ExprCK: newExpr.Key()}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.AddRef(txCtx, conn, newDef.ProgRef); err != nil {
			return err
		}
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if err != nil {
		s.log.Error("creation failed", qnAttr)
		return DefSnap{}, err
	}
	s.log.Debug("creation succeed", qnAttr, slog.Any("typeID", newDef.TypeID), slog.Any("progRef", newDef.ProgRef))
	return DefSnap{TypeID: newDef.TypeID, ProgRef: newDef.ProgRef, DefSpec: spec}, nil
}
