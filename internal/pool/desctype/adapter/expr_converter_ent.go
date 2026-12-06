package adapter

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"

	desctype "orglang/go-engine/internal/pool/desctype/core"
)

func dataFromExprRef(ref desctype.ExprRef) ExprRef {
	if ref == nil {
		panic("can't be nil")
	}
	exprCK := contkey.ConvertToInt(ref.Key())
	switch ref.(type) {
	case desctype.OneRef, desctype.OneRec:
		return ExprRef{K: OneKind, ExprCK: exprCK}
	case desctype.LinkRef, desctype.LinkRec:
		return ExprRef{K: LinkKind, ExprCK: exprCK}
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
	case PlusKind:
		return desctype.PlusRef{ExprCK: exprCK}, nil
	case WithKind:
		return desctype.WithRef{ExprCK: exprCK}, nil
	default:
		panic(errExprKindUnexpected(dto.K))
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
		xactQN, err := uniqsym.ConvertFromString(st.Spec.Link)
		if err != nil {
			return nil, err
		}
		return desctype.LinkRec{ExprCK: exprCK, TypeQN: xactQN}, nil
	case PlusKind:
		procQNs, err := uniqsym.ConvertFromStrings(st.Spec.Plus.ProcQNs)
		if err != nil {
			return nil, err
		}
		contExpr, err := statesToExprRec(states, states[st.Spec.Plus.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.PlusRec{ExprCK: exprCK, ProcQNs: procQNs, ContExpr: contExpr}, nil
	case WithKind:
		procQNs, err := uniqsym.ConvertFromStrings(st.Spec.With.ProcQNs)
		if err != nil {
			return nil, err
		}
		contExpr, err := statesToExprRec(states, states[st.Spec.With.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.WithRec{ExprCK: exprCK, ProcQNs: procQNs, ContExpr: contExpr}, nil
	case UpKind:
		contExpr, err := statesToExprRec(states, states[st.Spec.Up.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.UpRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	case DownKind:
		contExpr, err := statesToExprRec(states, states[st.Spec.Down.ContExprCK])
		if err != nil {
			return nil, err
		}
		return desctype.DownRec{ExprCK: exprCK, ContExpr: contExpr}, nil
	default:
		panic(errExprKindUnexpected(st.K))
	}
}

func statesFromExprRec(supExprCK int64, r desctype.ExprRec, dto *ExprRec) int64 {
	exprCK := contkey.ConvertToInt(r.Key())
	switch rec := r.(type) {
	case desctype.OneRec:
		st := State{ExprCK: exprCK, K: OneKind, SupExprCK: supExprCK}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.LinkRec:
		st := State{
			ExprCK:    exprCK,
			K:         LinkKind,
			SupExprCK: supExprCK,
			Spec: ExprSpec{
				Link: uniqsym.ConvertToString(rec.TypeQN),
			},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.PlusRec:
		st := State{
			ExprCK:    exprCK,
			K:         PlusKind,
			SupExprCK: supExprCK,
			Spec: ExprSpec{Plus: &Sum{
				ProcQNs:    uniqsym.ConvertToStrings(rec.ProcQNs),
				ContExprCK: statesFromExprRec(exprCK, rec.ContExpr, dto),
			}},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.WithRec:
		st := State{
			ExprCK:    exprCK,
			K:         WithKind,
			SupExprCK: supExprCK,
			Spec: ExprSpec{With: &Sum{
				ProcQNs:    uniqsym.ConvertToStrings(rec.ProcQNs),
				ContExprCK: statesFromExprRec(exprCK, rec.ContExpr, dto),
			}},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.UpRec:
		st := State{
			ExprCK:    exprCK,
			K:         UpKind,
			SupExprCK: supExprCK,
			Spec: ExprSpec{Up: &Shift{
				ContExprCK: statesFromExprRec(exprCK, rec.ContExpr, dto),
			}},
		}
		dto.States = append(dto.States, st)
		return exprCK
	case desctype.DownRec:
		st := State{
			ExprCK:    exprCK,
			K:         DownKind,
			SupExprCK: supExprCK,
			Spec: ExprSpec{Down: &Shift{
				ContExprCK: statesFromExprRec(exprCK, rec.ContExpr, dto),
			}},
		}
		dto.States = append(dto.States, st)
		return exprCK
	default:
		panic(desctype.ErrRecTypeUnexpected(r))
	}
}

func errExprKindUnexpected(k ExprKind) error {
	return fmt.Errorf("expr kind unexpected: %v", k)
}
