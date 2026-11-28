package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
)

func (s *service) Create(ctx context.Context, spec DefSpec) (_ identity.ADT, _ progroot.RootRef, err error) {
	qnAttr := slog.Any("qn", spec.TypeQN)
	s.log.Debug("creation started", qnAttr, slog.Any("spec", spec))
	newExpr, convErr := ConvertSpecToRec(spec.TypeExpr)
	if convErr != nil {
		return identity.ADT{}, progroot.RootRef{}, convErr
	}
	typeID := identity.New()
	progRef := progroot.New()
	newDef := DefRec{TypeID: typeID, ProgRef: progRef, TypeQN: spec.TypeQN, ExprCK: newExpr.Key(), TypeExpr: newExpr}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.AddRef(txCtx, conn, progRef); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if transactErr != nil {
		s.log.Error("creation failed", qnAttr)
		return identity.ADT{}, progroot.RootRef{}, transactErr
	}
	s.log.Debug("creation succeed", qnAttr, slog.Any("typeID", typeID), slog.Any("progRef", progRef))
	return typeID, progRef, nil
}
