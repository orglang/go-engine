package core

import (
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/pool/desctype/core"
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

type ServiceDeps struct {
	TermRepo     TermRepo
	DecRepo      DecRepo
	SigRepo      SigRepo
	DefRepo      DefRepo
	ExprRepo     ExprRepo
	DescRootRepo descroot.Repo
	DescImpRepo  descimp.Repo
	TypeRepo     desctype.TypeRepo
	Transactor   tx.Transactor
}

func NewService(deps ServiceDeps) API {
	return &service{
		termRepo: deps.TermRepo, decRepo: deps.DecRepo, sigRepo: deps.SigRepo,
		defRepo: deps.DefRepo, exprRepo: deps.ExprRepo, descRootRepo: deps.DescRootRepo,
		descImpRepo: deps.DescImpRepo, typeRepo: deps.TypeRepo, transactor: deps.Transactor,
	}
}

var _ API = (*service)(nil)
