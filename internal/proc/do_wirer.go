package proc

import (
	"log/slog"

	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	descimpadapter "orglang/go-engine/internal/proc/descimp/adapter"
	descrootadapter "orglang/go-engine/internal/proc/descroot/adapter"
	desccore "orglang/go-engine/internal/proc/descroot/core"
	descterm "orglang/go-engine/internal/proc/descterm/adapter"
	desctermcore "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/adapter"
	desctypecore "orglang/go-engine/internal/proc/desctype/core"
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
		if err != nil {
			return nil, err
		}
		imports, err := do.InvokeNamed[descimp.Repo](i, "proc-descimp")
		if err != nil {
			return nil, err
		}
		typeRepo, err := do.Invoke[desctypecore.TypeRepo](i)
		if err != nil {
			return nil, err
		}
		typeDec, err := do.Invoke[desctypecore.DecRepo](i)
		if err != nil {
			return nil, err
		}
		typeSig, err := do.Invoke[desctypecore.SigRepo](i)
		if err != nil {
			return nil, err
		}
		typeDef, err := do.Invoke[desctypecore.DefRepo](i)
		if err != nil {
			return nil, err
		}
		typeExpr, err := do.Invoke[desctypecore.ExprRepo](i)
		if err != nil {
			return nil, err
		}
		termRepo, err := do.Invoke[desctermcore.TermRepo](i)
		if err != nil {
			return nil, err
		}
		termDec, err := do.Invoke[desctermcore.DecRepo](i)
		if err != nil {
			return nil, err
		}
		termSig, err := do.Invoke[desctermcore.SigRepo](i)
		if err != nil {
			return nil, err
		}
		termDef, err := do.Invoke[desctermcore.DefRepo](i)
		if err != nil {
			return nil, err
		}
		termExpr, err := do.Invoke[desctermcore.ExprRepo](i)
		if err != nil {
			return nil, err
		}
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		return desccore.NewService(desccore.ServiceDeps{
			RootRepo: root, ImportRepo: imports,
			TypeRepo: typeRepo, TypeDecRepo: typeDec, TypeSigRepo: typeSig, TypeDefRepo: typeDef, TypeExprRepo: typeExpr,
			TermRepo: termRepo, TermDecRepo: termDec, TermSigRepo: termSig, TermDefRepo: termDef, TermExprRepo: termExpr,
			Transactor: transactor,
		}), nil
	}),
)
