package core

import (
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type service struct {
	termRepo     TermRepo
	decRepo      DecRepo
	sigRepo      SigRepo
	defRepo      DefRepo
	exprRepo     ExprRepo
	descRootRepo descroot.Repo
	descImpRepo  descimp.Repo
	typeRepo     desctype.TypeRepo
	transactor   tx.Transactor
}

func NewService(termRepo TermRepo, decRepo DecRepo, sigRepo SigRepo, defRepo DefRepo, exprRepo ExprRepo, descRootRepo descroot.Repo, descImpRepo descimp.Repo, typeRepo desctype.TypeRepo, transactor tx.Transactor) API {
	return &service{termRepo: termRepo, decRepo: decRepo, sigRepo: sigRepo, defRepo: defRepo, exprRepo: exprRepo, descRootRepo: descRootRepo, descImpRepo: descImpRepo, typeRepo: typeRepo, transactor: transactor}
}

var _ API = (*service)(nil)
