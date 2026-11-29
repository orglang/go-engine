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
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type service struct {
	termDecRepo  Repo
	progRootRepo progroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func NewService(termDecRepo Repo, progRootRepo progroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{termDecRepo: termDecRepo, progRootRepo: progRootRepo, typeDefRepo: typeDefRepo, transactor: transactor, log: log}
}

func (s *service) Create(ctx context.Context, expectedRoot progroot.RootRef, spec DecSpec) (_ identity.ADT, _ progroot.RootRef, err error) {
	qnAttr := slog.Any("termName", spec.TermName)
	s.log.Debug("creation started", qnAttr, slog.Any("progRef", expectedRoot), slog.Any("spec", spec))

	termID := identity.New()
	newRoot := progroot.RootRef{ProgID: expectedRoot.ProgID, ProgRN: seqnum.Next(expectedRoot.ProgRN)}
	assetQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, assetVar := range spec.AssetVars {
		assetQNs = append(assetQNs, assetVar.TypeQN)
	}
	assetQNs = append(assetQNs, spec.LiabVar.TypeQN)

	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		progRec, err := s.progRootRepo.GetRec(txCtx, conn, expectedRoot.ProgID)
		if err != nil {
			return err
		}
		if err := s.progRootRepo.TouchRef(txCtx, conn, expectedRoot); err != nil {
			return err
		}
		typeDefs, err := s.typeDefRepo.SelectEnv(txCtx, conn, assetQNs)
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
		for _, assetVar := range spec.AssetVars {
			typeDef, ok := typeDefs[assetVar.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", assetVar.TypeQN)
			}
			if typeDef.ProgRef.ProgID != expectedRoot.ProgID {
				return fmt.Errorf("asset type definition %v does not belong to program %v", assetVar.TypeQN, expectedRoot.ProgID)
			}
			newAssetVars = append(newAssetVars, termvar.VarRec{TypeID: typeDef.TypeID, ChnlPH: assetVar.ChnlPH, ExprCK: typeDef.ExprCK})
		}
		newDec := DecRec{TermID: termID, ProgRef: newRoot, TermQN: progRec.ProgNS.New(spec.TermName), LiabVar: newLiabVar, AssetVars: newAssetVars}
		return s.termDecRepo.AddRec(txCtx, conn, newDec)
	})
	if transactErr != nil {
		s.log.Error("creation failed", qnAttr, slog.Any("progRef", expectedRoot), slog.Any("error", transactErr))
		return identity.ADT{}, progroot.RootRef{}, transactErr
	}
	s.log.Debug("creation succeeded", qnAttr, slog.Any("termID", termID), slog.Any("progRef", newRoot))
	return termID, newRoot, nil
}

func (s *service) RetrieveSnap(ctx context.Context, id identity.ADT) (snap DecSnap, err error) {
	snap, err = tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSnap, error) {
		return s.termDecRepo.GetSnap(txCtx, conn, id)
	})
	if err != nil {
		s.log.Error("retrieval failed", slog.Any("termID", id))
		return DecSnap{}, err
	}
	return snap, nil
}

func (s *service) RetreiveRefs(ctx context.Context) (refs []identity.ADT, err error) {
	refs, err = tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]identity.ADT, error) {
		return s.termDecRepo.GetIDs(txCtx, conn)
	})
	if err != nil {
		s.log.Error("retrieval failed")
		return nil, err
	}
	return refs, nil
}
