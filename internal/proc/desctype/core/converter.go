package core

import (
	"slices"
	"strings"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type choiceContentKey struct {
	Label  string `json:"label"`
	ExprCK int64  `json:"expr_ck"`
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
		conts := make(map[uniqsym.ADT]ExprRec, len(spec.Choices))
		for lab, choiceSpec := range spec.Choices {
			cont, err := ConvertSpecToRec(choiceSpec)
			if err != nil {
				return nil, err
			}
			conts[lab] = cont
		}
		key, err := choiceExprKey("with", conts)
		if err != nil {
			return nil, err
		}
		return WithRec{ExprCK: key, Choices: conts}, nil
	case PlusSpec:
		conts := make(map[uniqsym.ADT]ExprRec, len(spec.Choices))
		for lab, choiceSpec := range spec.Choices {
			cont, err := ConvertSpecToRec(choiceSpec)
			if err != nil {
				return nil, err
			}
			conts[lab] = cont
		}
		key, err := choiceExprKey("plus", conts)
		if err != nil {
			return nil, err
		}
		return PlusRec{ExprCK: key, Choices: conts}, nil
	default:
		panic(ErrUnexpectedExprSpecType(spec))
	}
}

func choiceExprKey(kind string, choices map[uniqsym.ADT]ExprRec) (contkey.ADT, error) {
	labels := make([]uniqsym.ADT, 0, len(choices))
	for label := range choices {
		labels = append(labels, label)
	}
	slices.SortFunc(labels, func(a, b uniqsym.ADT) int {
		return strings.Compare(uniqsym.ConvertToString(a), uniqsym.ConvertToString(b))
	})
	values := make([]choiceContentKey, 0, len(labels))
	for _, label := range labels {
		values = append(values, choiceContentKey{
			Label:  uniqsym.ConvertToString(label),
			ExprCK: int64(choices[label].Key()),
		})
	}
	key, _, err := contkey.HashJSON(struct {
		Kind    string             `json:"kind"`
		Choices []choiceContentKey `json:"choices"`
	}{Kind: kind, Choices: values})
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
		choices := make(map[uniqsym.ADT]ExprSpec, len(rec.Choices))
		for lab, cont := range rec.Choices {
			choices[lab] = ConvertRecToSpec(cont)
		}
		return WithSpec{Choices: choices}
	case PlusRec:
		choices := make(map[uniqsym.ADT]ExprSpec, len(rec.Choices))
		for lab, cont := range rec.Choices {
			choices[lab] = ConvertRecToSpec(cont)
		}
		return PlusSpec{Choices: choices}
	default:
		panic(ErrUnexpectedExprRecType(rec))
	}
}
