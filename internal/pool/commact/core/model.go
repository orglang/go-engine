package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

type ExprRec interface {
	IsExprRec()
}

// step (aka Act)
type ActRec interface {
	act()
	GetCommID() identity.ADT
	GetActNr() seqnum.ADT
}

// publication (aka msg)
type PubRec struct {
	EvalID  identity.ADT
	CommID  identity.ADT
	ActNr   seqnum.ADT
	RootPtr execroot.RootPtr
	ChnlID  identity.ADT
	ValExpr ExprRec
}

func (r PubRec) act()                    {}
func (r PubRec) GetCommID() identity.ADT { return r.CommID }
func (r PubRec) GetActNr() seqnum.ADT    { return r.ActNr }

// subscription (aka srv)
type SubRec struct {
	EvalID   identity.ADT
	CommID   identity.ADT
	ActNr    seqnum.ADT
	RootPtr  execroot.RootPtr
	ChnlID   identity.ADT
	ContExpr ExprRec
}

func (r SubRec) act()                    {}
func (r SubRec) GetCommID() identity.ADT { return r.CommID }
func (r SubRec) GetActNr() seqnum.ADT    { return r.ActNr }
