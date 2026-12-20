package adapter

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"

	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func dataFromExprRef(ref desctype.ExprRef) ExprRef {
	if ref == nil {
		panic("can't be null")
	}
	exprCK := contkey.ConvertToInt(ref.Key())
	switch ref.(type) {
	case desctype.OneRef, desctype.OneRec:
		return ExprRef{K: OneKind, ExprCK: exprCK}
	case desctype.LinkRef, desctype.LinkRec:
		return ExprRef{K: LinkKind, ExprCK: exprCK}
	case desctype.TensorRef, desctype.TensorRec:
		return ExprRef{K: TensorKind, ExprCK: exprCK}
	case desctype.LolliRef, desctype.LolliRec:
		return ExprRef{K: LolliKind, ExprCK: exprCK}
	case desctype.PlusRef, desctype.PlusRec:
		return ExprRef{K: PlusKind, ExprCK: exprCK}
	case desctype.WithRef, desctype.WithRec:
		return ExprRef{K: WithKind, ExprCK: exprCK}
	default:
		panic(desctype.ErrUnexpectedExprRefType(ref))
	}
}

func dataToExprRef(dto ExprRef) (desctype.ExprRef, error) {
	exprCK, err := contkey.ConvertFromInt(dto.ExprCK)
	if err != nil {
		return nil, err
	}
	switch dto.K {
	case OneKind:
		return desctype.OneRef{ExprCK: exprCK}, nil
	case LinkKind:
		return desctype.LinkRef{ExprCK: exprCK}, nil
	case TensorKind:
		return desctype.TensorRef{ExprCK: exprCK}, nil
	case LolliKind:
		return desctype.LolliRef{ExprCK: exprCK}, nil
	case PlusKind:
		return desctype.PlusRef{ExprCK: exprCK}, nil
	case WithKind:
		return desctype.WithRef{ExprCK: exprCK}, nil
	default:
		return nil, errUnexpectedKind(dto.K)
	}
}

func dataToExprRec(dto ExprRec) (desctype.ExprRec, error) {
	states := make(map[int64]ExprStateRow, len(dto.States))
	for _, dto := range dto.States {
		states[dto.ExprCK] = dto
	}
	root, ok := states[dto.ExprCK]
	if !ok {
		return nil, fmt.Errorf("process type expression root %d does not exist", dto.ExprCK)
	}
	return statesToExprRec(states, root)
}

func dataFromExprRec(rec desctype.ExprRec) ExprRec {
	if rec == nil {
		panic("can't be nil")
	}
	dto := &ExprRec{ExprCK: contkey.ConvertToInt(rec.Key())}
	statesFromExprRec(0, rec, dto)
	return *dto
}

