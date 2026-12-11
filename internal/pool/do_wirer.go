package pool

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	desccore "orglang/go-engine/internal/pool/descroot/core"
	desctypecore "orglang/go-engine/internal/pool/desctype/core"
	desctermcore "orglang/go-engine/internal/pool/descterm/core"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/lib/wp"
	descimpadapter "orglang/go-engine/internal/pool/descimp/adapter"
	descrootadapter "orglang/go-engine/internal/pool/descroot/adapter"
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
	do.Lazy[desccore.API](func(i do.Injector) (desccore.API, error) {
		root, err := do.InvokeNamed[descroot.Repo](i, "pool-descroot")
		if err != nil { return nil, err }
		imports, err := do.InvokeNamed[descimp.Repo](i, "pool-descimp")
		if err != nil { return nil, err }
		typeRepo, err := do.Invoke[desctypecore.TypeRepo](i)
		if err != nil { return nil, err }
		typeDec, err := do.Invoke[desctypecore.DecRepo](i)
		if err != nil { return nil, err }
		typeSig, err := do.Invoke[desctypecore.SigRepo](i)
		if err != nil { return nil, err }
		typeDef, err := do.Invoke[desctypecore.DefRepo](i)
		if err != nil { return nil, err }
		typeExpr, err := do.Invoke[desctypecore.ExprRepo](i)
		if err != nil { return nil, err }
		termRepo, err := do.Invoke[desctermcore.TermRepo](i)
		if err != nil { return nil, err }
		termDec, err := do.Invoke[desctermcore.DecRepo](i)
		if err != nil { return nil, err }
		termSig, err := do.Invoke[desctermcore.SigRepo](i)
		if err != nil { return nil, err }
		termDef, err := do.Invoke[desctermcore.DefRepo](i)
		if err != nil { return nil, err }
		termExpr, err := do.Invoke[desctermcore.ExprRepo](i)
		if err != nil { return nil, err }
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil { return nil, err }
		return desccore.NewService(desccore.ServiceDeps{
			RootRepo: root, ImportRepo: imports,
			TypeRepo: typeRepo, TypeDecRepo: typeDec, TypeSigRepo: typeSig, TypeDefRepo: typeDef, TypeExprRepo: typeExpr,
			TermRepo: termRepo, TermDecRepo: termDec, TermSigRepo: termSig, TermDefRepo: termDef, TermExprRepo: termExpr,
			Transactor: transactor,
		}), nil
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
