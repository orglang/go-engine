package core

import (
	"context"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
)

type API interface {
	Create(context.Context, DefSpec) (identity.ADT, progroot.RootRef, error)
}
