// Package core defines the TeamRoot aggregate and its child entities.
package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

// TeamSpec describes a partial set of Position changes for a TeamRoot.
// Positions omitted from the specification remain unchanged.
type TeamSpec struct {
	TeamQN    uniqsym.ADT
	Positions []PosnSpec
}

// PosnSpec creates or updates a Position and its AgcyRoot assignment.
// A zero PosnID requests creation; a zero AgcyPtr leaves the Position unassigned.
type PosnSpec struct {
	PosnID  identity.ADT
	AgcyPtr execroot.RootPtr
}

// TeamRec is the current state of a TeamRoot and all its Positions.
type TeamRec struct {
	execroot.RootRec
	TeamQN    uniqsym.ADT
	Positions []PosnRec
}

// PosnPtr identifies a Position within its owning TeamRoot.
type PosnPtr struct {
	execroot.RootPtr
	PosnID identity.ADT
}

// PosnRec is the current state of a Position and its AgcyRoot assignment.
type PosnRec struct {
	PosnPtr
	AgcyPtr execroot.RootPtr
}

// DutySpec adds responsibility links from a Position to process executions
// and process evaluations. Existing links are retained.
type DutySpec struct {
	ProcExec  []execroot.RootPtr
	ProcEvals []execroot.EvalPtr
}

// DutyRec contains the complete current responsibility links for a Position.
type DutyRec struct {
	PosnPtr
	ProcExec  []execroot.RootPtr
	ProcEvals []execroot.EvalPtr
}
