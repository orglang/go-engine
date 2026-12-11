package harness

import (
	"encoding/json"
	"fmt"

	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/fixture/pool"
)

// NewPoolTypeExprSpec converts an independent pool fixture expression into
// the generated Ogen client's union request model.
func NewPoolTypeExprSpec(expr pool.TypeExpr) (ogen.PoolTypeExprSpec, error) {
	var res ogen.PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		var sum ogen.PoolTypeExprSpecSum
		sum.SetPoolTypeOneSpec(ogen.PoolTypeOneSpec{})
		res.SetOneOf(sum)
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := ogen.PoolTypeLinkSpec{
			Link: ogen.AnyTypeLinkSpec{TypeQn: ogen.AnyUniqsym(expr.Link.TypeQn)},
		}
		var sum ogen.PoolTypeExprSpecSum
		sum.SetPoolTypeLinkSpec(linkSpec)
		res.SetOneOf(sum)
	case "up", "down":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		var sum ogen.PoolTypeExprSpecSum
		if expr.Kind == "up" {
			sum.SetPoolTypeUpSpec(ogen.PoolTypeUpSpec{ContExpr: &cont})
		} else {
			sum.SetPoolTypeDownSpec(ogen.PoolTypeDownSpec{ContExpr: &cont})
		}
		res.SetOneOf(sum)
	case "with", "plus":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		procQns := make([]ogen.AnyUniqsym, len(expr.ProcQns))
		for i, qn := range expr.ProcQns {
			procQns[i] = ogen.AnyUniqsym(qn)
		}
		var sum ogen.PoolTypeExprSpecSum
		if expr.Kind == "with" {
			sum.SetPoolTypeWithSpec(ogen.PoolTypeWithSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		} else {
			sum.SetPoolTypePlusSpec(ogen.PoolTypePlusSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		}
		res.SetOneOf(sum)
	default:
		return res, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return res, nil
}

func DecodeJSON[T any](data any) (T, error) {
	var value T
	b, err := json.Marshal(data)
	if err != nil {
		return value, err
	}
	err = json.Unmarshal(b, &value)
	return value, err
}

