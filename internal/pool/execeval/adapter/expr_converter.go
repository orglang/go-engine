package adapter

import (
	"fmt"

	compexpr "orglang/go-engine/internal/pool/execeval/core"
)

func DataFromExprSpec(s compexpr.ExprSpec) ExprSpec {
	switch spec := s.(type) {
	case compexpr.AcquireSpec:
		return ExprSpec{K: AcquireKind, Acquire: DataFromAcquireSpec(spec)}
	case compexpr.AcceptSpec:
		return ExprSpec{K: AcceptKind, Accept: DataFromAcceptSpec(spec)}
	case compexpr.HireSpec:
		return ExprSpec{K: HireKind, Hire: DataFromHireSpec(spec)}
	case compexpr.ApplySpec:
		return ExprSpec{K: ApplyKind, Apply: DataFromApplySpec(spec)}
	case compexpr.ReleaseSpec:
		return ExprSpec{K: ReleaseKind, Release: DataFromReleaseSpec(spec)}
	case compexpr.DetachSpec:
		return ExprSpec{K: DetachKind, Detach: DataFromDetachSpec(spec)}
	default:
		panic(compexpr.ErrSpecTypeUnexpected(s))
	}
}

func DataToExprSpec(dto ExprSpec) (compexpr.ExprSpec, error) {
	switch dto.K {
	case AcquireKind:
		if dto.Acquire == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "acquire")
		}
		return DataToAcquireSpec(dto.Acquire)
	case AcceptKind:
		if dto.Accept == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "accept")
		}
		return DataToAcceptSpec(dto.Accept)
	case HireKind:
		if dto.Hire == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "hire")
		}
		return DataToHireSpec(dto.Hire)
	case ApplyKind:
		if dto.Apply == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "apply")
		}
		return DataToApplySpec(dto.Apply)
	case ReleaseKind:
		if dto.Release == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "release")
		}
		return DataToReleaseSpec(dto.Release)
	case DetachKind:
		if dto.Detach == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "detach")
		}
		return DataToDetachSpec(dto.Detach)
	default:
		return nil, fmt.Errorf("expr kind unexpected: %v", dto.K)
	}
}

func DataFromExprRec(r compexpr.ExprRec) (ExprRec, error) {
	if r == nil {
		return ExprRec{}, fmt.Errorf("nil pool execution expression record")
	}
	switch rec := r.(type) {
	case compexpr.AcquireRec:
		return ExprRec{K: AcquireKind, Acquire: DataFromAcquireRec(rec)}, nil
	case compexpr.AcceptRec:
		return ExprRec{K: AcceptKind, Accept: DataFromAcceptRec(rec)}, nil
	case compexpr.HireRec:
		return ExprRec{K: HireKind, Hire: DataFromHireRec(rec)}, nil
	case compexpr.ApplyRec:
		return ExprRec{K: ApplyKind, Apply: DataFromApplyRec(rec)}, nil
	case compexpr.ReleaseRec:
		return ExprRec{K: ReleaseKind, Release: DataFromReleaseRec(rec)}, nil
	case compexpr.DetachRec:
		return ExprRec{K: DetachKind, Detach: DataFromDetachRec(rec)}, nil
	default:
		return ExprRec{}, compexpr.ErrRecTypeUnexpected(r)
	}
}

func DataToExprRec(dto ExprRec) (compexpr.ExprRec, error) {
	switch dto.K {
	case AcquireKind:
		if dto.Acquire == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "acquire")
		}
		return DataToAcquireRec(dto.Acquire)
	case AcceptKind:
		if dto.Accept == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "accept")
		}
		return DataToAcceptRec(dto.Accept)
	case HireKind:
		if dto.Hire == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "hire")
		}
		return DataToHireRec(dto.Hire)
	case ApplyKind:
		if dto.Apply == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "apply")
		}
		return DataToApplyRec(dto.Apply)
	case ReleaseKind:
		if dto.Release == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "release")
		}
		return DataToReleaseRec(dto.Release)
	case DetachKind:
		if dto.Detach == nil {
			return nil, fmt.Errorf("%s expression is missing its payload", "detach")
		}
		return DataToDetachRec(dto.Detach)
	default:
		return nil, fmt.Errorf("expr kind unexpected: %v", dto.K)
	}
}
