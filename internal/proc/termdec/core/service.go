package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type service struct {
	termDecRepo  Repo
	descRootRepo descroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func NewService(termDecRepo Repo, descRootRepo descroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{termDecRepo: termDecRepo, descRootRepo: descRootRepo, typeDefRepo: typeDefRepo, transactor: transactor, log: log}
}

func (s *service) Create(ctx context.Context, descRef descroot.RootRef, spec termsig.SigSpec) (_ identity.ADT, _ descroot.RootRef, err error) {
	qnAttr := slog.Any("termName", spec.TermName)
	s.log.Debug("creation started", qnAttr, slog.Any("descRef", descRef), slog.Any("spec", spec))
	termID := identity.New()
	newRoot := descroot.RootRef{DescID: descRef.DescID, DescRN: seqnum.Next(descRef.DescRN)}
	typeQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, v := range spec.AssetVars {
		typeQNs = append(typeQNs, v.TypeQN)
	}
	typeQNs = append(typeQNs, spec.LiabVar.TypeQN)

	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		descRec, e := s.descRootRepo.GetRec(txCtx, conn, descRef.DescID)
		if e != nil {
			return e
		}
		if e = s.descRootRepo.TouchRef(txCtx, conn, descRef); e != nil {
			return e
		}
		typeDefs, e := s.typeDefRepo.SelectEnv(txCtx, conn, typeQNs)
		if e != nil {
			return e
		}
		liab, ok := typeDefs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liab.DescRef.DescID != descRef.DescID {
			return fmt.Errorf("provider type definition does not belong to description %v", descRef.DescID)
		}
		values := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, v := range spec.AssetVars {
			td, exists := typeDefs[v.TypeQN]
			if !exists {
				return fmt.Errorf("asset type definition does not exist: %v", v.TypeQN)
			}
			values = append(values, termvar.VarRec{TypeID: td.TypeID, ChnlPH: v.ChnlPH, ExprCK: td.ExprCK})
		}
		cont := termvar.VarRec{TypeID: liab.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liab.ExprCK}
		sig, e := termsig.NewSigRec(spec.TermName, values, cont)
		if e != nil {
			return e
		}
		sigCK, _, e := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
		if e != nil {
			return e
		}
		return s.termDecRepo.AddRec(txCtx, conn, DecRec{TermID: termID, DescRef: newRoot, TermQN: descRec.DescNS.New(spec.TermName), SigCK: sigCK}, sig)
	})
	if err != nil {
		s.log.Error("creation failed", qnAttr, slog.Any("descRef", descRef), slog.Any("error", err))
		return identity.ADT{}, descroot.RootRef{}, err
	}
	s.log.Debug("creation succeeded", qnAttr, slog.Any("termID", termID), slog.Any("descRef", newRoot))
	return termID, newRoot, nil
}

func (s *service) RetrieveSnap(ctx context.Context, id identity.ADT) (DecSnap, error) {
	snap, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DecSnap, error) {
		return s.termDecRepo.GetSnap(txCtx, conn, id)
	})
	if err != nil {
		s.log.Error("retrieval failed", slog.Any("termID", id))
		return DecSnap{}, err
	}
	return snap, nil
}

func (s *service) RetreiveRefs(ctx context.Context) ([]identity.ADT, error) {
	refs, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) ([]identity.ADT, error) {
		return s.termDecRepo.GetIDs(txCtx, conn)
	})
	if err != nil {
		s.log.Error("retrieval failed")
		return nil, err
	}
	return refs, nil
}
