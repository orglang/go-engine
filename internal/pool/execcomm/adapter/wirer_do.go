package adapter

import (
	"log/slog"

	"github.com/samber/do/v2"

	execcomm "orglang/go-engine/internal/pool/execcomm/core"
)

// Package registers the pool communication repository.
var Package = do.Package(
	do.Lazy[execcomm.Repo](func(i do.Injector) (execcomm.Repo, error) {
		logger, err := do.Invoke[*slog.Logger](i)
		if err != nil {
			return nil, err
		}
		return NewDaoPgx(logger), nil
	}),
)
