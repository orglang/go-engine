// Package descimp defines Description imports.
package descimp

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// ImportRef identifies an import owned by a Description.
type ImportRef struct {
	descroot.RootRef
	ImportID identity.ADT
}

// ImportSpec declares a source Description namespace and its local alias.
type ImportSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// ImportRec contains the import identity, resolved source Description, and local alias.
type ImportRec struct {
	ImportRef
	DescRef descroot.RootRef
	AliasQN uniqsym.ADT
}
