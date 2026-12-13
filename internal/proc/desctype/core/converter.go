package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
)

type matchContentKey struct {
	PatExpr    string `json:"pat_expr"`
	ContExprCK int64  `json:"cont_expr_ck"`
}

func ConvertSpecToRec(s ExprSpec) (ExprRec, error) {
	if s == nil {
		return nil, nil
	}
	switch spec := s.(type) {
	case OneSpec:
		return OneRec{ExprCK: contkey.One}, nil
	case LinkSpec:
		exprCK, err := spec.TypeQN.Key()
		if err != nil {
			return nil, err
		}
		return LinkRec{ExprCK: exprCK, TypeQN: spec.TypeQN}, nil
	case TensorSpec:
		val, err := ConvertSpecToRec(spec.Val)
		if err != nil {
			return nil, err
		}
		cont, err := ConvertSpecToRec(spec.Cont)
		if err != nil {
			return nil, err
		}
		key, _, err := contkey.HashJSON(struct {
			Kind       string `json:"kind"`
			ValExprCK  int64  `json:"val_expr_ck"`
			ContExprCK int64  `json:"cont_expr_ck"`
		}{Kind: "tensor", ValExprCK: int64(val.Key()), ContExprCK: int64(cont.Key())})
		if err != nil {
			return nil, err
		}
		return TensorRec{ExprCK: key, Val: val, Cont: cont}, nil
	case LolliSpec:
		val, err := ConvertSpecToRec(spec.Val)
		if err != nil {
			return nil, err
		}
		cont, err := ConvertSpecToRec(spec.Cont)
		if err != nil {
			return nil, err
		}
		key, _, err := contkey.HashJSON(struct {
			Kind       string `json:"kind"`
			ValExprCK  int64  `json:"val_expr_ck"`
			ContExprCK int64  `json:"cont_expr_ck"`
		}{Kind: "lolli", ValExprCK: int64(val.Key()), ContExprCK: int64(cont.Key())})
		if err != nil {
			return nil, err
		}
		return LolliRec{ExprCK: key, Val: val, Cont: cont}, nil
	case WithSpec:
		conts := make([]MatchRec, len(spec.Matches))
		for i, match := range spec.Matches {
			cont, err := ConvertSpecToRec(match.ContExpr)
			if err != nil {
				return nil, err
			}
			conts[i] = MatchRec{PatExpr: match.PatExpr, ContExpr: cont}
		}
		key, err := matchExprKey("with", conts)
		if err != nil {
			return nil, err
		}
		return WithRec{ExprCK: key, Matches: conts}, nil
	case PlusSpec:
		conts := make([]MatchRec, len(spec.Matches))
		for i, match := range spec.Matches {
			cont, err := ConvertSpecToRec(match.ContExpr)
			if err != nil {
				return nil, err
			}
			conts[i] = MatchRec{PatExpr: match.PatExpr, ContExpr: cont}
		}
		key, err := matchExprKey("plus", conts)
		if err != nil {
			return nil, err
		}
		return PlusRec{ExprCK: key, Matches: conts}, nil
	default:
		panic(ErrUnexpectedExprSpecType(spec))
	}
}

func matchExprKey(kind string, matches []MatchRec) (contkey.ADT, error) {
	values := make([]matchContentKey, 0, len(matches))
	for _, match := range matches {
		values = append(values, matchContentKey{
			PatExpr:    string(match.PatExpr),
			ContExprCK: int64(match.ContExpr.Key()),
		})
	}
	key, _, err := contkey.HashJSON(struct {
		Kind    string             `json:"kind"`
		Matches []matchContentKey `json:"matches"`
	}{Kind: kind, Matches: values})
	return key, err
}

func ConvertRecToSpec(r ExprRec) ExprSpec {
	if r == nil {
		return nil
	}
	switch rec := r.(type) {
	case OneRec:
		return OneSpec{}
	case LinkRec:
		return LinkSpec{TypeQN: rec.TypeQN}
	case TensorRec:
		return TensorSpec{
			Val:  ConvertRecToSpec(rec.Val),
			Cont: ConvertRecToSpec(rec.Cont),
		}
	case LolliRec:
		return LolliSpec{
			Val:  ConvertRecToSpec(rec.Val),
			Cont: ConvertRecToSpec(rec.Cont),
		}
	case WithRec:
		matches := make([]MatchSpec, len(rec.Matches))
		for i, match := range rec.Matches {
			matches[i] = MatchSpec{PatExpr: match.PatExpr, ContExpr: ConvertRecToSpec(match.ContExpr)}
		}
		return WithSpec{Matches: matches}
	case PlusRec:
		matches := make([]MatchSpec, len(rec.Matches))
		for i, match := range rec.Matches {
			matches[i] = MatchSpec{PatExpr: match.PatExpr, ContExpr: ConvertRecToSpec(match.ContExpr)}
		}
		return PlusSpec{Matches: matches}
	default:
		panic(ErrUnexpectedExprRecType(rec))
	}
}
