package adapter

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"

	commact "orglang/go-engine/internal/proc/commact/core"
)

func DataFromExprRec(r commact.ExprRec) (ExprRec, error) {
	switch rec := r.(type) {
	case commact.CloseRec:
		return ExprRec{
			K:     CloseExpr,
			Close: &CloseRec{X: symbol.ConvertToString(rec.ContChnlPH)},
		}, nil
	case commact.WaitRec:
		dto, err := dataFromExprSpec(rec.ContExpr)
		if err != nil {
			return ExprRec{}, err
		}
		return ExprRec{
			K: WaitExpr,
			Wait: &WaitRec{
				X:      symbol.ConvertToString(rec.ContChnlPH),
				ContES: dto,
			},
		}, nil
	case commact.SendRec:
		commID := identity.ConvertToString(rec.CommID)
		return ExprRec{
			K: SendExpr,
			Send: &SendRec{
				X:         symbol.ConvertToString(rec.CommChnlPH),
				A:         identity.ConvertToString(rec.ContChnlID),
				B:         identity.ConvertToString(rec.ValChnlID),
				CommID:    commID,
				ValExprCK: int64(rec.ValExprCK),
			},
		}, nil
	case commact.RecvRec:
		dto, err := dataFromExprSpec(rec.ContExpr)
		if err != nil {
			return ExprRec{}, err
		}
		return ExprRec{
			K: RecvExpr,
			Recv: &RecvRec{
				X:      symbol.ConvertToString(rec.CommChnlPH),
				A:      identity.ConvertToString(rec.ContChnlID),
				Y:      symbol.ConvertToString(rec.NewChnlPH),
				ContES: dto,
			},
		}, nil
	case commact.DataRec:
		return ExprRec{
			K: DataExpr,
			Data: &DataRec{
				X:          symbol.ConvertToString(rec.CommChnlPH),
				A:          identity.ConvertToString(rec.ContChnlID),
				DataExpr:   symbol.ConvertToString(rec.DataExpr),
				DataExprCK: int64(rec.DataExprCK),
			},
		}, nil
	case commact.CaseRec:
		matches := make([]MatchRec, len(rec.MatchExprs))
		for i, match := range rec.MatchExprs {
			dto, err := dataFromExprSpec(match.ContExpr)
			if err != nil {
				return ExprRec{}, err
			}
			matches[i] = MatchRec{PatExpr: string(match.PatExpr), PatExprCK: int64(match.PatExprCK), ContES: dto}
		}
		return ExprRec{
			K: CaseExpr,
			Case: &CaseRec{
				X:          symbol.ConvertToString(rec.CommChnlPH),
				A:          identity.ConvertToString(rec.ContChnlID),
				MatchExprs: matches,
			},
		}, nil
	case commact.FwdRec:
		return ExprRec{
			K: FwdExpr,
			Fwd: &FwdRec{
				X: symbol.ConvertToString(rec.CommChnlPH),
				B: identity.ConvertToString(rec.ContChnlID),
			},
		}, nil
	default:
		panic(commact.ErrExprTypeUnexpected(rec))
	}
}

