package adapter

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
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
		panic(desctype.ErrRefTypeUnexpected(ref))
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
		panic(errUnexpectedKind(dto.K))
	}
}

func dataToExprRec(dto ExprRec) (desctype.ExprRec, error) {
	states := make(map[int64]State, len(dto.States))
	for _, dto := range dto.States {
		states[dto.ExprCK] = dto
	}
	return statesToExprRec(states, states[dto.ExprCK])
}

func dataFromExprRec(rec desctype.ExprRec) ExprRec {
	if rec == nil {
		panic("can't be nil")
	}
	dto := &ExprRec{
		ExprCK: contkey.ConvertToInt(rec.Key()),
		States: nil,
	}
	statesFromExprRec(0, rec, dto)
	return *dto
}

func statesToExprRec(states map[int64]State, st State) (desctype.ExprRec, error) {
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
		b, err := statesToExprRec(states, states[st.Spec.Tensor.ValExprCK])
		if err != nil {
			return nil, err
		}
		c, err := statesToExprRec(states, states[st.Spec.Tensor.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.TensorRec{ExprCK: exprCK, Val: b, Cont: c}, nil
	case LolliKind:
		y, err := statesToExprRec(states, states[st.Spec.Lolli.ValExprCK])
		if err != nil {
			return nil, err
		}
		z, err := statesToExprRec(states, states[st.Spec.Lolli.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.LolliRec{ExprCK: exprCK, Val: y, Cont: z}, nil
	case PlusKind:
		choices := make(map[uniqsym.ADT]desctype.ExprRec, len(st.Spec.Plus))
		for _, ch := range st.Spec.Plus {
			choice, err := statesToExprRec(states, states[ch.ContExprCK])
			if err != nil {
				return nil, err
			}
			label, err := uniqsym.ConvertFromString(ch.LabQN)
			if err != nil {
				return nil, err
			}
			choices[label] = choice
		}
		return desctype.PlusRec{ExprCK: exprCK, Choices: choices}, nil
	case WithKind:
		choices := make(map[uniqsym.ADT]desctype.ExprRec, len(st.Spec.With))
		for _, ch := range st.Spec.With {
			choice, err := statesToExprRec(states, states[ch.ContExprCK])
			if err != nil {
				return nil, err
			}
			label, err := uniqsym.ConvertFromString(ch.LabQN)
			if err != nil {
				return nil, err
			}
			choices[label] = choice
		}
		return desctype.WithRec{ExprCK: exprCK, Choices: choices}, nil
	default:
		panic(errUnexpectedKind(st.K))
	}
}

func statesFromExprRec(fromID int64, r desctype.ExprRec, dto *ExprRec) int64 {
	exprCK := contkey.ConvertToInt(r.Key())
	switch rec := r.(type) {
	case desctype.OneRec:
		st := State{ExprCK: exprCK, K: OneKind, SupExprCK: fromID}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.LinkRec:
		st := State{
			ExprCK:    exprCK,
			K:         LinkKind,
			SupExprCK: fromID,
			Spec: ExprSpec{
				Link: uniqsym.ConvertToString(rec.TypeQN),
			},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.TensorRec:
		val := statesFromExprRec(exprCK, rec.Val, dto)
		cont := statesFromExprRec(exprCK, rec.Cont, dto)
		st := State{
			ExprCK:    exprCK,
			K:         TensorKind,
			SupExprCK: fromID,
			Spec: ExprSpec{
				Tensor: &Prod{ValExprCK: val, ContExprCK: cont},
			},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.LolliRec:
		val := statesFromExprRec(exprCK, rec.Val, dto)
		cont := statesFromExprRec(exprCK, rec.Cont, dto)
		st := State{
			ExprCK:    exprCK,
			K:         LolliKind,
			SupExprCK: fromID,
			Spec: ExprSpec{
				Lolli: &Prod{ValExprCK: val, ContExprCK: cont},
			},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.PlusRec:
		var choices []Sum
		for label, choice := range rec.Choices {
			cont := statesFromExprRec(exprCK, choice, dto)
			choices = append(choices, Sum{LabQN: uniqsym.ConvertToString(label), ContExprCK: cont})
		}
		st := State{
			ExprCK:    exprCK,
			K:         PlusKind,
			SupExprCK: fromID,
			Spec:      ExprSpec{Plus: choices},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.WithRec:
		var choices []Sum
		for label, choice := range rec.Choices {
			cont := statesFromExprRec(exprCK, choice, dto)
			choices = append(choices, Sum{LabQN: uniqsym.ConvertToString(label), ContExprCK: cont})
		}
		st := State{
			ExprCK:    exprCK,
			K:         WithKind,
			SupExprCK: fromID,
			Spec:      ExprSpec{With: choices},
		}
		dto.States = append(dto.States, st)
		return exprCK
	default:
		panic(desctype.ErrRecTypeUnexpected(r))
	}
}

func errUnexpectedKind(k ExprKind) error {
	return fmt.Errorf("unexpected kind %v", k)
}
