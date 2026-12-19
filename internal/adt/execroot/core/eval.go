package core

import identity "orglang/go-engine/internal/adt/identity/core"

// EvalPtr identifies one Evaluation within an Execution aggregate.
type EvalPtr struct {
	EvalID identity.ADT
	RootPtr
}
