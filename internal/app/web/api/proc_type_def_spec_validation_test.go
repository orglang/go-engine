package api

import "testing"

func TestProcTypeDefSpecValidate(t *testing.T) {
	testQualifiedNameValidation(t, func(value string) error {
		return (ProcTypeDefSpec{TypeQn: value}).Validate()
	})
}
