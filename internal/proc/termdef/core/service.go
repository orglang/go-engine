package core

import (
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type service struct {
	descRootRepo descroot.Repo
	termDecRepo  termdec.Repo
	termDefRepo  Repo
	transactor   tx.Transactor
}

func NewService(descRootRepo descroot.Repo, termDecRepo termdec.Repo, termDefRepo Repo, transactor tx.Transactor) API {
	return &service{descRootRepo: descRootRepo, termDecRepo: termDecRepo, termDefRepo: termDefRepo, transactor: transactor}
}

var _ API = (*service)(nil)
