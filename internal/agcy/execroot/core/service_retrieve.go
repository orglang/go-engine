package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
)

func (s *service) RetrieveAgcy(_ context.Context, _ execroot.RootPtr) (AgcyRec, error) {
	return AgcyRec{}, nil
}
