package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
)

// RootRef addresses an Agency by its symbolic name and expected revision.
type RootRef struct {
	AgcySN symbol.ADT
	AgcyRN seqnum.ADT
}

// RootPtr identifies an Agency by its stable ID at a specific revision.
type RootPtr struct {
	AgcyID identity.ADT
	AgcyRN seqnum.ADT
}

// RootSpec describes the mutable data of an Agency.
type RootSpec struct {
	AgcySN symbol.ADT
}

// RootRec contains the persisted Agency pointer and its symbolic name.
type RootRec struct {
	AgcyPtr RootPtr
	AgcySN  symbol.ADT
}

// New creates a pointer for a new Agency aggregate.
func New() RootPtr {
	return RootPtr{AgcyID: identity.New(), AgcyRN: seqnum.New()}
}

// ValidateRef checks the expected revision after the repository has resolved
// the case-insensitive symbolic-name reference.
func (rec RootRec) ValidateRef(ref RootRef) error {
	if ref.AgcySN == symbol.Zero || rec.AgcyPtr.AgcyRN != ref.AgcyRN {
		return ErrConcurrentModification
	}
	return nil
}