func DataToExprRec(dto ExprRec) (commact.ExprRec, error) {
	switch dto.K {
	case CloseExpr:
		a, err := symbol.ConvertFromString(dto.Close.X)
		if err != nil {
			return nil, err
		}
		return commact.CloseRec{ContChnlPH: a}, nil
	case WaitExpr:
		x, err := symbol.ConvertFromString(dto.Wait.X)
		if err != nil {
			return nil, err
		}
		cont, err := dataToExprSpec(dto.Wait.ContES)
		if err != nil {
			return nil, err
		}
		return commact.WaitRec{ContChnlPH: x, ContExpr: cont}, nil
	case SendExpr:
		x, err := symbol.ConvertFromString(dto.Send.X)
		if err != nil {
			return nil, err
		}
		a, err := identity.ConvertFromString(dto.Send.A)
		if err != nil {
			return nil, err
		}
		valID, err := identity.ConvertFromString(dto.Send.B)
		if err != nil {
			return nil, err
		}
		commID, err := identity.ConvertFromString(dto.Send.CommID)
		if err != nil {
			return nil, err
		}
		return commact.SendRec{
			CommChnlPH: x,
			ContChnlID: a,
			ValChnlID:  valID,
			ValExprCK:  contkey.ADT(dto.Send.ValExprCK),
			CommID:     commID,
		}, nil
	case RecvExpr:
		x, err := symbol.ConvertFromString(dto.Recv.X)
		if err != nil {
			return nil, err
		}
		a, err := identity.ConvertFromString(dto.Recv.A)
		if err != nil {
			return nil, err
		}
		y, err := symbol.ConvertFromString(dto.Recv.Y)
		if err != nil {
			return nil, err
		}
		cont, err := dataToExprSpec(dto.Recv.ContES)
		if err != nil {
			return nil, err
		}
		return commact.RecvRec{CommChnlPH: x, ContChnlID: a, NewChnlPH: y, ContExpr: cont}, nil
	case DataExpr:
		a, err := symbol.ConvertFromString(dto.Data.X)
		if err != nil {
			return nil, err
		}
		contID, err := identity.ConvertFromString(dto.Data.A)
		if err != nil {
			return nil, err
		}
		label, err := symbol.ConvertFromString(dto.Data.DataExpr)
		if err != nil {
			return nil, err
		}
		return commact.DataRec{CommChnlPH: a, ContChnlID: contID, DataExprCK: contkey.ADT(dto.Data.DataExprCK), DataExpr: label}, nil
	case CaseExpr:
		x, err := symbol.ConvertFromString(dto.Case.X)
		if err != nil {
			return nil, err
		}
		contID, err := identity.ConvertFromString(dto.Case.A)
		if err != nil {
			return nil, err
		}
		matches := make([]commact.MatchRec, len(dto.Case.MatchExprs))
		for i, match := range dto.Case.MatchExprs {
			cont, err := dataToExprSpec(match.ContES)
			if err != nil {
				return nil, err
			}
			label, err := symbol.ConvertFromString(match.PatExpr)
			if err != nil {
				return nil, err
			}
			matches[i] = commact.MatchRec{PatExpr: label, PatExprCK: contkey.ADT(match.PatExprCK), ContExpr: cont}
		}
		return commact.CaseRec{CommChnlPH: x, ContChnlID: contID, MatchExprs: matches}, nil
	case FwdExpr:
		x, err := symbol.ConvertFromString(dto.Fwd.X)
		if err != nil {
			return nil, err
		}
		b, err := identity.ConvertFromString(dto.Fwd.B)
		if err != nil {
			return nil, err
		}
		return commact.FwdRec{CommChnlPH: x, ContChnlID: b}, nil
	default:
		panic(errUnexpectedExprKind(dto.K))
	}
}

func dataFromExprSpec(s commact.ExprSpec) (ExprSpec, error) {
	switch spec := s.(type) {
	case commact.CloseSpec:
		return ExprSpec{
			K:     CloseExpr,
			Close: &CloseSpec{X: symbol.ConvertToString(spec.ContChnlPH)},
		}, nil
	case commact.WaitSpec:
		dto, err := dataFromExprSpec(spec.ContExpr)
		if err != nil {
			return ExprSpec{}, err
		}
		return ExprSpec{
			K: WaitExpr,
			Wait: &WaitSpec{
				X:      symbol.ConvertToString(spec.ContChnlPH),
				ContES: dto,
			},
		}, nil
	case commact.SendSpec:
		return ExprSpec{
			K: SendExpr,
			Send: &SendSpec{
				X: symbol.ConvertToString(spec.CommChnlPH),
				Y: symbol.ConvertToString(spec.ValChnlPH),
			},
		}, nil
	case commact.RecvSpec:
		dto, err := dataFromExprSpec(spec.ContExpr)
		if err != nil {
			return ExprSpec{}, err
		}
		return ExprSpec{
			K: RecvExpr,
			Recv: &RecvSpec{
				X:      symbol.ConvertToString(spec.CommChnlPH),
				Y:      symbol.ConvertToString(spec.NewChnlPH),
				ContES: dto,
			},
		}, nil
	case commact.DataSpec:
		cont, err := dataFromExprSpec(spec.ContExpr)
		if err != nil {
			return ExprSpec{}, err
		}
		return ExprSpec{
			K: DataExpr,
			Data: &DataSpec{
				X:          symbol.ConvertToString(spec.CommChnlPH),
				DataExpr:   symbol.ConvertToString(spec.DataExpr),
				DataExprCK: int64(spec.DataExprCK),
				ContES:     cont,
			},
		}, nil
	case commact.CaseSpec:
		matches := make([]MatchSpec, len(spec.MatchExprs))
		for i, match := range spec.MatchExprs {
			dto, err := dataFromExprSpec(match.ContExpr)
			if err != nil {
				return ExprSpec{}, err
			}
			matches[i] = MatchSpec{PatExpr: string(match.PatExpr), ContES: dto}
		}
		return ExprSpec{
			K: CaseExpr,
			Case: &CaseSpec{
				X:          symbol.ConvertToString(spec.CommChnlPH),
				MatchExprs: matches,
			},
		}, nil
	case commact.FwdSpec:
		return ExprSpec{
			K: FwdExpr,
			Fwd: &FwdSpec{
				X: symbol.ConvertToString(spec.CommChnlPH),
				Y: symbol.ConvertToString(spec.ContChnlPH),
			},
		}, nil
	default:
		panic(commact.ErrExprTypeUnexpected(spec))
	}
}

