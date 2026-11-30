// Package core defines the execution aggregate root reference.
package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

// RootRef identifies an execution aggregate at a specific OCC revision.
// Executions and their connections are owned by this aggregate.
type RootRef struct {
	ExecID identity.ADT
	ExecRN seqnum.ADT
}

// New creates a reference for a new execution aggregate.
func New() RootRef {
	return RootRef{ExecID: identity.New(), ExecRN: seqnum.New()}
}
