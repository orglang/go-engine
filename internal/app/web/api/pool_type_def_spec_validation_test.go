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

func TestPoolTypeExprValidateRejectsDuplicateProcessQualifiedNames(t *testing.T) {
	var cont PoolTypeExprSpec
	if err := cont.FromPoolTypeOneSpec(PoolTypeOneSpec{}); err != nil {
		t.Fatal(err)
	}
	var expr PoolTypeExprSpec
	err := expr.FromPoolTypePlusSpec(PoolTypePlusSpec{
		ProcQns:  []string{"ProcA", "ProcA"},
		ContExpr: cont,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := expr.Validate(); err == nil {
		t.Fatal("expected duplicate process qualified name error")
	}
}
