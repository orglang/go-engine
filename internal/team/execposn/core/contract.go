package core

import "context"

// API provides operations on a Position within its owning TeamRoot.
type API interface {
	EditDuty(context.Context, PosnPtr, DutySpec) (DutyRec, error)
}
