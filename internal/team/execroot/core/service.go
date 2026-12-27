package core

import (
	"context"
	"errors"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

type service struct{}

// ServiceDeps contains dependencies required by the TeamRoot service.
type ServiceDeps struct{}

// NewService creates the TeamRoot service.
func NewService(_ ServiceDeps) API {
	return &service{}
}

var _ API = (*service)(nil)

var ErrNotImplemented = errors.New("team operation not implemented")

func (*service) EditTeam(_ context.Context, _ execroot.RootRef, _ TeamSpec) (TeamRec, error) {
	return TeamRec{}, ErrNotImplemented
}

func (*service) RetrieveTeam(_ context.Context, _ execroot.RootRef) (TeamRec, error) {
	return TeamRec{}, ErrNotImplemented
}

func (*service) EditDuty(_ context.Context, _ PosnPtr, _ DutySpec) (DutyRec, error) {
	return DutyRec{}, ErrNotImplemented
}
