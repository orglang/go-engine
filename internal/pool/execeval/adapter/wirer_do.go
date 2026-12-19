package adapter

import (
	"context"
	"log/slog"

	"github.com/alitto/pond/v2"
	"github.com/samber/do/v2"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

// Package registers the execution repository, service, broker, and Ogen handler.
// Broker subscription remains an explicit composition step.
var Package = do.Package(
	do.Lazy[execeval.Repo](func(i do.Injector) (execeval.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewDaoPgx(logger), nil
	}),
	do.Lazy[execeval.VarRepo](func(i do.Injector) (execeval.VarRepo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewVarDaoPgx(logger), nil
	}),
	do.Lazy[execeval.Broker](func(i do.Injector) (execeval.Broker, error) {
		pool, err := do.Invoke[pond.Pool](i)
		if err != nil {
			return nil, err
		}
		taskCtx, err := do.Invoke[context.Context](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newPondBroker(taskCtx, pool, logger), nil
	}),
	do.Lazy[execeval.API](func(i do.Injector) (execeval.API, error) {
		evalRepo, err := do.Invoke[execeval.Repo](i)
		if err != nil {
			return nil, err
		}
		broker, err := do.Invoke[execeval.Broker](i)
		if err != nil {
			return nil, err
		}
		varRepo, err := do.Invoke[execeval.VarRepo](i)
		if err != nil {
			return nil, err
		}
		commRepo, err := do.Invoke[execcomm.Repo](i)
		if err != nil {
			return nil, err
		}
		exprRepo, err := do.Invoke[desctype.ExprRepo](i)
		if err != nil {
			return nil, err
		}
		procRepo, err := do.Invoke[procexeceval.Repo](i)
		if err != nil {
			return nil, err
		}
		termRepo, err := do.Invoke[descterm.TermRepo](i)
		if err != nil {
			return nil, err
		}
		procTermRepo, err := do.Invoke[procdescterm.TermRepo](i)
		if err != nil {
			return nil, err
		}
		decRepo, err := do.Invoke[descterm.DecRepo](i)
		if err != nil {
			return nil, err
		}
		sigRepo, err := do.Invoke[descterm.SigRepo](i)
		if err != nil {
			return nil, err
		}
		execRootRepo, err := do.Invoke[execroot.Repo](i)
		if err != nil {
			return nil, err
		}
		procExecRootRepo, err := do.InvokeNamed[execroot.Repo](i, "proc-execroot")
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
		return execeval.NewService(execeval.ServiceDeps{
			ExecEvalRepo:     evalRepo,
			ExecEvalBroker:   broker,
			ExecVarRepo:      varRepo,
			ExecCommRepo:     commRepo,
			ExprRepo:         exprRepo,
			ProcEvalRepo:     procRepo,
			ProcTermRepo:     procTermRepo,
			TermRepo:         termRepo,
			DecRepo:          decRepo,
			SigRepo:          sigRepo,
			ExecRootRepo:     execRootRepo,
			ProcExecRootRepo: procExecRootRepo,
			Transactor:       transactor,
			Logger:           logger,
		}), nil
	}),
	do.Lazy[*controllerOgen](func(i do.Injector) (*controllerOgen, error) {
		api, err := do.Invoke[execeval.API](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newControllerOgen(api, logger), nil
	}),
	do.Lazy[execroot.Repo](func(i do.Injector) (execroot.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewExecRootDaoPgx(logger), nil
	}),
	do.Lazy[PoolExecOgenHandler](func(i do.Injector) (PoolExecOgenHandler, error) {
		controller, err := do.Invoke[*controllerOgen](i)
		if err != nil {
			return nil, err
		}
		return controller, nil
	}),
)

// SubscribeBroker connects the asynchronous broker to the resolved service.
// The application composition root must call this after registering Package.
func SubscribeBroker(i do.Injector) error {
	broker, err := do.Invoke[execeval.Broker](i)
	if err != nil {
		return err
	}
	api, err := do.Invoke[execeval.API](i)
	if err != nil {
		return err
	}
	broker.Subscribe(api)
	return nil
}
