// Package descroot defines the Description aggregate root reference.
package descroot

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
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
