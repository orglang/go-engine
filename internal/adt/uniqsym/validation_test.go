package uniqsym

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
		{name: "optional value", value: "root", rules: Optional},
		{name: "qualified value", value: "org.example", rules: Required},
		{name: "empty optional", value: "", rules: Optional, wantErr: true},
		{name: "empty required", value: "", rules: Required, wantErr: true},
		{name: "empty segment", value: "org..example", rules: Required, wantErr: true},
		{name: "invalid character", value: "org.example!", rules: Required, wantErr: true},
		{name: "too long", value: strings.Repeat("a", 513), rules: Required, wantErr: true},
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
