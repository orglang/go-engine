package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

type VarSpec struct {
	ChnlPH symbol.ADT
	TermQN uniqsym.ADT
}

type VarRec interface {
	GetEvalPtr() execroot.EvalPtr
	GetRootPtr() execroot.RootPtr
	GetEvalID() identity.ADT
	GetCommID() identity.ADT
	GetChnlID() identity.ADT
	GetChnlPH() symbol.ADT
	GetExprCK() contkey.ADT
}

type LinearRec struct {
	EvalPtr  execroot.EvalPtr
	CommID   identity.ADT
	ChnlID   identity.ADT
	ChnlPH   symbol.ADT
	ChnlSide side
	ExprCK   contkey.ADT
}

func (r LinearRec) GetEvalPtr() execroot.EvalPtr { return r.EvalPtr }
func (r LinearRec) GetEvalID() identity.ADT      { return r.EvalPtr.EvalID }
func (r LinearRec) GetRootPtr() execroot.RootPtr { return r.EvalPtr.RootPtr }
func (r LinearRec) GetCommID() identity.ADT      { return r.CommID }
func (r LinearRec) GetChnlID() identity.ADT      { return r.ChnlID }
func (r LinearRec) GetChnlPH() symbol.ADT        { return r.ChnlPH }
func (r LinearRec) GetExprCK() contkey.ADT       { return r.ExprCK }

type StructRec struct {
	EvalPtr  execroot.EvalPtr
	CommID   identity.ADT
	ChnlID   identity.ADT
	ChnlPH   symbol.ADT
	ChnlSide side
	ExprCK   contkey.ADT
}

func (r StructRec) GetEvalPtr() execroot.EvalPtr { return r.EvalPtr }
func (r StructRec) GetEvalID() identity.ADT      { return r.EvalPtr.EvalID }
func (r StructRec) GetRootPtr() execroot.RootPtr { return r.EvalPtr.RootPtr }
func (r StructRec) GetCommID() identity.ADT      { return r.CommID }
func (r StructRec) GetChnlID() identity.ADT      { return r.ChnlID }
func (r StructRec) GetChnlPH() symbol.ADT        { return r.ChnlPH }
func (r StructRec) GetExprCK() contkey.ADT       { return r.ExprCK }

type Side int16

type side = Side

const (
	unkSide Side = iota
	LiabSide
	AssetSide
)

type Mode int16

const (
	unkMode Mode = iota
	StructMode
	LinearMode
)

func IndexValuesByKey[K comparable, V any](getKey func(V) K, vals []V) map[K]V {
	indexed := make(map[K]V)
	for _, val := range vals {
		indexed[getKey(val)] = val
	}
	return indexed
}

func ErrUnexpectedVarRecType(got VarRec) error {
	return fmt.Errorf("rec type unexpected: %T", got)
}

func ErrUnexpectedVarMode(got Mode) error {
	return fmt.Errorf("var mode unexpected: %v", got)
}
