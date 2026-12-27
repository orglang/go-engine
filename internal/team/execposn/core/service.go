package core

import "context"

type service struct{}

// ServiceDeps contains dependencies required by the Position service.
type ServiceDeps struct{}

// NewService creates the Position service.
func NewService(_ ServiceDeps) API {
	return &service{}
}

var _ API = (*service)(nil)

func (*service) EditDuty(_ context.Context, _ PosnPtr, _ DutySpec) (DutyRec, error) {
	return DutyRec{}, ErrNotImplemented
}
