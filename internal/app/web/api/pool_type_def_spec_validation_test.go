package api

import "testing"

func TestPoolTypeDefSpecValidate(t *testing.T) {
	testNameValidation(t, func(value string) error {
		return (PoolTypeDefSpec{TypeName: value}).Validate()
	})
}
