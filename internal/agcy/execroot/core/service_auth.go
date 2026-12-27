package core

import (
	"context"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/token"
)

func (s *service) AuthAgcy(_ context.Context, _ execroot.RootPtr, _ SessSpec) (token.ADT, error) {
	return token.Zero, nil
}
