package agcyroot

import (
	"log/slog"

	"github.com/samber/do/v2"

	agcyadapter "orglang/go-engine/internal/adt/agcyroot/adapter"
	agcycore "orglang/go-engine/internal/adt/agcyroot/core"
	"orglang/go-engine/internal/lib/tx"
)

var Package = do.Package(
	do.Lazy[agcycore.Repo](func(i do.Injector) (agcycore.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return agcyadapter.NewDaoPgx(logger), nil
	}),
	do.Lazy[agcycore.API](func(i do.Injector) (agcycore.API, error) {
		repo, err := do.Invoke[agcycore.Repo](i)
		if err != nil {
			return nil, err
		}
		transactor, err := do.Invoke[tx.Transactor](i)
		if err != nil {
			return nil, err
		}
		return agcycore.NewService(agcycore.ServiceDeps{
			RootRepo: repo, Transactor: transactor,
		}), nil
	}),
)
