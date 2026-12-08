package adapter

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

var Package = do.Package(
	do.Lazy[*repoPgx](func(i do.Injector) (*repoPgx, error) {
		log, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewRepoPgx(log), nil
	}),
	do.Lazy[core.TermRepo](func(i do.Injector) (core.TermRepo, error) { return do.Invoke[*repoPgx](i) }),
	do.Lazy[core.DecRepo](func(i do.Injector) (core.DecRepo, error) { return do.Invoke[*repoPgx](i) }),
	do.Lazy[core.SigRepo](func(i do.Injector) (core.SigRepo, error) { return do.Invoke[*repoPgx](i) }),
	do.Lazy[core.DefRepo](func(i do.Injector) (core.DefRepo, error) { return do.Invoke[*repoPgx](i) }),
	do.Lazy[core.ExprRepo](func(i do.Injector) (core.ExprRepo, error) { return do.Invoke[*repoPgx](i) }),
	do.Lazy[core.API](func(i do.Injector) (core.API, error) {
		term, err := do.Invoke[core.TermRepo](i)
		if err != nil {
			return nil, err
		}
		dec, err := do.Invoke[core.DecRepo](i)
		if err != nil {
			return nil, err
		}
		sig, err := do.Invoke[core.SigRepo](i)
		if err != nil {
			return nil, err
		}
		def, err := do.Invoke[core.DefRepo](i)
		if err != nil {
			return nil, err
		}
		expr, err := do.Invoke[core.ExprRepo](i)
		if err != nil {
			return nil, err
		}
		root, err := do.InvokeNamed[descroot.Repo](i, "proc-descroot")
		if err != nil {
			return nil, err
		}
		imports, err := do.InvokeNamed[descimp.Repo](i, "proc-descimp")
		if err != nil {
			return nil, err
		}
		types, err := do.Invoke[desctype.TypeRepo](i)
		if err != nil {
			return nil, err
		}
		txr, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		return core.NewService(core.ServiceDeps{
			TermRepo: term, DecRepo: dec, SigRepo: sig, DefRepo: def, ExprRepo: expr,
			DescRootRepo: root, DescImpRepo: imports, TypeRepo: types, Transactor: txr,
		}), nil
	}),
	do.Lazy[*controllerOgen](func(i do.Injector) (*controllerOgen, error) {
		api, err := do.Invoke[core.API](i)
		if err != nil {
			return nil, err
		}
		log, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerOgen(api, log), nil
	}),
	do.Lazy[GeneratedController](func(i do.Injector) (GeneratedController, error) {
		controller, err := do.Invoke[*controllerEcho](i)
		if err != nil {
			return nil, err
		}
		return controller, nil
	}),
	do.Lazy[*controllerEcho](func(i do.Injector) (*controllerEcho, error) {
		api, err := do.Invoke[core.API](i)
		if err != nil {
			return nil, err
		}
		log, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerEcho(api, log), nil
	}),
	do.Lazy[Presenter](func(i do.Injector) (Presenter, error) {
		api, err := do.Invoke[core.API](i)
		if err != nil {
			return nil, err
		}
		log, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newPresenter(api, log)
	}),
	do.Lazy[ProcessTermOgenHandler](func(i do.Injector) (ProcessTermOgenHandler, error) {
		controller, err := do.Invoke[*controllerOgen](i)
		if err != nil {
			return nil, err
		}
		return controller, nil
	}),
)

func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	controller, err := do.Invoke[*controllerEcho](i)
	if err != nil {
		return err
	}
	if err := RegisterGeneratedRoutes(server, controller); err != nil {
		return err
	}
	presenter, err := do.Invoke[Presenter](i)
	if err != nil {
		return err
	}
	return RegisterPresenterRoutes(server, presenter)
}
