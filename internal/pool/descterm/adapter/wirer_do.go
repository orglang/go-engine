package adapter

import (
	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	termdec "orglang/go-engine/internal/pool/termdec/adapter"
	termdef "orglang/go-engine/internal/pool/termdef/adapter"
)

// Package composes declaration and definition adapters as one domain capability.
var Package = do.Package(termdec.Package, termdef.Package)

func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	decController, err := do.Invoke[termdec.GeneratedController](i)
	if err != nil {
		return err
	}
	if err := termdec.RegisterGeneratedRoutes(server, decController); err != nil {
		return err
	}
	defController, err := do.Invoke[termdef.GeneratedController](i)
	if err != nil {
		return err
	}
	return termdef.RegisterGeneratedRoutes(server, defController)
}