func statesToExprRec(states map[int64]ExprStateRow, st ExprStateRow) (desctype.ExprRec, error) {
	exprCK, err := contkey.ConvertFromInt(st.ExprCK)
	if err != nil {
		return nil, err
	}
	switch st.K {
	case OneKind:
		return desctype.OneRec{ExprCK: exprCK}, nil
	case LinkKind:
		typeQN, err := uniqsym.ConvertFromString(st.Spec.Link)
		if err != nil {
			return nil, err
		}
		return desctype.LinkRec{ExprCK: exprCK, TypeQN: typeQN}, nil
	case TensorKind:
		if st.Spec.Tensor == nil {
			return nil, fmt.Errorf("missing tensor expression spec for %d", st.ExprCK)
		}
		val, err := statesToExprRec(states, states[st.Spec.Tensor.ValExprCK])
		if err != nil {
			return nil, err
		}
		cont, err := statesToExprRec(states, states[st.Spec.Tensor.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.TensorRec{ExprCK: exprCK, Val: val, Cont: cont}, nil
	case LolliKind:
		if st.Spec.Lolli == nil {
			return nil, fmt.Errorf("missing lolli expression spec for %d", st.ExprCK)
		}
		val, err := statesToExprRec(states, states[st.Spec.Lolli.ValExprCK])
		if err != nil {
			return nil, err
		}
		cont, err := statesToExprRec(states, states[st.Spec.Lolli.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.LolliRec{ExprCK: exprCK, Val: val, Cont: cont}, nil
	case PlusKind:
		matches := make([]desctype.MatchRec, len(st.Spec.Plus))
		for i, choiceSpec := range st.Spec.Plus {
			choice, err := statesToExprRec(states, states[choiceSpec.ContExprCK])
			if err != nil {
				return nil, err
			}
			label, err := symbol.ConvertFromString(choiceSpec.PatExpr)
			if err != nil {
				return nil, err
			}
			matches[i] = desctype.MatchRec{PatExpr: label, ContExpr: choice}
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("plus expression %d has no matches", st.ExprCK)
		}
		return desctype.PlusRec{ExprCK: exprCK, Matches: matches}, nil
	case WithKind:
		matches := make([]desctype.MatchRec, len(st.Spec.With))
		for i, choiceSpec := range st.Spec.With {
			choice, err := statesToExprRec(states, states[choiceSpec.ContExprCK])
			if err != nil {
				return nil, err
			}
			label, err := symbol.ConvertFromString(choiceSpec.PatExpr)
			if err != nil {
				return nil, err
			}
			matches[i] = desctype.MatchRec{PatExpr: label, ContExpr: choice}
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("with expression %d has no matches", st.ExprCK)
		}
		return desctype.WithRec{ExprCK: exprCK, Matches: matches}, nil
	default:
		return nil, errUnexpectedKind(st.K)
	}
}

func statesFromExprRec(fromID int64, r desctype.ExprRec, dto *ExprRec) int64 {
	exprCK := contkey.ConvertToInt(r.Key())
	switch rec := r.(type) {
	case desctype.OneRec:
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: OneKind, SupExprCK: fromID})
		return exprCK
	case desctype.LinkRec:
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: LinkKind, SupExprCK: fromID, Spec: ExprSpec{Link: uniqsym.ConvertToString(rec.TypeQN)}})
		return exprCK
	case desctype.TensorRec:
		val := statesFromExprRec(exprCK, rec.Val, dto)
		cont := statesFromExprRec(exprCK, rec.Cont, dto)
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: TensorKind, SupExprCK: fromID, Spec: ExprSpec{Tensor: &Prod{ValExprCK: val, ContExprCK: cont}}})
		return exprCK
	case desctype.LolliRec:
		val := statesFromExprRec(exprCK, rec.Val, dto)
		cont := statesFromExprRec(exprCK, rec.Cont, dto)
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: LolliKind, SupExprCK: fromID, Spec: ExprSpec{Lolli: &Prod{ValExprCK: val, ContExprCK: cont}}})
		return exprCK
	case desctype.PlusRec:
		matches := make([]Sum, len(rec.Matches))
		for i, match := range rec.Matches {
			cont := statesFromExprRec(exprCK, match.ContExpr, dto)
			matches[i] = Sum{PatExpr: string(match.PatExpr), ContExprCK: cont}
		}
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: PlusKind, SupExprCK: fromID, Spec: ExprSpec{Plus: matches}})
		return exprCK
	case desctype.WithRec:
		matches := make([]Sum, len(rec.Matches))
		for i, match := range rec.Matches {
			cont := statesFromExprRec(exprCK, match.ContExpr, dto)
			matches[i] = Sum{PatExpr: string(match.PatExpr), ContExprCK: cont}
		}
		dto.States = append(dto.States, ExprStateRow{ExprCK: exprCK, K: WithKind, SupExprCK: fromID, Spec: ExprSpec{With: matches}})
		return exprCK
	default:
		panic(desctype.ErrUnexpectedExprRecType(r))
	}
}

func errUnexpectedKind(k ExprKind) error {
	return fmt.Errorf("unexpected kind %v", k)
}
