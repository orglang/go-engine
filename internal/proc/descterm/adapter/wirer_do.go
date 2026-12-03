package adapter

import (
	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	termdec "orglang/go-engine/internal/proc/termdec/adapter"
	termdef "orglang/go-engine/internal/proc/termdef/adapter"
	termdecCore "orglang/go-engine/internal/proc/termdec/core"
	termdefCore "orglang/go-engine/internal/proc/termdef/core"
)

// Package composes declaration and definition adapters as one domain capability.
var Package = do.Package(termdec.Package, termdef.Package)

func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	defController, err := do.Invoke[*termdef.DefinitionController](i)
	if err != nil {
		return err
	}
	decPresenter, err := do.Invoke[termdec.Presenter](i)
	if err != nil {
		return err
	}
	decController, err := do.Invoke[*termdec.Controller](i)
	if err != nil {
		return err
	}
	if err := termdec.RegisterGeneratedRoutes(server, decController); err != nil {
		return err
	}
	if err := termdef.RegisterGeneratedRoutes(server, defController); err != nil {
		return err
	}
	if err := termdec.RegisterPresenterRoutes(server, decPresenter); err != nil {
		return err
	}
	_ = termdecCore.API(nil)
	_ = termdefCore.API(nil)
	return nil
}
