package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

func (s *service) EditAgcy(_ context.Context, _ execroot.RootPtr, _ AgcySpec) (execroot.RootPtr, error) {
	return execroot.RootPtr{}, nil
}
