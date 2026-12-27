// Package core defines the TeamRoot aggregate.
package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/uniqsym"
	execposn "orglang/go-engine/internal/team/execposn/core"
)

// TeamSpec describes a partial set of Position changes for a TeamRoot.
// Positions omitted from the specification remain unchanged.
type TeamSpec struct {
	TeamQN    uniqsym.ADT
	Positions []execposn.PosnSpec
}

// TeamRec is the current state of a TeamRoot and all its Positions.
type TeamRec struct {
	execroot.RootRec
	TeamQN    uniqsym.ADT
	Positions []execposn.PosnRec
}
