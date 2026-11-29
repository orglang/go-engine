package core

import (
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
)

type service struct {
	typeDefRepo  Repo
	progRootRepo progroot.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

// for compilation purposes
func newAPI() API {
	return new(service)
}

func NewService(
	typeDefRepo Repo,
	progRootRepo progroot.Repo,
	transactor tx.Transactor,
	log *slog.Logger,
) API {
	return &service{typeDefRepo: typeDefRepo, progRootRepo: progRootRepo, transactor: transactor, log: log}
}
