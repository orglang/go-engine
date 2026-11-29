package uniqsym

import "testing"

func TestADTValidate(t *testing.T) {
	tests := []struct {
		name string
		value string
		wantErr bool
	}{
		{name: "single segment", value: "root"},
		{name: "qualified", value: "org.example"},
		{name: "empty", value: "", wantErr: true},
		{name: "empty segment", value: "org..example", wantErr: true},
		{name: "invalid character", value: "org.example!", wantErr: true},
		{name: "too long", value: string(make([]byte, 513)), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := ConvertFromString(tt.value)
			if err == nil {
				err = value.Validate()
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
