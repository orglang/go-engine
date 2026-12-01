package adapter

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"

	typedef "orglang/go-engine/internal/proc/typedef/core"
)

func dataFromExprRef(ref typedef.ExprRef) ExprRef {
	if ref == nil {
		panic("can't be null")
	}
	exprCK := contkey.ConvertToInt(ref.Key())
	switch ref.(type) {
	case typedef.OneRef, typedef.OneRec:
		return ExprRef{K: OneKind, ExprCK: exprCK}
	case typedef.LinkRef, typedef.LinkRec:
		return ExprRef{K: LinkKind, ExprCK: exprCK}
	case typedef.TensorRef, typedef.TensorRec:
		return ExprRef{K: TensorKind, ExprCK: exprCK}
	case typedef.LolliRef, typedef.LolliRec:
		return ExprRef{K: LolliKind, ExprCK: exprCK}
	case typedef.PlusRef, typedef.PlusRec:
		return ExprRef{K: PlusKind, ExprCK: exprCK}
	case typedef.WithRef, typedef.WithRec:
		return ExprRef{K: WithKind, ExprCK: exprCK}
	default:
		panic(typedef.ErrRefTypeUnexpected(ref))
	}
}

func dataToExprRef(dto ExprRef) (typedef.ExprRef, error) {
	exprCK, err := contkey.ConvertFromInt(dto.ExprCK)
	if err != nil {
		return nil, err
	}
	switch dto.K {
	case OneKind:
		return typedef.OneRef{ExprCK: exprCK}, nil
	case LinkKind:
		return typedef.LinkRef{ExprCK: exprCK}, nil
	case TensorKind:
		return typedef.TensorRef{ExprCK: exprCK}, nil
	case LolliKind:
		return typedef.LolliRef{ExprCK: exprCK}, nil
	case PlusKind:
		return typedef.PlusRef{ExprCK: exprCK}, nil
	case WithKind:
		return typedef.WithRef{ExprCK: exprCK}, nil
	default:
		panic(errUnexpectedKind(dto.K))
	}
}

func dataToExprRec(dto ExprRec) (typedef.ExprRec, error) {
	states := make(map[int64]State, len(dto.States))
	for _, state := range dto.States {
		if _, exists := states[state.ExprCK]; exists {
			return nil, fmt.Errorf("duplicate process type-expression state ID %d", state.ExprCK)
		}
		states[state.ExprCK] = state
	}
	root, exists := states[dto.ExprCK]
	if !exists {
		return nil, fmt.Errorf("missing process type-expression root state %d", dto.ExprCK)
	}
	return statesToExprRec(states, root)
}

func dataFromExprRec(rec typedef.ExprRec) (ExprRec, error) {
	if rec == nil {
		return ExprRec{}, errors.New("nil process type-expression record")
	}
	dto := &ExprRec{
		ExprCK: contkey.ConvertToInt(rec.Key()),
		States: nil,
	}
	if _, err := statesFromExprRec(0, rec, dto); err != nil {
		return ExprRec{}, err
	}
	return *dto, nil
}

func statesToExprRec(states map[int64]State, st State) (typedef.ExprRec, error) {
	return statesToExprRecVisited(states, st, make(map[int64]struct{}))
}

