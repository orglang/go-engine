package api

import "testing"

func TestProcTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		var expr ProcTypeExprSpec
		expr.FromProcTypeOneSpec(ProcTypeOneSpec{})
		return (ProcTypeDefSpec{TypeName: value, TypeExpr: expr}).Validate()
	})
}
