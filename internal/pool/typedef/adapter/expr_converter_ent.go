package adapter

import (
	"fmt"
	"slices"
	"strings"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"

	typedef "orglang/go-engine/internal/pool/typedef/core"
)

func dataFromExprRef(ref typedef.ExprRef) ExprRef {
	if ref == nil {
		panic("can't be nil")
	}
	exprCK := contkey.ConvertToInt(ref.Key())
	switch ref.(type) {
	case typedef.OneRef, typedef.OneRec:
		return ExprRef{K: OneKind, ExprCK: exprCK}
	case typedef.LinkRef, typedef.LinkRec:
		return ExprRef{K: LinkKind, ExprCK: exprCK}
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
	case PlusKind:
		return typedef.PlusRef{ExprCK: exprCK}, nil
	case WithKind:
		return typedef.WithRef{ExprCK: exprCK}, nil
	default:
		panic(errExprKindUnexpected(dto.K))
	}
}

func dataToExprRec(dto ExprRec) (typedef.ExprRec, error) {
	states := make(map[int64]State, len(dto.States))
	for _, state := range dto.States {
		if _, exists := states[state.ExprCK]; exists {
			return nil, fmt.Errorf("duplicate pool type-expression state ID %d", state.ExprCK)
		}
		states[state.ExprCK] = state
	}
	root, exists := states[dto.ExprCK]
	if !exists {
		return nil, fmt.Errorf("missing pool type-expression root state %d", dto.ExprCK)
	}
	return statesToExprRec(states, root)
}

func dataFromExprRec(rec typedef.ExprRec) (ExprRec, error) {
	if rec == nil {
		return ExprRec{}, fmt.Errorf("nil pool type-expression record")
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
		return nil, fmt.Errorf("cyclic pool type-expression state reference %d", st.ExprCK)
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
		xactQN, err := uniqsym.ConvertFromString(st.Spec.Link)
		if err != nil {
			return nil, err
		}
		return typedef.LinkRec{ExprCK: exprCK, TypeQN: xactQN}, nil
	case PlusKind:
		if st.Spec.Plus == nil {
			return nil, fmt.Errorf("pool plus state %d is missing its payload", st.ExprCK)
		}
		if err := validateUniqueProcessQNs(st.Spec.Plus.ProcQNs); err != nil {
			return nil, fmt.Errorf("pool plus state %d: %w", st.ExprCK, err)
		}
		procQNs, err := uniqsym.ConvertFromStrings(st.Spec.Plus.ProcQNs)
		if err != nil {
			return nil, err
		}
		contExpr, err := stateToExprRec(states, st.Spec.Plus.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.PlusRec{ExprCK: exprCK, ProcQNs: procQNs, ContExpr: contExpr}, nil
	case WithKind:
		if st.Spec.With == nil {
			return nil, fmt.Errorf("pool with state %d is missing its payload", st.ExprCK)
		}
		if err := validateUniqueProcessQNs(st.Spec.With.ProcQNs); err != nil {
			return nil, fmt.Errorf("pool with state %d: %w", st.ExprCK, err)
		}
		procQNs, err := uniqsym.ConvertFromStrings(st.Spec.With.ProcQNs)
		if err != nil {
			return nil, err
		}
		contExpr, err := stateToExprRec(states, st.Spec.With.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.WithRec{ExprCK: exprCK, ProcQNs: procQNs, ContExpr: contExpr}, nil
	case UpKind:
		if st.Spec.Up == nil {
			return nil, fmt.Errorf("pool up state %d is missing its payload", st.ExprCK)
		}
		contExpr, err := stateToExprRec(states, st.Spec.Up.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.UpRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	case DownKind:
		if st.Spec.Down == nil {
			return nil, fmt.Errorf("pool down state %d is missing its payload", st.ExprCK)
		}
		contExpr, err := stateToExprRec(states, st.Spec.Down.ContExprCK, visiting)
		if err != nil {
			return nil, err
		}
		return typedef.DownRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	default:
		return nil, errExprKindUnexpected(st.K)
	}
}

func stateToExprRec(states map[int64]State, exprCK int64, visiting map[int64]struct{}) (typedef.ExprRec, error) {
	state, exists := states[exprCK]
	if !exists {
		return nil, fmt.Errorf("missing pool type-expression state %d", exprCK)
	}
	return statesToExprRecVisited(states, state, visiting)
}

func validateUniqueProcessQNs(qns []string) error {
	seen := make(map[string]int, len(qns))
	for i, qn := range qns {
		if first, exists := seen[qn]; exists {
			return fmt.Errorf("duplicate process qualified name %q at index %d (first at index %d)", qn, i, first)
		}
		seen[qn] = i
	}
	return nil
}

func statesFromExprRec(supExprCK int64, r typedef.ExprRec, dto *ExprRec) (int64, error) {
	if r == nil {
		return 0, fmt.Errorf("nil pool type-expression child under state %d", supExprCK)
	}
	exprCK := contkey.ConvertToInt(r.Key())
	switch rec := r.(type) {
	case typedef.OneRec:
		dto.States = append(dto.States, State{ExprCK: exprCK, K: OneKind, SupExprCK: supExprCK})
		return exprCK, nil
	case typedef.LinkRec:
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: LinkKind, SupExprCK: supExprCK,
			Spec: ExprSpec{Link: uniqsym.ConvertToString(rec.TypeQN)},
		})
		return exprCK, nil
	case typedef.PlusRec:
		procQNs := uniqsym.ConvertToStrings(rec.ProcQNs)
		slices.Sort(procQNs)
		contExprCK, err := statesFromExprRec(exprCK, rec.ContExpr, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: PlusKind, SupExprCK: supExprCK,
			Spec: ExprSpec{Plus: &Sum{ProcQNs: procQNs, ContExprCK: contExprCK}},
		})
		return exprCK, nil
	case typedef.WithRec:
		procQNs := uniqsym.ConvertToStrings(rec.ProcQNs)
		slices.Sort(procQNs)
		contExprCK, err := statesFromExprRec(exprCK, rec.ContExpr, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: WithKind, SupExprCK: supExprCK,
			Spec: ExprSpec{With: &Sum{ProcQNs: procQNs, ContExprCK: contExprCK}},
		})
		return exprCK, nil
	case typedef.UpRec:
		contExprCK, err := statesFromExprRec(exprCK, rec.ContExpr, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: UpKind, SupExprCK: supExprCK,
			Spec: ExprSpec{Up: &Shift{ContExprCK: contExprCK}},
		})
		return exprCK, nil
	case typedef.DownRec:
		contExprCK, err := statesFromExprRec(exprCK, rec.ContExpr, dto)
		if err != nil {
			return 0, err
		}
		dto.States = append(dto.States, State{
			ExprCK: exprCK, K: DownKind, SupExprCK: supExprCK,
			Spec: ExprSpec{Down: &Shift{ContExprCK: contExprCK}},
		})
		return exprCK, nil
	default:
		return 0, typedef.ErrRecTypeUnexpected(r)
	}
}

func errExprKindUnexpected(k ExprKind) error {
	return fmt.Errorf("expr kind unexpected: %v", k)
}
