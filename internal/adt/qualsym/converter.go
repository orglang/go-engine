package qualsym

import (
	"fmt"
	"strings"

	"orglang/go-engine/internal/adt/symbol"
)

const sep = "."

// ConvertFromString parses a symbol optionally qualified by one symbol.
func ConvertFromString(value string) (ADT, error) {
	parts := strings.Split(value, sep)
	switch len(parts) {
	case 1:
		name, err := symbol.ConvertFromString(parts[0])
		if err != nil {
			return ADT{}, err
		}
		return New(name), nil
	case 2:
		qualifier, err := symbol.ConvertFromString(parts[0])
		if err != nil {
			return ADT{}, err
		}
		name, err := symbol.ConvertFromString(parts[1])
		if err != nil {
			return ADT{}, err
		}
		return New(name).Qualify(qualifier), nil
	default:
		return ADT{}, fmt.Errorf("invalid qualified symbol: %s", value)
	}
}

// ConvertToString formats a qualified symbol.
func ConvertToString(value ADT) string {
	if value.name == symbol.Zero {
		panic("invalid value")
	}
	if !value.IsQualified() {
		return symbol.ConvertToString(value.name)
	}
	return symbol.ConvertToString(value.qualifier) + sep + symbol.ConvertToString(value.name)
}