func statesToExprRecVisited(states map[int64]State, st State, visiting map[int64]struct{}) (typedef.ExprRec, error) {
	if _, exists := visiting[st.ExprCK]; exists {
		return nil, fmt.Errorf("cyclic process type-expression state reference %d", st.ExprCK)
	}
	visiting[st.ExprCK] = struct{}{}
	defer delete(visiting, st.ExprCK)

	exprCK, err := contkey.ConvertFromInt(st.ExprCK)
	if err != nil {
		return nil, err
	}
	switch st.K {
	case OneKind:
		return typedef.OneRec{ExprCK: exprCK}, nil
	case LinkKind:
		typeQN, err := uniqsym.ConvertFromString(st.Spec.Link)
		if err != nil {
			return nil, err
		}
		return typedef.LinkRec{ExprCK: exprCK, TypeQN: typeQN}, nil
	case TensorKind:
		if st.Spec.Tensor == nil {
			return nil, fmt.Errorf("process tensor state %d is missing its payload", st.ExprCK)
		}
		b, err := stateToExprRec(states, st.Spec.Tensor.ValExprCK, visiting)
		if err != nil {
			return nil, err
		}
		c, err := stateToExprRec(states, st.Spec.Tensor.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.TensorRec{ExprCK: exprCK, Val: b, Cont: c}, nil
	case LolliKind:
		if st.Spec.Lolli == nil {
			return nil, fmt.Errorf("process lolli state %d is missing its payload", st.ExprCK)
		}
		y, err := stateToExprRec(states, st.Spec.Lolli.ValExprCK, visiting)
		if err != nil {
			return nil, err
		}
		z, err := stateToExprRec(states, st.Spec.Lolli.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.LolliRec{ExprCK: exprCK, Val: y, Cont: z}, nil
	case PlusKind:
		choices := make(map[uniqsym.ADT]typedef.ExprRec, len(st.Spec.Plus))
		for _, ch := range st.Spec.Plus {
			choice, err := stateToExprRec(states, ch.ContExprCK, visiting)
			if err != nil {
				return nil, err
			}
			label, err := uniqsym.ConvertFromString(ch.LabQN)
			if err != nil {
				return nil, err
			}
			if _, exists := choices[label]; exists {
				return nil, fmt.Errorf("duplicate process choice label %q", uniqsym.ConvertToString(label))
			}
			choices[label] = choice
		}
		return typedef.PlusRec{ExprCK: exprCK, Choices: choices}, nil
	case WithKind:
		choices := make(map[uniqsym.ADT]typedef.ExprRec, len(st.Spec.With))
		for _, ch := range st.Spec.With {
			choice, err := stateToExprRec(states, ch.ContExprCK, visiting)
			if err != nil {
				return nil, err
			}
			label, err := uniqsym.ConvertFromString(ch.LabQN)
			if err != nil {
				return nil, err
			}
			if _, exists := choices[label]; exists {
				return nil, fmt.Errorf("duplicate process choice label %q", uniqsym.ConvertToString(label))
			}
			choices[label] = choice
		}
		return typedef.WithRec{ExprCK: exprCK, Choices: choices}, nil
	default:
		return nil, errUnexpectedKind(st.K)
	}
}

func stateToExprRec(states map[int64]State, exprCK int64, visiting map[int64]struct{}) (typedef.ExprRec, error) {
	state, exists := states[exprCK]
	if !exists {
		return nil, fmt.Errorf("missing process type-expression state %d", exprCK)
	}
	return statesToExprRecVisited(states, state, visiting)
}

func statesFromExprRec(fromID int64, r typedef.ExprRec, dto *ExprRec) (int64, error) {
	if r == nil {
		return 0, fmt.Errorf("nil process type-expression child under state %d", fromID)
	}
	exprCK := contkey.ConvertToInt(r.Key())
	switch rec := r.(type) {
	case typedef.OneRec:
		dto.States = append(dto.States, State{ExprCK: exprCK, K: OneKind, SupExprCK: fromID})
		return exprCK, nil
	case typedef.LinkRec:
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: LinkKind, SupExprCK: fromID,
			Spec: ExprSpec{Link: uniqsym.ConvertToString(rec.TypeQN)},
		})
		return exprCK, nil
	case typedef.TensorRec:
		val, err := statesFromExprRec(exprCK, rec.Val, dto)
		if err != nil {
			return 0, err
		}
		cont, err := statesFromExprRec(exprCK, rec.Cont, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: TensorKind, SupExprCK: fromID,
			Spec: ExprSpec{Tensor: &Prod{ValExprCK: val, ContExprCK: cont}},
		})
		return exprCK, nil
	case typedef.LolliRec:
		val, err := statesFromExprRec(exprCK, rec.Val, dto)
		if err != nil {
			return 0, err
		}
		cont, err := statesFromExprRec(exprCK, rec.Cont, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: LolliKind, SupExprCK: fromID,
			Spec: ExprSpec{Lolli: &Prod{ValExprCK: val, ContExprCK: cont}},
		})
		return exprCK, nil
	case typedef.PlusRec:
		labels := make([]uniqsym.ADT, 0, len(rec.Choices))
		for label := range rec.Choices {
			labels = append(labels, label)
		}
		slices.SortFunc(labels, func(a, b uniqsym.ADT) int {
			return strings.Compare(uniqsym.ConvertToString(a), uniqsym.ConvertToString(b))
		})
		choices := make([]Sum, 0, len(labels))
		for _, label := range labels {
			cont, err := statesFromExprRec(exprCK, rec.Choices[label], dto)
			if err != nil {
				return 0, err
			}
			choices = append(choices, Sum{LabQN: uniqsym.ConvertToString(label), ContExprCK: cont})
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: PlusKind, SupExprCK: fromID, Spec: ExprSpec{Plus: choices},
		})
		return exprCK, nil
	case typedef.WithRec:
		labels := make([]uniqsym.ADT, 0, len(rec.Choices))
		for label := range rec.Choices {
			labels = append(labels, label)
		}
		slices.SortFunc(labels, func(a, b uniqsym.ADT) int {
			return strings.Compare(uniqsym.ConvertToString(a), uniqsym.ConvertToString(b))
		})
		choices := make([]Sum, 0, len(labels))
		for _, label := range labels {
			cont, err := statesFromExprRec(exprCK, rec.Choices[label], dto)
			if err != nil {
				return 0, err
			}
			choices = append(choices, Sum{LabQN: uniqsym.ConvertToString(label), ContExprCK: cont})
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: WithKind, SupExprCK: fromID, Spec: ExprSpec{With: choices},
		})
		return exprCK, nil
	default:
		return 0, typedef.ErrRecTypeUnexpected(r)
	}
}

func errUnexpectedKind(k ExprKind) error {
	return fmt.Errorf("unexpected kind %v", k)
}
