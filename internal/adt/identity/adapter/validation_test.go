package adapter

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"orglang/go-engine/internal/adt/identity"
)

func TestRequired(t *testing.T) {
	if err := validation.Validate(identity.New().String(), Required...); err != nil {
		t.Fatalf("valid identity rejected: %v", err)
	}
	for _, value := range []string{"", "not-an-identity", "00000000000000000000"} {
		if err := validation.Validate(value, Required...); err == nil {
			t.Errorf("invalid identity %q accepted", value)
		}
	}
}
