package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

type ActRec interface {
	act() identity.ADT
	GetCommID() identity.ADT
	GetActNr() seqnum.ADT
}

func ChnlID(rec ActRec) identity.ADT { return rec.act() }

type PubRec struct {
	EvalID  identity.ADT
	CommID  identity.ADT
	ActNr   seqnum.ADT
	ExecPtr execroot.RootPtr
	ChnlID  identity.ADT
	ValExpr ExprRec
}

func (r PubRec) act() identity.ADT       { return r.ChnlID }
func (r PubRec) GetCommID() identity.ADT { return r.CommID }
func (r PubRec) GetActNr() seqnum.ADT    { return r.ActNr }

type SubRec struct {
	EvalID   identity.ADT
	CommID   identity.ADT
	ActNr    seqnum.ADT
	ExecPtr  execroot.RootPtr
	ChnlID   identity.ADT
	ContExpr ExprRec
}

func (r SubRec) act() identity.ADT       { return r.ChnlID }
func (r SubRec) GetCommID() identity.ADT { return r.CommID }
func (r SubRec) GetActNr() seqnum.ADT    { return r.ActNr }
