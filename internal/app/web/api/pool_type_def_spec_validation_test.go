package api

import "testing"

func TestPoolTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		var expr PoolTypeExprSpec
		expr.FromPoolTypeOneSpec(PoolTypeOneSpec{})
		return (PoolTypeDefSpec{TypeName: value, Expr: expr}).Validate()
	})
}
