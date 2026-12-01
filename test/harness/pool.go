package harness

import (
	"fmt"

	"orglang/go-engine/test/fixture/pool"
)

// NewPoolTypeExprSpec converts an independent pool fixture expression into
// the generated API client's union request model.
func NewPoolTypeExprSpec(expr pool.TypeExpr) (PoolTypeExprSpec, error) {
	var result PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		if err := result.FromPoolTypeOneSpec(PoolTypeOneSpec{}); err != nil {
			return result, err
		}
	case "link":
		if expr.Link == nil {
			return result, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
			}
		if err := result.FromPoolTypeLinkSpec(PoolTypeLinkSpec{
			Link: AnyTypeLinkSpec{TypeQn: expr.Link.TypeQn},
		}); err != nil {
			return result, err
		}
	case "up", "down":
		if expr.ContExpr == nil {
			return result, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		contExpr, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return result, err
		}
		if expr.Kind == "up" {
			err = result.FromPoolTypeUpSpec(PoolTypeUpSpec{ContExpr: contExpr})
		} else {
			err = result.FromPoolTypeDownSpec(PoolTypeDownSpec{ContExpr: contExpr})
		}
		if err != nil {
			return result, err
		}
	case "with", "plus":
		if expr.ContExpr == nil {
			return result, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		contExpr, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return result, err
		}
		if expr.Kind == "with" {
			err = result.FromPoolTypeWithSpec(PoolTypeWithSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: contExpr,
			})
		} else {
			err = result.FromPoolTypePlusSpec(PoolTypePlusSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: contExpr,
			})
		}
		if err != nil {
			return result, err
		}
	default:
		return result, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return result, nil
}
