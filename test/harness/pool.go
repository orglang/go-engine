package harness

import (
	"fmt"

	"orglang/go-engine/test/fixture/pool"
)

// NewPoolTypeExprSpec converts an independent pool fixture expression into
// the generated Ogen client's union request model.
func NewPoolTypeExprSpec(expr pool.TypeExpr) (PoolTypeExprSpec, error) {
	var res PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		SetPoolTypeOneSpec(&res, PoolTypeOneSpec{})
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := PoolTypeLinkSpec{
			Link: AnyTypeLinkSpec{TypeQn: AnyUniqsym(expr.Link.TypeQn)},
		}
		SetPoolTypeLinkSpec(&res, linkSpec)
	case "up", "down":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		if expr.Kind == "up" {
			SetPoolTypeUpSpec(&res, PoolTypeUpSpec{ContExpr: &cont})
		} else {
			SetPoolTypeDownSpec(&res, PoolTypeDownSpec{ContExpr: &cont})
		}
	case "with", "plus":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		procQns := make([]AnyUniqsym, len(expr.ProcQns))
		for i, qn := range expr.ProcQns {
			procQns[i] = AnyUniqsym(qn)
		}
		if expr.Kind == "with" {
			SetPoolTypeWithSpec(&res, PoolTypeWithSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		} else {
			SetPoolTypePlusSpec(&res, PoolTypePlusSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		}
	default:
		return res, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return res, nil
}
