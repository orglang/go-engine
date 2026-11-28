package core

import (
	"context"

	"orglang/go-engine/internal/adt/identity"
)

type API interface {
	RetrieveDefinition(context.Context, identity.ADT) (DefSpec, error)
}
