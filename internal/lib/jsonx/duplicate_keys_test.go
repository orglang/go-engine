package jsonx

import "testing"

func TestRejectDuplicateObjectKeys(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "unique keys", input: `{"type":"plus","choices":{"a":{"kind":"one"},"b":{"kind":"one"}}}`},
		{name: "duplicate root key", input: `{"type":"one","type":"link"}`, wantErr: true},
		{name: "duplicate nested key", input: `{"choices":{"a":{"kind":"one","kind":"link"}}}`, wantErr: true},
		{name: "duplicate keys in separate objects", input: `{"left":{"kind":"one"},"right":{"kind":"link"}}`},
		{name: "invalid JSON", input: `{"key":`, wantErr: true},
		{name: "trailing value", input: `{} {}`, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := RejectDuplicateObjectKeys([]byte(test.input))
			if (err != nil) != test.wantErr {
				t.Fatalf("RejectDuplicateObjectKeys() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
