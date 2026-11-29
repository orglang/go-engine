package uniqsym

import (
	"strings"
	"testing"
)

func TestValidateLtreeString(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "single label", value: "Process"},
		{name: "qualified path", value: "example.process_v2"},
		{name: "hyphen", value: "example.my-process"},
		{name: "empty", value: "", wantErr: true},
		{name: "empty label", value: "example..process", wantErr: true},
		{name: "space", value: "example.my process", wantErr: true},
		{name: "slash", value: "example/my-process", wantErr: true},
		{name: "punctuation", value: "example.process!", wantErr: true},
		{name: "overlong label", value: strings.Repeat("a", 1001), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateLtreeString(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateLtreeString(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
		})
	}
}
