package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/seqnum"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type service struct {
	repo         Repo
	progRootRepo progroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func NewService(repo Repo, progRootRepo progroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{repo: repo, progRootRepo: progRootRepo, typeDefRepo: typeDefRepo, transactor: transactor, log: log}
}

var _ API = (*service)(nil)

func (s *service) Create(ctx context.Context, expectedRoot progroot.RootRef, spec DecSpec) (_ identity.ADT, _ progroot.RootRef, err error) {
	qnAttr := slog.Any("termName", spec.TermName)
	s.log.Debug("creation started", qnAttr, slog.Any("progRef", expectedRoot), slog.Any("spec", spec))

	termID := identity.New()
	newRoot := progroot.RootRef{ProgID: expectedRoot.ProgID, ProgRN: seqnum.Next(expectedRoot.ProgRN)}
	typeQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, variable := range spec.AssetVars {
		typeQNs = append(typeQNs, variable.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)

	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		progRec, err := s.progRootRepo.GetRec(txCtx, conn, expectedRoot.ProgID)
		if err != nil {
			return err
		}
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		typeDefs, err := s.typeDefRepo.GetRecsByQNs(txCtx, conn, typeQNs)
		if err != nil {
			return err
		}
		liabTypeDef, ok := typeDefs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liabTypeDef.ProgRef.ProgID != expectedRoot.ProgID {
			return fmt.Errorf("provider type definition does not belong to program %v", expectedRoot.ProgID)
		}

		newLiabVar := termvar.VarRec{TypeID: liabTypeDef.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liabTypeDef.ExprCK}
		newAssetVars := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, variable := range spec.AssetVars {
			typeDef, ok := typeDefs[variable.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", variable.TypeQN)
			}
			if typeDef.ProgRef.ProgID != expectedRoot.ProgID {
				return fmt.Errorf("asset type definition %v does not belong to program %v", variable.TypeQN, expectedRoot.ProgID)
			}
			newAssetVars = append(newAssetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: variable.ChnlPH, ExprCK: typeDef.ExprCK})
		}

		newDec := DecRec{TermQN: progRec.ProgNS.New(spec.TermName), TermID: termID, ProgRef: newRoot, LiabVar: newLiabVar, AssetVars: newAssetVars}
		return s.repo.AddRec(txCtx, conn, newDec)
	})
	if transactErr != nil {
		s.log.Error("creation failed", qnAttr, slog.Any("progRef", expectedRoot), slog.Any("error", transactErr))
		return identity.ADT{}, progroot.RootRef{}, transactErr
	}
	s.log.Debug("creation succeeded", qnAttr, slog.Any("termID", termID), slog.Any("progRef", newRoot))
	return termID, newRoot, nil
}
