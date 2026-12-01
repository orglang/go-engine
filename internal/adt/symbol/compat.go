package symbol

import core "orglang/go-engine/internal/adt/symbol/core"

type ADT = core.ADT

var Zero = core.Zero

func New(str string) ADT {
	return core.New(str)
}

func ConvertFromString(str string) (ADT, error) {
	return core.ConvertFromString(str)
}

func ConvertToString(adt ADT) string {
	return core.ConvertToString(adt)
}

func ConvertFromStrings(values []string) ([]ADT, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]ADT, len(values))
	for i, value := range values {
		converted, err := ConvertFromString(value)
		if err != nil {
			return nil, err
		}
		result[i] = converted
	}
	return result, nil
}

func ConvertToStrings(values []ADT) []string {
	if values == nil {
		return nil
	}
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = ConvertToString(value)
	}
	return result
}
