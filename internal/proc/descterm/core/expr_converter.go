package core

import (
	"fmt"

	"orglang/go-engine/internal/adt/uniqsym"
)

func ConvertSpecToRec(spec ExprSpec) (ExprRec, error) {
	key, _, err := ExprContentKey(spec)
	if err != nil {
		return nil, err
	}
	switch s := spec.(type) {
	case ExprCloseSpec:
		return ExprCloseRec{key, s.ContChnlPH}, nil
	case ExprWaitSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprWaitRec{key, s.ContChnlPH, c}, nil
	case ExprSendSpec:
		return ExprSendRec{key, s.CommChnlPH, s.ValChnlPH}, nil
	case ExprRecvSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprRecvRec{key, s.CommChnlPH, s.NewChnlPH, c}, nil
	case ExprLabSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprLabRec{key, s.CommChnlPH, s.ValLabQN, c}, nil
	case ExprCaseSpec:
		matches := make([]MatchRec, len(s.MatchExprs))
		for i, match := range s.MatchExprs {
			child, err := ConvertSpecToRec(match.ContExpr)
			if err != nil { return nil, fmt.Errorf("match_exprs[%d]: %w", i, err) }
			matches[i] = MatchRec{PatExpr: match.PatExpr, ContExpr: child}
		}
		return ExprCaseRec{key, s.CommChnlPH, matches}, nil
	case ExprLinkSpec:
		return ExprLinkRec{key, s.ProcTermQN, s.X, s.Ys}, nil
	case ExprFwdSpec:
		return ExprFwdRec{key, s.CommChnlPH, s.ContChnlPH}, nil
	case ExprCallSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprCallRec{key, s.CommChnlPH, s.NewChnlPH, s.ProcTermQN, s.ValChnlPHs, c}, nil
	case ExprSpawnSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprSpawnRec{key, s.CommChnlPH, s.ProcTermQN, s.NewChnlPHs, c}, nil
	case ExprAcquireSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprAcquireRec{key, s.CommChnlPH, c}, nil
	case ExprAcceptSpec:
		c, e := ConvertSpecToRec(s.ContExpr)
		if e != nil {
			return nil, e
		}
		return ExprAcceptRec{key, s.CommChnlPH, c}, nil
	case ExprDetachSpec:
		return ExprDetachRec{key, s.CommChnlPH}, nil
	case ExprReleaseSpec:
		return ExprReleaseRec{key, s.CommChnlPH}, nil
	default:
		return nil, fmt.Errorf("unexpected process Definition expression spec %T", spec)
	}
}

func ConvertRecToSpec(rec ExprRec) ExprSpec {
	switch r := rec.(type) {
	case ExprCloseRec:
		return ExprCloseSpec{r.ContChnlPH}
	case ExprWaitRec:
		return ExprWaitSpec{r.ContChnlPH, ConvertRecToSpec(r.ContExpr)}
	case ExprSendRec:
		return ExprSendSpec{r.CommChnlPH, r.ValChnlPH}
	case ExprRecvRec:
		return ExprRecvSpec{r.CommChnlPH, r.NewChnlPH, ConvertRecToSpec(r.ContExpr)}
	case ExprLabRec:
		return ExprLabSpec{r.CommChnlPH, r.ValLabQN, ConvertRecToSpec(r.ContExpr)}
	case ExprCaseRec:
		matches := make([]MatchSpec, len(r.MatchExprs))
		for i, match := range r.MatchExprs {
			matches[i] = MatchSpec{PatExpr: match.PatExpr, ContExpr: ConvertRecToSpec(match.ContExpr)}
		}
		return ExprCaseSpec{r.CommChnlPH, matches}
	case ExprLinkRec:
		return ExprLinkSpec{r.ProcTermQN, r.X, r.Ys}
	case ExprFwdRec:
		return ExprFwdSpec{r.CommChnlPH, r.ContChnlPH}
	case ExprCallRec:
		return ExprCallSpec{r.CommChnlPH, r.NewChnlPH, r.ProcTermQN, r.ValChnlPHs, ConvertRecToSpec(r.ContExpr)}
	case ExprSpawnRec:
		return ExprSpawnSpec{r.CommChnlPH, r.ProcTermQN, r.NewChnlPHs, ConvertRecToSpec(r.ContExpr)}
	case ExprAcquireRec:
		return ExprAcquireSpec{r.CommChnlPH, ConvertRecToSpec(r.ContExpr)}
	case ExprAcceptRec:
		return ExprAcceptSpec{r.CommChnlPH, ConvertRecToSpec(r.ContExpr)}
	case ExprDetachRec:
		return ExprDetachSpec{r.CommChnlPH}
	case ExprReleaseRec:
		return ExprReleaseSpec{r.CommChnlPH}
	default:
		panic(fmt.Sprintf("unexpected process Definition expression rec %T", rec))
	}
}
