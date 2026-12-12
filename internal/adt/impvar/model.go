// Package impvar defines Description import variables.
package impvar

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// VarSpec declares an imported Description and its local alias.
type VarSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// VarRec records the identities connected by an import variable.
type VarRec struct {
	ImporterID identity.ADT
	ImporteeID identity.ADT
}

// Var combines an import variable's declaration and resolved identity record.
type Var struct {
	Spec VarSpec
	Rec  VarRec
}
