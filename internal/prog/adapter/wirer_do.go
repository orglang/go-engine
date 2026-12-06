package adapter

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	webapi "orglang/go-engine/internal/app/web/api"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	coreprog "orglang/go-engine/internal/prog/core"
)

// Controller is the generated API contract implemented by the legacy Echo adapter.
// It remains wired while the application HTTP composition is migrated.
type Controller interface {
	webapi.ServerInterface
}

// OgenHandler is the Program operation group implemented by the Ogen adapter.
type OgenHandler interface {
	ogenapi.ProgramHandler
}

// Package registers the program service and both transport adapters during migration.
var Package = do.Package(
	do.Lazy[coreprog.API](func(i do.Injector) (coreprog.API, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return coreprog.NewService(logger), nil
	}),
	do.Lazy[Controller](func(i do.Injector) (Controller, error) {
		api, err := do.Invoke[coreprog.API](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerEcho(api, logger), nil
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

// RegisterRoutes mounts the legacy generated program endpoint on Echo while
// the application HTTP composition is migrated to the shared Ogen server.
func RegisterRoutes(e *echo.Echo, h Controller) error {
	registerGeneratedServer(e, h)
	return nil
}
