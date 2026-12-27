package adapter

import (
	"github.com/samber/do/v2"

	teamposn "orglang/go-engine/internal/team/execposn/core"
	teamroot "orglang/go-engine/internal/team/execroot/core"
)

// Package registers TeamRoot and Position core services and their transport adapters.
var Package = do.Package(
	do.Lazy[teamroot.API](func(do.Injector) (teamroot.API, error) {
		return teamroot.NewService(teamroot.ServiceDeps{}), nil
	}),
	do.Lazy[teamposn.API](func(do.Injector) (teamposn.API, error) {
		return teamposn.NewService(teamposn.ServiceDeps{}), nil
	}),
)
