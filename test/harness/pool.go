package harness

import (
	"fmt"

	"orglang/go-engine/test/fixture/pool"
)

// NewPoolTypeExprSpec converts an independent pool fixture expression into
// the generated API client's union request model.
func NewPoolTypeExprSpec(expr pool.TypeExpr) (PoolTypeExprSpec, error) {
	var res PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		if err := res.FromPoolTypeOneSpec(PoolTypeOneSpec{}); err != nil {
			return res, err
		}
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := PoolTypeLinkSpec{
			Link: AnyTypeLinkSpec{TypeQn: expr.Link.TypeQn},
		}
		if err := res.FromPoolTypeLinkSpec(linkSpec); err != nil {
			return res, err
		}
	case "up", "down":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		if expr.Kind == "up" {
			err = res.FromPoolTypeUpSpec(PoolTypeUpSpec{ContExpr: cont})
		} else {
			err = res.FromPoolTypeDownSpec(PoolTypeDownSpec{ContExpr: cont})
		}
		if err != nil {
			return res, err
		}
	case "with", "plus":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		if expr.Kind == "with" {
			err = res.FromPoolTypeWithSpec(PoolTypeWithSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: cont,
			})
		} else {
			err = res.FromPoolTypePlusSpec(PoolTypePlusSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: cont,
			})
		}
		if err != nil {
			return res, err
		}
	default:
		return res, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return res, nil
}
