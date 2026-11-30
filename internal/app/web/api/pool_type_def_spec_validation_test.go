package api

import "testing"

func TestPoolTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		var expr PoolTypeExprSpec
		if err := expr.FromPoolTypeOneSpec(PoolTypeOneSpec{}); err != nil {
			return err
		}
		return (PoolTypeDefSpec{TypeName: value, Expr: expr}).Validate()
	})
}
