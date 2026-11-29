package api

import "testing"

func TestPoolTypeDefSpecValidate(t *testing.T) {
	testQualifiedNameValidation(t, func(value string) error {
		return (PoolTypeDefSpec{Qn: value}).Validate()
	})
}
