package descimp

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	descRootRepo descroot.Repo
}

func NewService(descRootRepo descroot.Repo) API {
	return &service{descRootRepo: descRootRepo}
}

var _ API = (*service)(nil)

func (s *service) Resolve(ctx context.Context, conn tx.Conn, importer descroot.RootRec, spec ImportSpec) (Rec, error) {
	source, err := s.descRootRepo.GetRecByNS(ctx, conn, spec.DescNS)
	if err != nil {
		return Rec{}, fmt.Errorf("resolve imported Description namespace %s: %w", uniqsym.ConvertToString(spec.DescNS), err)
	}
	return newRec(importer, source, spec)
}

func newRec(importer, source descroot.RootRec, spec ImportSpec) (Rec, error) {
	if source.DescRef.DescID == importer.DescRef.DescID {
		return Rec{}, ErrSelfReference
	}
	if !source.DescNS.Equal(spec.DescNS) {
		return Rec{}, ErrSourceNamespaceMismatch
	}

	aliasQN := importer.DescNS.New(spec.AliasName)
	if importer.DescNS == (uniqsym.ADT{}) {
		aliasQN = uniqsym.New(spec.AliasName)
	}

	return Rec{
		ImportRef: ImportRef{
			RootRef:  importer.DescRef,
			ImportID: identity.New(),
		},
		DescRef: source.DescRef,
		AliasQN: aliasQN,
	}, nil
}
