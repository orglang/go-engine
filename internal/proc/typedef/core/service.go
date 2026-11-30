package core

import (
	"log/slog"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	typeDefRepo  Repo
	descRootRepo descroot.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func newAPI() API { return new(service) }

func NewService(typeDefRepo Repo, descRootRepo descroot.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{typeDefRepo: typeDefRepo, descRootRepo: descRootRepo, transactor: transactor, log: log}
}
