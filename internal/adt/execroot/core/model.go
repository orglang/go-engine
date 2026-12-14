// Package core defines the execution aggregate root reference.
package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

// RootPtr identifies an execution aggregate by its stable internal identity at a specific OCC revision.
type RootPtr struct {
	ExecID identity.ADT
	ExecRN seqnum.ADT
}

// New creates a pointer for a new execution aggregate.
func New() RootPtr {
	return RootPtr{ExecID: identity.New(), ExecRN: seqnum.New()}
}

// ExecRef identifies an execution by qualified name and carries the caller's expected OCC revision.
type ExecRef struct {
	ExecQN uniqsym.ADT
	ExecRN seqnum.ADT
}
