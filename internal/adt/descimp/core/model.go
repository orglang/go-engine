// Package core defines Description imports.
package core

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// ImportPtr identifies an import owned by a Description.
type ImportPtr struct {
	descroot.RootPtr
	ImportID identity.ADT
}

// VarSpec declares an importee Description namespace and its local alias.
type VarSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// VarRec contains the import identity, resolved importee Description, and local alias.
type VarRec struct {
	ImportID    identity.ADT
	ImporterPtr descroot.RootPtr
	ImporteePtr descroot.RootPtr
	DescNS      uniqsym.ADT
	AliasQN     uniqsym.ADT
}
