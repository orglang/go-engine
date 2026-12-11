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
		SetPoolTypeOneSpec(&res, ogen.PoolTypeOneSpec{})
	case "link":
		if expr.Link == nil {
			return res, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		linkSpec := ogen.PoolTypeLinkSpec{
			Link: ogen.AnyTypeLinkSpec{TypeQn: ogen.AnyUniqsym(expr.Link.TypeQn)},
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
			SetPoolTypeUpSpec(&res, ogen.PoolTypeUpSpec{ContExpr: &cont})
		} else {
			SetPoolTypeDownSpec(&res, ogen.PoolTypeDownSpec{ContExpr: &cont})
		}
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
		if expr.Kind == "with" {
			SetPoolTypeWithSpec(&res, ogen.PoolTypeWithSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		} else {
			SetPoolTypePlusSpec(&res, ogen.PoolTypePlusSpec{
				ProcQns:  procQns,
				ContExpr: &cont,
			})
		}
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

func SetPoolTermAcquireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcquireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcquireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermHireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermHireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermHireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermReleaseSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermReleaseSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermReleaseSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermAcceptSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcceptSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcceptSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermApplySpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermApplySpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermApplySpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermDetachSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermDetachSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermDetachSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetProcTypeOneSpec(dst *ogen.ProcTypeExprSpec, v ogen.ProcTypeOneSpec) error {
	var sum ogen.ProcTypeExprSpecSum
	sum.SetProcTypeOneSpec(v)
	dst.SetOneOf(sum)
	return nil
}

func SetPoolTypeOneSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeOneSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeOneSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeLinkSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeLinkSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeLinkSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeUpSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeUpSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeUpSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeDownSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeDownSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeDownSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeWithSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeWithSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeWithSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypePlusSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypePlusSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypePlusSpec(v)
	dst.SetOneOf(sum)
}
