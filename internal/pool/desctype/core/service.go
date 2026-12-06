package core

import (
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
)

type service struct {
	typeRepo     TypeRepo
	decRepo      DecRepo
	sigRepo      SigRepo
	defRepo      DefRepo
	exprRepo     ExprRepo
	descRootRepo descroot.Repo
	transactor   tx.Transactor
}

func NewService(typeRepo TypeRepo, decRepo DecRepo, sigRepo SigRepo, defRepo DefRepo, exprRepo ExprRepo, rootRepo descroot.Repo, transactor tx.Transactor) API {
	return &service{typeRepo: typeRepo, decRepo: decRepo, sigRepo: sigRepo, defRepo: defRepo, exprRepo: exprRepo, descRootRepo: rootRepo, transactor: transactor}
}

var _ API = (*service)(nil)
