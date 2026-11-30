package api

import "testing"

func TestProcTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		var expr ProcTypeExprSpec
		if err := expr.FromProcTypeOneSpec(ProcTypeOneSpec{}); err != nil {
			return err
		}
		return (ProcTypeDefSpec{TypeName: value, TypeExpr: expr}).Validate()
	})
}
