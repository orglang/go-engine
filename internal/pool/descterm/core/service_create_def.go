package core

import (
	"context"
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootRef, termName symbol.ADT, spec ExprSpec) (TermRef, error) {
	var created TermRef
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil { return err }
		next := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		var err error
		created, err = s.CreateDefInTx(txCtx, conn, next, termName, spec)
		return err
	})
	if err != nil { return TermRef{}, err }
	return created, nil
}

// CreateDefInTx creates a Term Definition without opening a transaction or
// advancing the Description revision.
func (s *service) CreateDefInTx(ctx context.Context, conn tx.Conn, rootRef descroot.RootRef, termName symbol.ADT, spec ExprSpec) (TermRef, error) {
	exprRec, err := ConvertSpecToRec(spec)
	if err != nil { return TermRef{}, err }
	initialRoot, err := s.descRootRepo.GetRecByID(ctx, conn, rootRef.DescID)
	if err != nil { return TermRef{}, err }
	if initialRoot.DescRef.DescRN != rootRef.DescRN { return TermRef{}, descroot.ErrConcurrentModification }
	termQN := initialRoot.DescNS.New(termName)
	termRec, err := s.termRepo.GetTermByQN(ctx, conn, termQN)
	if err != nil {
		if !errors.Is(err, ErrTermMissing) { return TermRef{}, err }
		termRec = TermRec{RootRef: rootRef, TermID: identity.New(), TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
		if err = s.termRepo.AddTerm(ctx, conn, termRec); err != nil { return TermRef{}, err }
	} else if termRec.DescID != rootRef.DescID {
		return TermRef{}, fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
	}
	if !termRec.ExprCK.IsEmpty() { return TermRef{}, fmt.Errorf("%w: %v", ErrDefAlreadyExists, termRec.TermID) }
	if err = s.exprRepo.AddExpr(ctx, conn, spec); err != nil { return TermRef{}, err }
	created := TermRef{RootRef: rootRef, TermID: termRec.TermID}
	if err := s.defRepo.SaveDef(ctx, conn, DefRec{RootRef: rootRef, TermID: created.TermID, ExprCK: exprRec.ContentKey()}); err != nil { return TermRef{}, err }
	return created, nil
}
