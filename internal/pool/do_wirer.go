package pool

import (
	"errors"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/lib/wp"
	descimpadapter "orglang/go-engine/internal/pool/descimp/adapter"
	descrootadapter "orglang/go-engine/internal/pool/descroot/adapter"
	descagg "orglang/go-engine/internal/pool/descroot/core"
	desctermcore "orglang/go-engine/internal/pool/descterm/core"
	desctypecore "orglang/go-engine/internal/pool/desctype/core"
	descterm "orglang/go-engine/internal/pool/descterm/adapter"
	desctype "orglang/go-engine/internal/pool/desctype/adapter"
	execcomm "orglang/go-engine/internal/pool/execcomm/adapter"
	execeval "orglang/go-engine/internal/pool/execeval/adapter"
	execvar "orglang/go-engine/internal/pool/execvar/adapter"
)

var Package = do.Package(
	wp.Package,
	execcomm.Package,
	execvar.Package,
	execeval.Package,
	descterm.Package,
	desctype.Package,
	do.LazyNamed[descimp.Repo]("pool-descimp", func(i do.Injector) (descimp.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return descimpadapter.NewDaoPgx(logger), nil
	}),
	do.LazyNamed[descroot.Repo]("pool-descroot", func(i do.Injector) (descroot.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return descrootadapter.NewDaoPgx(logger), nil
	}),
	do.Lazy[descagg.API](func(i do.Injector) (descagg.API, error) {
		root, err := do.InvokeNamed[descroot.Repo](i, "pool-descroot")
		if err != nil {
			return nil, err
		}
		imports, err := do.InvokeNamed[descimp.Repo](i, "pool-descimp")
		if err != nil {
			return nil, err
		}
		typeAPI, err := do.Invoke[desctypecore.API](i)
		if err != nil {
			return nil, err
		}
		typeTx, ok := typeAPI.(desctypecore.TxAPI)
		if !ok {
			return nil, errors.New("pool Type service does not support transaction-scoped creation")
		}
		termAPI, err := do.Invoke[desctermcore.API](i)
		if err != nil {
			return nil, err
		}
		termTx, ok := termAPI.(desctermcore.TxAPI)
		if !ok {
			return nil, errors.New("pool Term service does not support transaction-scoped creation")
		}
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		return descagg.NewService(root, imports, typeTx, termTx, transactor), nil
	}),
)

func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	evalController, err := do.Invoke[execeval.Controller](i)
	if err != nil {
		return err
	}
	if err := execeval.RegisterRoutes(server, evalController); err != nil {
		return err
	}
	typeController, err := do.Invoke[desctype.GeneratedController](i)
	if err != nil {
		return err
	}
	if err := desctype.RegisterGeneratedRoutes(server, typeController); err != nil {
		return err
	}
	return descterm.RegisterRoutes(server, i)
}
