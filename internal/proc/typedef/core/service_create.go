package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/uniqsym"
)

func (s *service) CreateProgram(ctx context.Context, providerTypeQN uniqsym.ADT) (progroot.RootRef, error) {
	ref := progroot.New()
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.AddRef(txCtx, conn, ref); err != nil {
			return err
		}
		return s.progRootRepo.AddProviderBinding(txCtx, conn, providerTypeQN, ref)
	})
	if err != nil {
		s.log.Error("program creation failed", slog.Any("providerTypeQN", providerTypeQN))
		return progroot.RootRef{}, err
	}
	s.log.Debug("program creation succeeded", slog.Any("providerTypeQN", providerTypeQN), slog.Any("progRef", ref))
	return ref, nil
}

func (s *service) Create(ctx context.Context, expectedRoot progroot.RootRef, spec DefSpec) (_ DefSnap, err error) {
	qnAttr := slog.Any("qn", spec.TypeQN)
	s.log.Debug("type definition creation started", qnAttr, slog.Any("progRef", expectedRoot), slog.Any("spec", spec))
	newExpr, err := ConvertSpecToRec(spec.TypeExpr)
	if err != nil {
		return DefSnap{}, err
	}
	newRoot := progroot.RootRef{ProgID: expectedRoot.ProgID, ProgRN: seqnum.Next(expectedRoot.ProgRN)}
	newDef := DefRec{TypeID: identity.New(), ProgRef: newRoot, TypeQN: spec.TypeQN, ExprCK: newExpr.Key()}
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		if err := s.typeDefRepo.AddExprRec(txCtx, conn, newExpr); err != nil {
			return err
		}
		return s.typeDefRepo.AddRec(txCtx, conn, newDef)
	})
	if err != nil {
		s.log.Error("type definition creation failed", qnAttr)
		return DefSnap{}, err
	}
	s.log.Debug("type definition creation succeeded", qnAttr, slog.Any("typeID", newDef.TypeID), slog.Any("progRef", newRoot))
	return DefSnap{TypeID: newDef.TypeID, ProgRef: newRoot, DefSpec: spec}, nil
}
