package proc

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	desccore "orglang/go-engine/internal/proc/descroot/core"
	desctypecore "orglang/go-engine/internal/proc/desctype/core"
	desctermcore "orglang/go-engine/internal/proc/descterm/core"
	"orglang/go-engine/internal/lib/tx"
	descimpadapter "orglang/go-engine/internal/proc/descimp/adapter"
	descrootadapter "orglang/go-engine/internal/proc/descroot/adapter"
	descterm "orglang/go-engine/internal/proc/descterm/adapter"
	desctype "orglang/go-engine/internal/proc/desctype/adapter"
	execcomm "orglang/go-engine/internal/proc/execcomm/adapter"
	execeval "orglang/go-engine/internal/proc/execeval/adapter"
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
	do.Lazy[desccore.API](func(i do.Injector) (desccore.API, error) {
		root, err := do.InvokeNamed[descroot.Repo](i, "proc-descroot")
		if err != nil { return nil, err }
		imports, err := do.InvokeNamed[descimp.Repo](i, "proc-descimp")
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

// RegisterRoutes mounts the remaining legacy generated process API routes on
// the Echo server. It is retained only for adapters not yet migrated to Ogen.
func RegisterRoutes(server *echo.Echo, i do.Injector) error {
	if err := descterm.RegisterRoutes(server, i); err != nil {
		return err
	}
	typeDefController, err := do.Invoke[desctype.GeneratedController](i)
	if err != nil {
		return err
	}
	return desctype.RegisterGeneratedRoutes(server, typeDefController)
}
