// Package core defines the execution aggregate root reference and record.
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

// EvalPtr identifies an Evaluation and its associated Execution root.
type EvalPtr struct {
	EvalID identity.ADT
	RootPtr
}

// RootRec persists the stable identity and current revision of an Execution aggregate.
type RootRec struct {
	RootPtr
}

// RootRef identifies an execution by qualified name and expected OCC revision.
type RootRef struct {
	ExecQN uniqsym.ADT
	ExecRN seqnum.ADT
}

// New creates a pointer for a new execution aggregate.
func New() RootPtr {
	return RootPtr{ExecID: identity.New(), ExecRN: seqnum.New()}
}
