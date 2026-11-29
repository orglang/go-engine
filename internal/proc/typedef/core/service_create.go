package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
)

func (s *service) CreateProgram(ctx context.Context, progNS string) (progroot.RootRef, error) {
	ref := progroot.New()
	ns, err := uniqsym.ConvertFromString(progNS)
	if err != nil {
		return progroot.RootRef{}, err
	}
	rec := progroot.RootRec{ProgRef: ref, ProgNS: ns}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.progRootRepo.AddRec(txCtx, conn, rec)
	})
	if err != nil {
		s.log.Error("program creation failed", slog.String("progNS", progNS))
		return progroot.RootRef{}, err
	}
	s.log.Debug("program creation succeeded", slog.String("progNS", progNS), slog.Any("progRef", ref))
	return ref, nil
}

func (s *service) CreateTypeDefinition(ctx context.Context, expectedRoot progroot.RootRef, spec DefSpec) (_ DefSnap, err error) {
	nameAttr := slog.Any("name", spec.TypeQN.Sym())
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
		newDef.TypeQN = progroot.TypeQN(progRec.ProgNS, spec.TypeQN.Sym())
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
	return DefSnap{TypeID: newDef.TypeID, ProgRef: newDef.ProgRef, DefSpec: DefSpec{TypeQN: newDef.TypeQN, TypeExpr: spec.TypeExpr}}, nil
}
