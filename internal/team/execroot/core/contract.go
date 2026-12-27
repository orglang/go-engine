package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

// API provides operations on a TeamRoot aggregate.
type API interface {
	EditTeam(context.Context, execroot.RootRef, TeamSpec) (TeamRec, error)
	RetrieveTeam(context.Context, execroot.RootRef) (TeamRec, error)
	EditDuty(context.Context, PosnPtr, DutySpec) (DutyRec, error)
}
