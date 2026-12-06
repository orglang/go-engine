// Package descroot defines Description aggregate references and imports.
package descroot

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// RootRef identifies a Description aggregate at a specific OCC revision.
// The reference also guards changes to its namespace and owned Type Definitions.
type RootRef struct {
	DescID identity.ADT
	DescRN seqnum.ADT
}

// RootRec contains the persisted Description root reference and its namespace.
type RootRec struct {
	DescRef RootRef
	DescNS  uniqsym.ADT
}

// ImportSpec declares a Description to import by its source namespace and local alias.
type ImportSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// ImportRec contains the resolved source Description and its fully qualified local alias.
type ImportRec struct {
	ImportID identity.ADT
	DescRef  RootRef
	AliasQN  uniqsym.ADT
}

// New creates a reference for a new Description aggregate.
func New() RootRef {
	return RootRef{DescID: identity.New(), DescRN: seqnum.New()}
}

// TypeQN qualifies a local Type Definition name with its Description namespace.
func TypeQN(descNS uniqsym.ADT, name symbol.ADT) uniqsym.ADT {
	if descNS == (uniqsym.ADT{}) {
		return uniqsym.New(name)
	}
	return descNS.New(name)
}

// ImportQN qualifies an import alias with the importing Description namespace.
func ImportQN(descNS uniqsym.ADT, aliasName symbol.ADT) uniqsym.ADT {
	if descNS == (uniqsym.ADT{}) {
		return uniqsym.New(aliasName)
	}
	return descNS.New(aliasName)
}
