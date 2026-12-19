package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// human-readable specification of execution variable
// человекочитаемая спецификация переменной исполнения
type VarSpec struct {
	// channel placeholder
	ChnlPH symbol.ADT
	// term qualified name
	TermQN uniqsym.ADT
}

// machine-readable record of execution variable
// машиночитаемая запись переменной исполнения
type VarRec interface {
	GetRootPtr() execroot.RootPtr
	GetEvalID() identity.ADT
	GetCommID() identity.ADT
	GetChnlID() identity.ADT
	GetChnlPH() symbol.ADT
	GetExprCK() contkey.ADT
}

type LinearRec struct {
	EvalID   identity.ADT
	RootPtr  execroot.RootPtr
	CommID   identity.ADT
	ChnlID   identity.ADT
	ChnlPH   symbol.ADT
	ChnlSide side

	// Ссылка на выражение описания (aka текущий тип канала).
	//
	// Позитивное значение означает получение.
	// Негативное значение означает лишение.
	// Нулевое значение означает исчерпание.
	ExprCK contkey.ADT
}

func (r LinearRec) GetEvalID() identity.ADT { return r.EvalID }

func (r LinearRec) GetRootPtr() execroot.RootPtr { return r.RootPtr }

func (r LinearRec) GetCommID() identity.ADT { return r.CommID }

func (r LinearRec) GetChnlID() identity.ADT { return r.ChnlID }

func (r LinearRec) GetChnlPH() symbol.ADT { return r.ChnlPH }

func (r LinearRec) GetExprCK() contkey.ADT { return r.ExprCK }

type StructRec struct {
	EvalID   identity.ADT
	RootPtr  execroot.RootPtr
	CommID   identity.ADT
	ChnlID   identity.ADT
	ChnlPH   symbol.ADT
	ChnlSide side

	// Ссылка на выражение описания (aka текущий тип канала).
	//
	// Позитивное значение означает получение.
	// Негативное значение означает лишение.
	// Нулевое значение означает исчерпание.
	ExprCK contkey.ADT
}

func (r StructRec) GetEvalID() identity.ADT { return r.EvalID }

func (r StructRec) GetRootPtr() execroot.RootPtr { return r.RootPtr }

func (r StructRec) GetCommID() identity.ADT { return r.CommID }

func (r StructRec) GetChnlID() identity.ADT { return r.ChnlID }

func (r StructRec) GetChnlPH() symbol.ADT { return r.ChnlPH }

func (r StructRec) GetExprCK() contkey.ADT { return r.ExprCK }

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
