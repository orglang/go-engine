package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

type ExprSpec interface {
	exprSpec()
	Via() symbol.ADT
}

type ExprCloseSpec struct{ ContChnlPH symbol.ADT }

func (ExprCloseSpec) exprSpec() {}

func (s ExprCloseSpec) Via() symbol.ADT { return s.ContChnlPH }

type ExprWaitSpec struct {
	ContChnlPH symbol.ADT
	ContExpr   ExprSpec
}

func (ExprWaitSpec) exprSpec() {}

func (s ExprWaitSpec) Via() symbol.ADT { return s.ContChnlPH }

type ExprSendSpec struct {
	CommChnlPH symbol.ADT
	ValChnlPH  symbol.ADT
}

func (ExprSendSpec) exprSpec() {}

func (s ExprSendSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprRecvSpec struct {
	CommChnlPH symbol.ADT
	NewChnlPH  symbol.ADT
	ContExpr   ExprSpec
}

func (ExprRecvSpec) exprSpec() {}

func (s ExprRecvSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprDataSpec struct {
	CommChnlPH symbol.ADT
	DataExpr   symbol.ADT
	ContExpr   ExprSpec
}

func (ExprDataSpec) exprSpec() {}

func (s ExprDataSpec) Via() symbol.ADT { return s.CommChnlPH }

type MatchSpec struct {
	PatExpr  symbol.ADT
	ContExpr ExprSpec
}

type ExprCaseSpec struct {
	CommChnlPH symbol.ADT
	MatchExprs []MatchSpec
}

func (ExprCaseSpec) exprSpec() {}

func (s ExprCaseSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprLinkSpec struct {
	ProcTermQN uniqsym.ADT
	X          identity.ADT
	Ys         []identity.ADT
}

func (ExprLinkSpec) exprSpec() {}

func (s ExprLinkSpec) Via() symbol.ADT { return "" }

type ExprFwdSpec struct {
	CommChnlPH symbol.ADT
	ContChnlPH symbol.ADT
}

func (ExprFwdSpec) exprSpec() {}

func (s ExprFwdSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprCallSpec struct {
	CommChnlPH symbol.ADT
	NewChnlPH  symbol.ADT
	ProcTermQN uniqsym.ADT
	ValChnlPHs []symbol.ADT
	ContExpr   ExprSpec
}

func (ExprCallSpec) exprSpec() {}

func (s ExprCallSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprSpawnSpec struct {
	CommChnlPH symbol.ADT
	ProcTermQN uniqsym.ADT
	NewChnlPHs []symbol.ADT
	ContExpr   ExprSpec
}

func (ExprSpawnSpec) exprSpec() {}

func (s ExprSpawnSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprAcquireSpec struct {
	CommChnlPH symbol.ADT
	ContExpr   ExprSpec
}

func (ExprAcquireSpec) exprSpec() {}

func (s ExprAcquireSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprAcceptSpec struct {
	CommChnlPH symbol.ADT
	ContExpr   ExprSpec
}

func (ExprAcceptSpec) exprSpec() {}

func (s ExprAcceptSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprDetachSpec struct{ CommChnlPH symbol.ADT }

func (ExprDetachSpec) exprSpec() {}

func (s ExprDetachSpec) Via() symbol.ADT { return s.CommChnlPH }

type ExprReleaseSpec struct{ CommChnlPH symbol.ADT }

func (ExprReleaseSpec) exprSpec() {}

func (s ExprReleaseSpec) Via() symbol.ADT { return s.CommChnlPH }

// ExprRec is the recursive, content-addressed domain representation of a Definition.
type ExprRec interface {
	exprRec()
	ContentKey() contkey.ADT
}
type ExprCloseRec struct {
	ExprCK     contkey.ADT
	ContChnlPH symbol.ADT
}

func (ExprCloseRec) exprRec()                  {}
func (r ExprCloseRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprWaitRec struct {
	ExprCK     contkey.ADT
	ContChnlPH symbol.ADT
	ContExpr   ExprRec
}

func (ExprWaitRec) exprRec()                  {}
func (r ExprWaitRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprSendRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	ValChnlPH  symbol.ADT
}

func (ExprSendRec) exprRec()                  {}
func (r ExprSendRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprRecvRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	NewChnlPH  symbol.ADT
	ContExpr   ExprRec
}

func (ExprRecvRec) exprRec()                  {}
func (r ExprRecvRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprDataRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	DataExpr   symbol.ADT
	ContExpr   ExprRec
}

func (ExprDataRec) exprRec()                  {}
func (r ExprDataRec) ContentKey() contkey.ADT { return r.ExprCK }

type MatchRec struct {
	PatExpr  symbol.ADT
	ContExpr ExprRec
}

type ExprCaseRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	MatchExprs []MatchRec
}

func (ExprCaseRec) exprRec()                  {}
func (r ExprCaseRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprLinkRec struct {
	ExprCK     contkey.ADT
	ProcTermQN uniqsym.ADT
	X          identity.ADT
	Ys         []identity.ADT
}

func (ExprLinkRec) exprRec()                  {}
func (r ExprLinkRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprFwdRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	ContChnlPH symbol.ADT
}

func (ExprFwdRec) exprRec()                  {}
func (r ExprFwdRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprCallRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	NewChnlPH  symbol.ADT
	ProcTermQN uniqsym.ADT
	ValChnlPHs []symbol.ADT
	ContExpr   ExprRec
}

func (ExprCallRec) exprRec()                  {}
func (r ExprCallRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprSpawnRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	ProcTermQN uniqsym.ADT
	NewChnlPHs []symbol.ADT
	ContExpr   ExprRec
}

func (ExprSpawnRec) exprRec()                  {}
func (r ExprSpawnRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprAcquireRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	ContExpr   ExprRec
}

func (ExprAcquireRec) exprRec()                  {}
func (r ExprAcquireRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprAcceptRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
	ContExpr   ExprRec
}

func (ExprAcceptRec) exprRec()                  {}
func (r ExprAcceptRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprDetachRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
}

func (ExprDetachRec) exprRec()                  {}
func (r ExprDetachRec) ContentKey() contkey.ADT { return r.ExprCK }

type ExprReleaseRec struct {
	ExprCK     contkey.ADT
	CommChnlPH symbol.ADT
}

func (ExprReleaseRec) exprRec()                  {}
func (r ExprReleaseRec) ContentKey() contkey.ADT { return r.ExprCK }

// ConvertSpecToRec converts a declarative Definition into its content-addressed domain record.
