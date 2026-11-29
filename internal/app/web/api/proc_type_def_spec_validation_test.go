package api

import "testing"

func TestProcTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		return (ProcTypeDefSpec{TypeName: value}).Validate()
	})
}
