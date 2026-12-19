package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// DeclSpec describes the mutable declaration facets owned by an Execution.
type DeclSpec struct {
	ImpVars []VarSpec
}

// VarSpec declares a direct import of another Execution under a local alias.
type VarSpec struct {
	ExecID    identity.ADT
	AliasName symbol.ADT
}

// ExchSpec declares a Provider Exchange and its logical Communication Type.
type ExchSpec struct {
	ExchName symbol.ADT
	TypeQN   uniqsym.ADT
}
