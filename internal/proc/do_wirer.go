package proc

import (
	"errors"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	descimpadapter "orglang/go-engine/internal/proc/descimp/adapter"
	descrootadapter "orglang/go-engine/internal/proc/descroot/adapter"
	descagg "orglang/go-engine/internal/proc/descroot/core"
	desctermcore "orglang/go-engine/internal/proc/descterm/core"
	desctypecore "orglang/go-engine/internal/proc/desctype/core"
	descterm "orglang/go-engine/internal/proc/descterm/adapter"
	desctype "orglang/go-engine/internal/proc/desctype/adapter"
	execcomm "orglang/go-engine/internal/proc/execcomm/adapter"
	execeval "orglang/go-engine/internal/proc/execeval/adapter"
	"orglang/go-engine/internal/lib/tx"
)

// Package is the process-domain composition boundary. It registers the
// persistence adapters and services currently used by production endpoints.
var Package = do.Package(
	execcomm.Package,
	do.LazyNamed[descimp.Repo]("proc-descimp", func(i do.Injector) (descimp.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return descimpadapter.NewDaoPgx(logger), nil
	}),
	do.LazyNamed[descroot.Repo]("proc-descroot", func(i do.Injector) (descroot.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return descrootadapter.NewDaoPgx(logger), nil
	}),
	execeval.Package,
	descterm.Package,
	desctype.Package,
	do.Lazy[descagg.API](func(i do.Injector) (descagg.API, error) {
		root, err := do.InvokeNamed[descroot.Repo](i, "proc-descroot")
		if err != nil {
			return nil, err
		}
		imports, err := do.InvokeNamed[descimp.Repo](i, "proc-descimp")
		if err != nil {
			return nil, err
		}
		typeAPI, err := do.Invoke[desctypecore.API](i)
		if err != nil {
			return nil, err
		}
		typeTx, ok := typeAPI.(desctypecore.TxAPI)
		if !ok {
			return nil, errors.New("process Type service does not support transaction-scoped creation")
		}
		termAPI, err := do.Invoke[desctermcore.API](i)
		if err != nil {
			return nil, err
		}
		termTx, ok := termAPI.(desctermcore.TxAPI)
		if !ok {
			return nil, errors.New("process Term service does not support transaction-scoped creation")
		}
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		return descagg.NewService(root, imports, typeTx, termTx, transactor), nil
	}),
)

// RegisterRoutes resolves the process HTTP adapters and mounts the currently
// migrated API and server-rendered routes on the application's Echo server.
// It is an explicit composition function; it does not start an HTTP listener.
func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	evalController, err := do.Invoke[execeval.GeneratedController](i)
	if err != nil {
		return err
	}
	if err := descterm.RegisterRoutes(server, i); err != nil {
		return err
	}
	typeDefController, err := do.Invoke[desctype.GeneratedController](i)
	if err != nil {
		return err
	}
	typeDefPresenter, err := do.Invoke[desctype.Presenter](i)
	if err != nil {
		return err
	}
	if err := execeval.RegisterGeneratedRoutes(server, evalController); err != nil {
		return err
	}
	if err := desctype.RegisterGeneratedRoutes(server, typeDefController); err != nil {
		return err
	}
	return desctype.RegisterPresenterRoutes(server, typeDefPresenter)
}
