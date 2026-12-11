package adapter

import (
	"log/slog"

	"github.com/samber/do/v2"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	coreprog "orglang/go-engine/internal/prog/core"
)

// OgenHandler is the Program operation group implemented by the Ogen adapter.
type OgenHandler interface {
	ogenapi.ProgramHandler
}

// Package registers the program service and its Ogen transport adapter.
var Package = do.Package(
	do.Lazy[coreprog.API](func(i do.Injector) (coreprog.API, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return coreprog.NewService(logger), nil
	}),
	do.Lazy[OgenHandler](func(i do.Injector) (OgenHandler, error) {
		api, err := do.Invoke[coreprog.API](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerOgen(api, logger), nil
	}),
)
