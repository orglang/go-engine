package harness

import (
	"encoding/json"
	"fmt"

	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/fixture/pool"
)

// NewPoolDescTypeExprSpec converts an independent pool fixture expression into
// the generated Ogen client's union request model.
func NewPoolDescTypeExprSpec(expr pool.TypeExpr) (ogen.PoolDescTypeExprSpec, error) {
	var res ogen.PoolDescTypeExprSpec

	switch expr.Kind {
	case "one":
		var sum ogen.PoolDescTypeExprSpecSum
		sum.SetPoolDescTypeOneSpec(ogen.PoolDescTypeOneSpec{})
		res.SetOneOf(sum)
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := ogen.PoolDescTypeLinkSpec{
			TypeQn: ogen.AnyUniqsym(expr.Link.TypeQn),
		}
		var sum ogen.PoolDescTypeExprSpecSum
		sum.SetPoolDescTypeLinkSpec(linkSpec)
		res.SetOneOf(sum)
	case "up", "down":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolDescTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		var sum ogen.PoolDescTypeExprSpecSum
		if expr.Kind == "up" {
			sum.SetPoolDescTypeUpSpec(ogen.PoolDescTypeUpSpec{ContExpr: &cont})
		} else {
			sum.SetPoolDescTypeDownSpec(ogen.PoolDescTypeDownSpec{ContExpr: &cont})
		}
		res.SetOneOf(sum)
	case "with", "plus":
		if expr.ContExpr == nil {
			return res, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		cont, err := NewPoolDescTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return res, err
		}
		procQns := make([]ogen.AnyUniqsym, len(expr.ProcQns))
		for i, qn := range expr.ProcQns {
			procQns[i] = ogen.AnyUniqsym(qn)
		}
		var sum ogen.PoolDescTypeExprSpecSum
		if expr.Kind == "with" {
			sum.SetPoolDescTypeWithSpec(ogen.PoolDescTypeWithSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		} else {
			sum.SetPoolDescTypePlusSpec(ogen.PoolDescTypePlusSpec{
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
