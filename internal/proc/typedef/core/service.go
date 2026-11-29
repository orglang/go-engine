package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/uniqsym"
)

type API interface {
	CreateProgram(context.Context, uniqsym.ADT) (progroot.RootRef, error)
	Create(context.Context, progroot.RootRef, DefSpec) (DefSnap, error)
	Modify(context.Context, DefSnap) (DefSnap, error)
	RetrieveSnap(context.Context, identity.ADT) (DefSnap, error)
	RetreiveRefs(context.Context) ([]identity.ADT, error)
}

type service struct {
	typeDefRepo  Repo
	progRootRepo progroot.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

func newAPI() API { return new(service) }

func NewService(typeDefRepo Repo, progRootRepo progroot.Repo, transactor tx.Transactor, log *slog.Logger) API {
	return &service{typeDefRepo: typeDefRepo, progRootRepo: progRootRepo, transactor: transactor, log: log}
}
