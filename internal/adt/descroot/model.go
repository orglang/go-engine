// Package descroot defines Description aggregate references.
package descroot

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// RootPtr identifies a Description aggregate at a specific OCC revision.
// The reference also guards changes to its namespace and owned Type Definitions.
type RootPtr struct {
	DescID identity.ADT
	DescRN seqnum.ADT
}

// RootRec contains the persisted Description root reference and its namespace.
type RootRec struct {
	DescRef RootPtr
	DescNS  uniqsym.ADT
}

// New creates a reference for a new Description aggregate.
func New() RootPtr {
	return RootPtr{DescID: identity.New(), DescRN: seqnum.New()}
}

// TypeQN qualifies a local Type Definition name with its Description namespace.
func TypeQN(descNS uniqsym.ADT, name symbol.ADT) uniqsym.ADT {
	if descNS == (uniqsym.ADT{}) {
		return uniqsym.New(name)
	}
	return descNS.New(name)
}
