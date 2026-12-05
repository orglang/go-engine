package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	decRepo DecRepo
	sigRepo SigRepo
	descRootRepo descroot.Repo
	transactor tx.Transactor
}

func NewService(decRepo DecRepo, sigRepo SigRepo, rootRepo descroot.Repo, transactor tx.Transactor) API {
	return &service{decRepo: decRepo, sigRepo: sigRepo, descRootRepo: rootRepo, transactor: transactor}
}

var _ API = (*service)(nil)
