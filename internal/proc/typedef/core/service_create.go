package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
)

func (s *service) CreateProgram(ctx context.Context, progNS string) (progroot.RootRef, error) {
	ref := progroot.New()
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		return s.progRootRepo.AddRef(txCtx, conn, ref, progNS)
	})
	if err != nil {
		s.log.Error("program creation failed", slog.String("progNS", progNS))
		return progroot.RootRef{}, err
	}
	s.log.Debug("program creation succeeded", slog.String("progNS", progNS), slog.Any("progRef", ref))
	return ref, nil
}

func (s *service) CreateTypeDefinition(ctx context.Context, expectedRoot progroot.RootRef, spec CreateSpec) (_ DefSnap, err error) {
	nameAttr := slog.Any("name", spec.TypeName)
	s.log.Debug("type definition creation started", nameAttr, slog.Any("progRef", expectedRoot), slog.Any("spec", spec))
	newExpr, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	newDef := DefRec{TypeID: identity.New(), ExprCK: newExpr.Key()}
	newRoot := progroot.RootRef{ProgID: expectedRoot.ProgID, ProgRN: seqnum.Next(expectedRoot.ProgRN)}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		progNS, err := s.progRootRepo.GetNS(txCtx, conn, expectedRoot.ProgID)
		if err != nil {
			return err
		}
		newDef.TypeQN, err = progroot.TypeQN(progNS, spec.TypeName)
		if err != nil {
			return err
		}
		newDef.ProgRef = newRoot
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if err != nil {
		s.log.Error("type definition creation failed", nameAttr)
		return DefSnap{}, err
	}
	s.log.Debug("type definition creation succeeded", nameAttr, slog.Any("typeID", newDef.TypeID), slog.Any("progRef", newRoot))
	return DefSnap{TypeID: newDef.TypeID, ProgRef: newRoot, DefSpec: DefSpec{TypeQN: newDef.TypeQN, TypeExpr: spec.TypeExpr}}, nil
}
