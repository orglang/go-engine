// Package core defines Description imports.
package core

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// ImportRef identifies an import owned by a Description.
type ImportRef struct {
	descroot.RootPtr
	ImportID identity.ADT
}

// ImportSpec declares a importee Description namespace and its local alias.
type ImportSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// ImportRec contains the import identity, resolved importee Description, and local alias.
type ImportRec struct {
	ImportID    identity.ADT
	ImporterRef descroot.RootPtr
	ImporteeRef descroot.RootPtr
	AliasQN     uniqsym.ADT
}
