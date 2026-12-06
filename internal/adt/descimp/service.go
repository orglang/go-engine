package descimp

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

// NewRec creates an import from an already resolved source Description.
func NewRec(importer, source descroot.RootRec, spec Spec) (Rec, error) {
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
