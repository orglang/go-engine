package core

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolvedTypeQN struct {
	QN     uniqsym.ADT
	DescID identity.ADT
}

func (s *service) resolveTypeQNs(ctx context.Context, conn tx.Conn, root descroot.RootRec, qns []uniqsym.ADT) (map[uniqsym.ADT]resolvedTypeQN, []uniqsym.ADT, error) {
	resolved := make(map[uniqsym.ADT]resolvedTypeQN, len(qns))
	resolvedQNs := make([]uniqsym.ADT, 0, len(qns))
	for _, qn := range qns {
		if existing, ok := resolved[qn]; ok {
			resolvedQNs = append(resolvedQNs, existing.QN)
			continue
		}

		scope := resolvedTypeQN{QN: qn, DescID: root.DescRef.DescID}
		if !qn.NS().Equal(root.DescNS) {
			importRec, err := s.descImpRepo.GetImportRecByAliasQN(ctx, conn, qn.NS())
			if err != nil {
				return nil, nil, fmt.Errorf("resolve imported Type namespace %s: %w", uniqsym.ConvertToString(qn.NS()), err)
			}
			importeeRoot, err := s.descRootRepo.GetRecByID(ctx, conn, importRec.ImporteeRef.DescID)
			if err != nil {
				return nil, nil, fmt.Errorf("resolve imported Description %s: %w", importRec.ImporteeRef.DescID, err)
			}
			scope = resolvedTypeQN{
				QN:     descroot.TypeQN(importeeRoot.DescNS, qn.Sym()),
				DescID: importRec.ImporteeRef.DescID,
			}
		}
		resolved[qn] = scope
		resolvedQNs = append(resolvedQNs, scope.QN)
	}
	return resolved, resolvedQNs, nil
}
