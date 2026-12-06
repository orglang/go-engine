package qualsym

import "testing"

func TestConvertFromString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
		valid bool
	}{
		{input: "Provider", want: "Provider", valid: true},
		{input: "shared.Provider", want: "shared.Provider", valid: true},
		{input: "", valid: false},
		{input: "shared.org.Provider", valid: false},
		{input: "shared.", valid: false},
		{input: ".Provider", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ConvertFromString(tt.input)
			if !tt.valid {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("ConvertFromString() error = %v", err)
			}
			if value := ConvertToString(got); value != tt.want {
				t.Fatalf("ConvertToString() = %q, want %q", value, tt.want)
			}
		})
	}
}
