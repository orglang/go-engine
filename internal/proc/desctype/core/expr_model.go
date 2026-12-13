package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	polarity "orglang/go-engine/internal/adt/polarity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

type ExprSpec interface {
	spec()
}

type OneSpec struct{}

func (OneSpec) spec() {}

// aka TpName
type LinkSpec struct {
	TypeQN uniqsym.ADT
}

func (LinkSpec) spec() {}

type TensorSpec struct {
	Val  ExprSpec // val to send
	Cont ExprSpec // cont
}

func (TensorSpec) spec() {}

type LolliSpec struct {
	Val  ExprSpec // val to receive
	Cont ExprSpec // cont
}

func (LolliSpec) spec() {}

// aka Internal Choice
type MatchSpec struct {
	PatExpr  symbol.ADT
	ContExpr ExprSpec
}

type PlusSpec struct {
	Choices []MatchSpec
}

func (PlusSpec) spec() {}

// aka External Choice
type WithSpec struct {
	Choices []MatchSpec
}

func (WithSpec) spec() {}

type UpSpec struct {
	Cont ExprSpec // cont
}

func (UpSpec) spec() {}

type DownSpec struct {
	Cont ExprSpec // cont
}

func (DownSpec) spec() {}

type ExprRef interface {
	contkey.ContentKeyable
}

type OneRef struct {
	ExprCK contkey.ADT
}

func (r OneRef) Key() contkey.ADT { return r.ExprCK }

type LinkRef struct {
	ExprCK contkey.ADT
}

func (r LinkRef) Key() contkey.ADT { return r.ExprCK }

type PlusRef struct {
	ExprCK contkey.ADT
}

func (r PlusRef) Key() contkey.ADT { return r.ExprCK }

type WithRef struct {
	ExprCK contkey.ADT
}

func (r WithRef) Key() contkey.ADT { return r.ExprCK }

type TensorRef struct {
	ExprCK contkey.ADT
}

func (r TensorRef) Key() contkey.ADT { return r.ExprCK }

type LolliRef struct {
	ExprCK contkey.ADT
}

func (r LolliRef) Key() contkey.ADT { return r.ExprCK }

type UpRef struct {
	ExprCK contkey.ADT
}

func (r UpRef) Ident() contkey.ADT { return r.ExprCK }

type DownRef struct {
	ExprCK contkey.ADT
}

func (r DownRef) Ident() contkey.ADT { return r.ExprCK }

// aka Stype
type ExprRec interface {
	polarity.Polarizable
	contkey.ContentKeyable
}

type ProdRec interface {
	Next() contkey.ADT
}

type MatchRec struct {
	PatExpr  symbol.ADT
	ContExpr ExprRec
}

type SumRec interface {
	Next(uniqsym.ADT) contkey.ADT
}

type OneRec struct {
	ExprCK contkey.ADT
}

func (OneRec) spec() {}

func (r OneRec) Key() contkey.ADT { return r.ExprCK }

func (OneRec) Pol() polarity.ADT { return polarity.Pos }

// aka TpName
type LinkRec struct {
	ExprCK contkey.ADT
	TypeQN uniqsym.ADT
}

func (LinkRec) spec() {}

func (r LinkRec) Key() contkey.ADT { return r.ExprCK }

func (LinkRec) Pol() polarity.ADT { return polarity.Zero }

// aka Internal Choice
type PlusRec struct {
	ExprCK  contkey.ADT
	Choices []MatchRec
}

func (PlusRec) spec() {}

func (r PlusRec) Key() contkey.ADT { return r.ExprCK }

func (r PlusRec) Next(pat uniqsym.ADT) contkey.ADT {
	for _, match := range r.Choices {
		if string(match.PatExpr) == uniqsym.ConvertToString(pat) {
			return match.ContExpr.Key()
		}
	}
	return contkey.Zero
}

func (PlusRec) Pol() polarity.ADT { return polarity.Pos }

// aka External Choice
type WithRec struct {
	ExprCK  contkey.ADT
	Choices []MatchRec
}

func (WithRec) spec() {}

func (r WithRec) Key() contkey.ADT { return r.ExprCK }

func (r WithRec) Next(pat uniqsym.ADT) contkey.ADT {
	for _, match := range r.Choices {
		if string(match.PatExpr) == uniqsym.ConvertToString(pat) {
			return match.ContExpr.Key()
		}
	}
	return contkey.Zero
}

func (WithRec) Pol() polarity.ADT { return polarity.Neg }

type TensorRec struct {
	ExprCK contkey.ADT
	Val    ExprRec
	Cont   ExprRec
}

func (TensorRec) spec() {}

func (r TensorRec) Key() contkey.ADT { return r.ExprCK }

func (r TensorRec) Next() contkey.ADT { return r.Cont.Key() }

func (TensorRec) Pol() polarity.ADT { return polarity.Pos }

type LolliRec struct {
	ExprCK contkey.ADT
	Val    ExprRec
	Cont   ExprRec
}

func (LolliRec) spec() {}

func (r LolliRec) Key() contkey.ADT { return r.ExprCK }

func (r LolliRec) Next() contkey.ADT { return r.Cont.Key() }

func (LolliRec) Pol() polarity.ADT { return polarity.Neg }

type UpRec struct {
	ExprCK contkey.ADT
	Cont   ExprRec
}

func (UpRec) spec() {}

func (r UpRec) Key() contkey.ADT { return r.ExprCK }

func (UpRec) Pol() polarity.ADT { return polarity.Zero }

type DownRec struct {
	ExprCK contkey.ADT
	Cont   ExprRec
}

func (DownRec) spec() {}

func (r DownRec) Key() contkey.ADT { return r.ExprCK }

func (DownRec) Pol() polarity.ADT { return polarity.Zero }

// aka eqtp
