package core

import (
	"fmt"
	"strings"

	symbol "orglang/go-engine/internal/adt/symbol/core"
)

const sep = "."

func ConvertFromString(str string) (ADT, error) {
	if str == "" {
		return empty, fmt.Errorf("invalid value: %s", str)
	}
	idx := strings.LastIndex(str, sep)
	if idx < 0 {
		return New(symbol.New(str)), nil
	}
	sym, err := symbol.ConvertFromString(str[idx+1:])
	if err != nil {
		return empty, err
	}
	ns, err := ConvertFromString(str[:idx])
	if err != nil {
		return empty, err
	}
	return ns.New(sym), nil
}

func ConvertToString(adt ADT) string {
	// The zero value represents an absent qualified symbol.
	if adt.sym == symbol.Zero {
		return ""
	}
	sym := symbol.ConvertToString(adt.sym)
	if adt.ns == nil {
		return sym
	}
	ns := ConvertToString(*adt.ns)
	return ns + sep + sym
}
