package adapter

import (
	"strings"
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func TestValidationRules(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		rules   []validation.Rule
		wantErr bool
	}{
		{name: "optional value", value: "Type_1", rules: Optional},
		{name: "required value", value: "Type_1", rules: Required},
		{name: "empty optional", value: "", rules: Optional, wantErr: true},
		{name: "empty required", value: "", rules: Required, wantErr: true},
		{name: "qualified", value: "foo.bar", rules: Required, wantErr: true},
		{name: "too long", value: strings.Repeat("a", 129), rules: Required, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.Validate(tt.value, tt.rules...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validation error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
