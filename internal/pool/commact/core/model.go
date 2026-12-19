package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

type ExprRec interface {
	IsExprRec()
}

type ActRec interface {
	act()
	GetCommID() identity.ADT
	GetActNr() seqnum.ADT
}

type PubRec struct {
	EvalPtr execroot.EvalPtr
	CommID  identity.ADT
	ActNr   seqnum.ADT
	ChnlID  identity.ADT
	ValExpr ExprRec
}

func (r PubRec) act()                    {}
func (r PubRec) GetCommID() identity.ADT { return r.CommID }
func (r PubRec) GetActNr() seqnum.ADT    { return r.ActNr }

type SubRec struct {
	EvalPtr  execroot.EvalPtr
	CommID   identity.ADT
	ActNr    seqnum.ADT
	ChnlID   identity.ADT
	ContExpr ExprRec
}

func (r SubRec) act()                    {}
func (r SubRec) GetCommID() identity.ADT { return r.CommID }
func (r SubRec) GetActNr() seqnum.ADT    { return r.ActNr }
