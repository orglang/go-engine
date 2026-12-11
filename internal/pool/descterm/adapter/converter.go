package adapter

import (
	"fmt"

	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

// OgenTermVarToCore converts an Ogen term variable into its domain representation.
func OgenTermVarToCore(source ogenapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	var target termvar.VarSpec
	channel, err := symbol.ConvertFromString(string(source.CommPh))
	if err != nil {
		return target, err
	}
	target.ChnlPH = channel
	typeQN, err := qualsym.ConvertFromString(string(source.TypeQn))
	if err != nil {
		return target, err
	}
	target.TypeQN = typeQN
	return target, nil
}

