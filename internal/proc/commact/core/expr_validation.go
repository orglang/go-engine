package core

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/adt/symbol"
)

func validateExprSpec(spec ExprSpec) error {
	if spec == nil {
		return errors.New("nil process term expression")
	}
	switch s := spec.(type) {
	case CloseSpec, SendSpec, LinkSpec, FwdSpec, DetachSpec, ReleaseSpec:
		return nil
	case WaitSpec:
		return validateExprSpec(s.ContExpr)
	case RecvSpec:
		return validateExprSpec(s.ContExpr)
	case LabSpec:
		return validateExprSpec(s.ContExpr)
	case CaseSpec:
		for i, match := range s.MatchExprs {
			if _, err := symbol.ConvertFromString(string(match.PatExpr)); err != nil { return fmt.Errorf("case.match_exprs[%d].pat_expr: %w", i, err) }
			if err := validateExprSpec(match.ContExpr); err != nil { return fmt.Errorf("case.match_exprs[%d].cont_expr: %w", i, err) }
		}
		return nil
	case CallSpec:
		return validateExprSpec(s.ContExpr)
	case SpawnSpec:
		return validateExprSpec(s.ContExpr)
	case AcqureSpec:
		return validateExprSpec(s.ContExpr)
	case AcceptSpec:
		return validateExprSpec(s.ContExpr)
	default:
		return ErrExprTypeUnexpected(spec)
	}
}
