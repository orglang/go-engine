package core

import (
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	descRootRepo descroot.Repo
	termDefRepo  Repo
	transactor   tx.Transactor
}

func NewService(descRootRepo descroot.Repo, termDefRepo Repo, transactor tx.Transactor) API {
	return &service{descRootRepo: descRootRepo, termDefRepo: termDefRepo, transactor: transactor}
}

var _ API = (*service)(nil)
