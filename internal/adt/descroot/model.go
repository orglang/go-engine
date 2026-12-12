// Package descroot defines shared Description aggregate models.
package descroot

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// RootRef identifies a Description by namespace and carries the caller's expected OCC revision.
type RootRef struct {
	DescNS uniqsym.ADT
	DescRN seqnum.ADT
}

// RootPtr identifies a Description aggregate by its stable internal identity at a specific OCC revision.
// The revision guards changes to the aggregate's declaration and definition contents.
type RootPtr struct {
	DescID identity.ADT
	DescRN seqnum.ADT
}

// ImportSpec declares an imported Description namespace and its local alias.
type ImportSpec struct {
	DescNS    uniqsym.ADT
	AliasName symbol.ADT
}

// DeclSpec describes the shared Description declaration layer.
// A zero DescNS and nil ImpVars preserve the corresponding current values.
type DeclSpec struct {
	DescNS  uniqsym.ADT
	ImpVars []ImportSpec
}

// RootRec contains the persisted Description root reference and its namespace.
type RootRec struct {
	RootPtr RootPtr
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
