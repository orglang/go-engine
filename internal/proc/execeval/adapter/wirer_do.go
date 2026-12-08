package adapter

import (
	"log/slog"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	"orglang/go-engine/internal/proc/execeval/core"
	do.Lazy[ProcessExecutionOgenHandler](func(i do.Injector) (ProcessExecutionOgenHandler, error) {
		controller, err := do.Invoke[*controllerOgen](i)
		if err != nil {
			return nil, err
		}
		return controller, nil
	}),
)

// Package registers the process evaluation repository, service, and HTTP controllers.
var Package = do.Package(
	do.Lazy[core.Repo](func(i do.Injector) (core.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewDaoPgx(logger), nil
	}),
	do.Lazy[core.API](func(i do.Injector) (core.API, error) {
		evalRepo, err := do.Invoke[core.Repo](i)
		if err != nil {
			return nil, err
		}
		commRepo, err := do.Invoke[execcomm.Repo](i)
		if err != nil {
			return nil, err
		}
		termRepo, err := do.Invoke[descterm.TermRepo](i)
		if err != nil {
			return nil, err
		}
		decRepo, err := do.Invoke[descterm.DecRepo](i)
		if err != nil {
			return nil, err
		}
		typeRepo, err := do.Invoke[desctype.TypeRepo](i)
		if err != nil {
			return nil, err
		}
		exprRepo, err := do.Invoke[desctype.ExprRepo](i)
		if err != nil {
			return nil, err
		}
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return core.NewService(evalRepo, commRepo, termRepo, decRepo, typeRepo, exprRepo, transactor, logger), nil
	}),
	do.Lazy[GeneratedController](func(i do.Injector) (GeneratedController, error) {
		api, err := do.Invoke[core.API](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerEcho(api, logger), nil
	}),
	do.Lazy[*controllerOgen](func(i do.Injector) (*controllerOgen, error) {
		api, err := do.Invoke[core.API](i)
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
