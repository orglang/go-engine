package descroot

import (
	"context"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// ResolveImportSpec resolves a source namespace and qualifies its local alias.
func ResolveImportSpec(ctx context.Context, conn tx.Conn, repo Repo, importer RootRec, spec ImportSpec) (ImportRec, error) {
	source, err := repo.GetRecByNS(ctx, conn, spec.DescNS)
	if err != nil {
		return ImportRec{}, fmt.Errorf("resolve imported Description namespace %s: %w", uniqsym.ConvertToString(spec.DescNS), err)
	}
	if source.DescRef.DescID == importer.DescRef.DescID {
		return ImportRec{}, ErrImportSelfReference
	}
	return ImportRec{
		ImportID: identity.New(),
		DescRef:  source.DescRef,
		AliasQN:  ImportQN(importer.DescNS, spec.AliasName),
	}, nil
}
