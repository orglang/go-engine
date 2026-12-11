package harness

import (
	"fmt"

	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/fixture/pool"
)

// Newogen.PoolTypeExprSpec converts an independent pool fixture expression into
// the generated Ogen client's union request model.
func Newogen.PoolTypeExprSpec(expr pool.TypeExpr) (ogen.PoolTypeExprSpec, error) {
	var res ogen.PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		Setogen.PoolTypeOneSpec(&res, ogen.PoolTypeOneSpec{})
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := ogen.PoolTypeLinkSpec{
			Link: ogen.AnyTypeLinkSpec{TypeQn: ogen.AnyUniqsym(expr.Link.TypeQn)},
		}
		Setogen.PoolTypeLinkSpec(&res, linkSpec)
	case "up", "down":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := Newogen.PoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		if expr.Kind == "up" {
			Setogen.PoolTypeUpSpec(&res, ogen.PoolTypeUpSpec{ContExpr: &cont})
		} else {
			Setogen.PoolTypeDownSpec(&res, ogen.PoolTypeDownSpec{ContExpr: &cont})
		}
	case "with", "plus":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := Newogen.PoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		procQns := make([]ogen.AnyUniqsym, len(expr.ProcQns))
		for i, qn := range expr.ProcQns {
			procQns[i] = ogen.AnyUniqsym(qn)
		}
		if expr.Kind == "with" {
			Setogen.PoolTypeWithSpec(&res, ogen.PoolTypeWithSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		} else {
			Setogen.PoolTypePlusSpec(&res, ogen.PoolTypePlusSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		}
	default:
		return res, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return res, nil
}
