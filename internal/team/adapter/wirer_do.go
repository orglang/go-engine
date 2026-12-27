package adapter

import (
	"github.com/samber/do/v2"

	"orglang/go-engine/internal/team/execroot/core"
)

// Package registers the TeamRoot core service and its transport adapters.
var Package = do.Package(
	do.Lazy[core.API](func(do.Injector) (core.API, error) {
		return core.NewService(core.ServiceDeps{}), nil
	}),
)
