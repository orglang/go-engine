package adapter

import (
	"log/slog"

	"github.com/samber/do/v2"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	"orglang/go-engine/internal/proc/execeval/core"
)

// Package registers the process evaluation repository, service, and Ogen handler.
var Package = do.Package(
	do.LazyNamed[execroot.Repo]("proc-execroot", func(i do.Injector) (execroot.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewExecRootDaoPgx(logger), nil
	}),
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
		execRootRepo, err := do.InvokeNamed[execroot.Repo](i, "proc-execroot")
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
		return core.NewService(core.ServiceDeps{
			ExecEvalRepo: evalRepo,
			ExecRootRepo: execRootRepo,
			CommRepo:     commRepo,
			TermRepo:     termRepo,
			DecRepo:      decRepo,
			TypeRepo:     typeRepo,
			ExprRepo:     exprRepo,
			Transactor:   transactor,
			Logger:       logger,
		}), nil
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
	do.Lazy[ProcessExecOgenHandler](func(i do.Injector) (ProcessExecOgenHandler, error) {
		controller, err := do.Invoke[*controllerOgen](i)
		if err != nil {
			return nil, err
		}
		return controller, nil
	}),
)