func dataToExprSpec(dto ExprSpec) (commact.ExprSpec, error) {
	switch dto.K {
	case CloseExpr:
		a, err := symbol.ConvertFromString(dto.Close.X)
		if err != nil {
			return nil, err
		}
		return commact.CloseSpec{ContChnlPH: a}, nil
	case WaitExpr:
		x, err := symbol.ConvertFromString(dto.Wait.X)
		if err != nil {
			return nil, err
		}
		cont, err := dataToExprSpec(dto.Wait.ContES)
		if err != nil {
			return nil, err
		}
		return commact.WaitSpec{ContChnlPH: x, ContExpr: cont}, nil
	case SendExpr:
		x, err := symbol.ConvertFromString(dto.Send.X)
		if err != nil {
			return nil, err
		}
		y, err := symbol.ConvertFromString(dto.Send.Y)
		if err != nil {
			return nil, err
		}
		return commact.SendSpec{CommChnlPH: x, ValChnlPH: y}, nil
	case RecvExpr:
		x, err := symbol.ConvertFromString(dto.Recv.X)
		if err != nil {
			return nil, err
		}
		y, err := symbol.ConvertFromString(dto.Recv.Y)
		if err != nil {
			return nil, err
		}
		cont, err := dataToExprSpec(dto.Recv.ContES)
		if err != nil {
			return nil, err
		}
		return commact.RecvSpec{CommChnlPH: x, NewChnlPH: y, ContExpr: cont}, nil
	case DataExpr:
		x, err := symbol.ConvertFromString(dto.Data.X)
		if err != nil {
			return nil, err
		}
		label, err := symbol.ConvertFromString(dto.Data.DataExpr)
		if err != nil {
			return nil, err
		}
		cont, err := dataToExprSpec(dto.Data.ContES)
		if err != nil {
			return nil, err
		}
		dataExprCK, _, err := commact.DataExprContentKey(label)
		if err != nil {
			return nil, err
		}
		return commact.DataSpec{CommChnlPH: x, DataExpr: label, DataExprCK: dataExprCK, ContExpr: cont}, nil
	case CaseExpr:
		x, err := symbol.ConvertFromString(dto.Case.X)
		if err != nil {
			return nil, err
		}
		matches := make([]commact.MatchSpec, len(dto.Case.MatchExprs))
		for i, match := range dto.Case.MatchExprs {
			cont, err := dataToExprSpec(match.ContES)
			if err != nil {
				return nil, err
			}
			label, err := symbol.ConvertFromString(match.PatExpr)
			if err != nil {
				return nil, err
			}
			matches[i] = commact.MatchSpec{PatExpr: label, ContExpr: cont}
		}
		return commact.CaseSpec{CommChnlPH: x, MatchExprs: matches}, nil
	case FwdExpr:
		x, err := symbol.ConvertFromString(dto.Fwd.X)
		if err != nil {
			return nil, err
		}
		y, err := symbol.ConvertFromString(dto.Fwd.Y)
		if err != nil {
			return nil, err
		}
		return commact.FwdSpec{CommChnlPH: x, ContChnlPH: y}, nil
	default:
		panic(errUnexpectedExprKind(dto.K))
	}
}

func errUnexpectedExprKind(k ExprKind) error {
	return fmt.Errorf("unexpected term kind: %v", k)
}
