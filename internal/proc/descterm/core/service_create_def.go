package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootPtr descroot.RootPtr, spec DefSpec) (TermPtr, error) {
	exprRec, err := ConvertSpecToRec(spec.TermExpr)
	if err != nil {
		return TermPtr{}, err
	}
	newCK := exprRec.ContentKey()
	var result TermPtr
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		root, err := s.descRootRepo.GetRecByID(txCtx, conn, rootPtr.DescID)
		if err != nil {
			return err
		}
		if root.RootPtr.DescRN != rootPtr.DescRN {
			return descroot.ErrConcurrentModification
		}

		termQN := root.DescNS.New(spec.TermName)
		termRec, err := s.termRepo.GetTermByQN(txCtx, conn, termQN)
		missing := errors.Is(err, ErrTermMissing)
		if err != nil && !missing {
			return err
		}
		switch {
		case missing:
			termRec = TermRec{
				RootPtr: rootPtr,
				TermID:  identity.New(),
				TermQN:  termQN,
				SigCK:   option.None[contkey.ADT](),
				ExprCK:  option.None[contkey.ADT](),
			}
		case termRec.DescID != rootPtr.DescID:
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		case !termRec.ExprCK.IsEmpty() && termRec.ExprCK.Get() == newCK:
			result = TermPtr{RootPtr: rootPtr, TermID: termRec.TermID}
			return nil
		default:
		}

		if err := s.descRootRepo.TouchRec(txCtx, conn, rootPtr); err != nil {
			return err
		}
		nextRootPtr := descroot.RootPtr{DescID: rootPtr.DescID, DescRN: rootPtr.DescRN.Next()}
		if missing {
			termRec.RootPtr = nextRootPtr
			if err := s.termRepo.AddTerm(txCtx, conn, termRec); err != nil {
				return err
			}
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec.TermExpr); err != nil {
			return err
		}
		result = TermPtr{RootPtr: nextRootPtr, TermID: termRec.TermID}
		defRec := DefRec{RootPtr: result.RootPtr, TermID: result.TermID, TermQN: termQN, ExprCK: newCK}
		return s.defRepo.SaveDef(txCtx, conn, defRec)
	})
	if err != nil {
		return TermPtr{}, err
	}
	return result, nil
}
