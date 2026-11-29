package symbol

import "testing"

func TestADTValidate(t *testing.T) {
	tests := []struct {
		name string
		value ADT
		wantErr bool
	}{
		{name: "valid", value: ADT("Type_1")},
		{name: "empty", value: Zero, wantErr: true},
		{name: "qualified", value: ADT("foo.bar"), wantErr: true},
		{name: "too long", value: ADT(string(make([]byte, 129))), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.value.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
