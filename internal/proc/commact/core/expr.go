package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type ExprRec interface {
	Via() symbol.ADT
	IsExprRec()
}

var (
	_ descterm.ExprSpec = CloseRec{}
	_ descterm.ExprSpec = WaitRec{}
	_ descterm.ExprSpec = SendRec{}
	_ descterm.ExprSpec = RecvRec{}
	_ descterm.ExprSpec = DataRec{}
	_ descterm.ExprSpec = CaseRec{}
	_ descterm.ExprSpec = FwdRec{}
	_ descterm.ExprSpec = LinkRec{}
)


type CloseRec struct {
	ContChnlPH symbol.ADT
}

func (r CloseRec) Via() symbol.ADT { return r.ContChnlPH }

func (CloseRec) IsExprRec() {}

type WaitRec struct {
	ContChnlPH symbol.ADT
	ContExpr   descterm.ExprSpec
}

func (r WaitRec) Via() symbol.ADT { return r.ContChnlPH }

func (WaitRec) IsExprRec() {}

type SendRec struct {
	CommChnlPH symbol.ADT
	ContChnlID identity.ADT
	ValChnlID  identity.ADT
	ValExprCK  contkey.ADT
	CommID     identity.ADT
}

func (r SendRec) Via() symbol.ADT { return r.CommChnlPH }

func (SendRec) IsExprRec() {}

type RecvRec struct {
	CommChnlPH symbol.ADT
	ContChnlID identity.ADT
	NewChnlPH  symbol.ADT
	ContExpr   descterm.ExprSpec
}

func (r RecvRec) Via() symbol.ADT { return r.CommChnlPH }

func (RecvRec) IsExprRec() {}

type DataRec struct {
	CommChnlPH symbol.ADT
	ContChnlID identity.ADT
	DataExprCK contkey.ADT
	DataExpr   symbol.ADT
}

func (r DataRec) Via() symbol.ADT { return r.CommChnlPH }

func (DataRec) IsExprRec() {}

type MatchRec struct {
	PatExpr   symbol.ADT
	PatExprCK contkey.ADT
	ContExpr  descterm.ExprSpec
}

type CaseRec struct {
	CommChnlPH symbol.ADT
	ContChnlID identity.ADT
	MatchExprs []MatchRec
}

func (r CaseRec) Via() symbol.ADT { return r.CommChnlPH }

func (CaseRec) IsExprRec() {}

type FwdRec struct {
	CommChnlPH symbol.ADT
	ContChnlID identity.ADT
}

func (r FwdRec) Via() symbol.ADT { return r.CommChnlPH }

func (FwdRec) IsExprRec() {}

// LinkRec stores the concrete identities resolved from a LinkSpec.
type LinkRec struct {
	ProcTermQN uniqsym.ADT
	X          identity.ADT
	Ys         []identity.ADT
}

func (r LinkRec) Via() symbol.ADT { return "" }

func (LinkRec) IsExprRec() {}

func CollectEnv(spec descterm.ExprSpec) []identity.ADT {
	return collectEnvRec(spec, []identity.ADT{})
}

func collectEnvRec(s descterm.ExprSpec, env []identity.ADT) []identity.ADT {
	switch spec := s.(type) {
	case descterm.ExprRecvSpec:
		return collectEnvRec(spec.ContExpr, env)
	case descterm.ExprCaseSpec:
		for _, match := range spec.MatchExprs {
			env = collectEnvRec(match.ContExpr, env)
		}
		return env
	default:
		return env
	}
}

func ErrExprTypeUnexpected(got any) error {
	return fmt.Errorf("expr spec unexpected: %T", got)
}

func ErrRecTypeUnexpected(got any) error {
	return fmt.Errorf("expr rec unexpected: %T", got)
}

func ErrExprTypeMismatch(got, want any) error {
	return fmt.Errorf("expr spec mismatch: want %T, got %T", want, got)
}

func ErrExprValueNil(pid identity.ADT) error {
	return fmt.Errorf("proc %q term is nil", pid)
}
