package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func (s *service) CreateProgram(ctx context.Context, progNS uniqsym.ADT) (progroot.RootRef, error) {
	ref := progroot.New()
	rec := progroot.RootRec{ProgRef: ref, ProgNS: progNS}
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.progRootRepo.AddRec(txCtx, conn, rec)
	})
	if err != nil {
		s.log.Error("program creation failed", slog.String("progNS", uniqsym.ConvertToString(progNS)))
		return progroot.RootRef{}, err
	}
	s.log.Debug("program creation succeeded", slog.String("progNS", uniqsym.ConvertToString(progNS)), slog.Any("progRef", ref))
	return ref, nil
}

func (s *service) CreateTypeDefinition(ctx context.Context, expectedRoot progroot.RootRef, spec DefSpec) (_ DefSnap, err error) {
	nameAttr := slog.Any("name", spec.TypeName)
	s.log.Debug("type definition creation started", nameAttr, slog.Any("progRef", expectedRoot), slog.Any("spec", spec))
	newExpr, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	newDef := DefRec{TypeID: identity.New(), ExprCK: newExpr.Key()}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		progRec, err := s.progRootRepo.GetRec(txCtx, conn, expectedRoot.ProgID)
		if err != nil {
			return err
		}
		newDef.TypeQN = progroot.TypeQN(progRec.ProgNS, spec.TypeName)
		newDef.ProgRef = progRec.ProgRef
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if err != nil {
		s.log.Error("type definition creation failed", nameAttr)
		return DefSnap{}, err
	}
	s.log.Debug("type definition creation succeeded", nameAttr, slog.Any("typeID", newDef.TypeID), slog.Any("progRef", newDef.ProgRef))
	return DefSnap{TypeID: newDef.TypeID, ProgRef: newDef.ProgRef, DefSpec: DefSpec{TypeName: symbol.ADT(newDef.TypeQN.Sym()), TypeExpr: spec.TypeExpr}}, nil
}
