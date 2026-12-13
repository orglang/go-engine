package core

import (
	"slices"

	contkey "orglang/go-engine/internal/adt/contkey/core"
)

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
	case WithSpec:
		contExpr, err := ConvertSpecToRec(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		keys := make([]contkey.ADT, 0, len(spec.ProcQNs)+1)
		for _, qn := range spec.ProcQNs {
			ck, err := qn.Key()
			if err != nil {
				return nil, err
			}
			keys = append(keys, ck)
		}
		keys = append(keys, contExpr.Key())
		exprCK, err := compositeExprKey("with", keys)
		if err != nil {
			return nil, err
		}
		return WithRec{ExprCK: exprCK, ProcQNs: spec.ProcQNs, ContExpr: contExpr}, nil
	case PlusSpec:
		contExpr, err := ConvertSpecToRec(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		keys := make([]contkey.ADT, 0, len(spec.ProcQNs)+1)
		for _, qn := range spec.ProcQNs {
			ck, err := qn.Key()
			if err != nil {
				return nil, err
			}
			keys = append(keys, ck)
		}
		keys = append(keys, contExpr.Key())
		exprCK, err := compositeExprKey("plus", keys)
		if err != nil {
			return nil, err
		}
		return PlusRec{ExprCK: exprCK, ProcQNs: spec.ProcQNs, ContExpr: contExpr}, nil
	case UpSpec:
		contExpr, err := ConvertSpecToRec(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		exprCK, err := compositeExprKey("up", []contkey.ADT{contExpr.Key()})
		if err != nil {
			return nil, err
		}
		return UpRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	case DownSpec:
		contExpr, err := ConvertSpecToRec(spec.ContExpr)
		if err != nil {
			return nil, err
		}
		exprCK, err := compositeExprKey("down", []contkey.ADT{contExpr.Key()})
		if err != nil {
			return nil, err
		}
		return DownRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	default:
		panic(ErrUnexpectedExprSpecType(spec))
	}
}

func compositeExprKey(kind string, keys []contkey.ADT) (contkey.ADT, error) {
	values := make([]int64, len(keys))
	for i, key := range keys {
		values[i] = int64(key)
	}
	slices.Sort(values)
	key, _, err := contkey.HashJSON(struct {
		Kind string  `json:"kind"`
		Keys []int64 `json:"keys"`
	}{Kind: kind, Keys: values})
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
	case WithRec:
		return WithSpec{ProcQNs: rec.ProcQNs, ContExpr: ConvertRecToSpec(rec.ContExpr)}
	case PlusRec:
		return PlusSpec{ProcQNs: rec.ProcQNs, ContExpr: ConvertRecToSpec(rec.ContExpr)}
	case UpRec:
		return UpSpec{ContExpr: ConvertRecToSpec(rec.ContExpr)}
	case DownRec:
		return DownSpec{ContExpr: ConvertRecToSpec(rec.ContExpr)}
	default:
		panic(ErrUnexpectedExprRecType(rec))
	}
}
