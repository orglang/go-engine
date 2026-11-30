package adapter

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func TestRequired(t *testing.T) {
	for _, value := range []int64{1, 2, 100} {
		if err := validation.Validate(value, Required...); err != nil {
			t.Errorf("positive sequence number %d rejected: %v", value, err)
		}
	}
	for _, value := range []int64{0, -1} {
		if err := validation.Validate(value, Required...); err == nil {
			t.Errorf("invalid sequence number %d accepted", value)
		}
	}
}
