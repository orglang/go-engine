package core

import (
	"context"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type service struct {
	termRepo     TermRepo
	decRepo      DecRepo
	sigRepo      SigRepo
	defRepo      DefRepo
	exprRepo     ExprRepo
	descRootRepo descroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
}

func NewService(termRepo TermRepo, decRepo DecRepo, sigRepo SigRepo, defRepo DefRepo, exprRepo ExprRepo, descRootRepo descroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor) API {
	return &service{termRepo: termRepo, decRepo: decRepo, sigRepo: sigRepo, defRepo: defRepo, exprRepo: exprRepo, descRootRepo: descRootRepo, typeDefRepo: typeDefRepo, transactor: transactor}
}

var _ API = (*service)(nil)

func implicit[T any](ctx context.Context, t tx.Transactor, fn func(context.Context, tx.Conn) (T, error)) (T, error) {
	var v T
	err := t.ImplicitTx(ctx, func(c context.Context, x tx.Conn) error { var e error; v, e = fn(c, x); return e })
	return v, err
}
