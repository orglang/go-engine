package pool

import (
	"log/slog"

	"github.com/samber/do/v2"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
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
)

