package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/tx"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type service struct {
	decRepo      DecRepo
	sigRepo      SigRepo
	defRepo      DefRepo
	exprRepo     ExprRepo
	descRootRepo descroot.Repo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
}

func NewService(decRepo DecRepo, sigRepo SigRepo, defRepo DefRepo, exprRepo ExprRepo, descRootRepo descroot.Repo, typeDefRepo typedef.Repo, transactor tx.Transactor) API {
	return &service{decRepo: decRepo, sigRepo: sigRepo, defRepo: defRepo, exprRepo: exprRepo, descRootRepo: descRootRepo, typeDefRepo: typeDefRepo, transactor: transactor}
}

var _ API = (*service)(nil)

func implicit[T any](ctx context.Context, transactor tx.Transactor, fn func(context.Context, tx.Conn) (T, error)) (T, error) {
	var value T
	err := transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		var err error
		value, err = fn(txCtx, conn)
		return err
	})
	return value, err
}
