package core

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
)

func TestInlineExpressionContentKeysAreTyped(t *testing.T) {
	value := symbol.New("accepted")
	dataKey, _, err := DataExprContentKey(value)
	if err != nil {
		t.Fatal(err)
	}
	patternKey, _, err := PatExprContentKey(value)
	if err != nil {
		t.Fatal(err)
	}
	if dataKey != patternKey {
		t.Fatal("identical symbol values must have the same content key for data and patterns")
	}
}
