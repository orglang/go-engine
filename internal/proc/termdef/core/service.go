package core

import (
	"orglang/go-engine/internal/lib/tx"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type service struct {
	termDecRepo termdec.Repo
	termDefRepo Repo
	transactor  tx.Transactor
}

func NewService(termDecRepo termdec.Repo, termDefRepo Repo, transactor tx.Transactor) API {
	return &service{
		termDecRepo: termDecRepo,
		termDefRepo: termDefRepo,
		transactor:  transactor,
	}
}

var _ API = (*service)(nil)
