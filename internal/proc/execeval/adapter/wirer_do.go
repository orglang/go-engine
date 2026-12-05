package adapter

import (
	"log/slog"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	"orglang/go-engine/internal/proc/ent"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	"orglang/go-engine/internal/proc/execeval/core"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

// Package registers the process evaluation repository, service, and HTTP controller.
var Package = do.Package(
	do.Lazy[core.Repo](func(i do.Injector) (core.Repo, error) {
		client, err := do.Invoke[*ent.Client](i)
		if err != nil {
			return nil, err
		}
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return newDaoEnt(client, logger), nil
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
		typeDefRepo, err := do.Invoke[typedef.Repo](i)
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
		return core.NewService(evalRepo, commRepo, termRepo, decRepo, typeDefRepo, transactor, logger), nil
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
)
