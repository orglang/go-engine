package adapter

import (
	"fmt"
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execvar "orglang/go-engine/internal/adt/execvar/core"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

func DataToEvalSnap1(dto EvalSnap1) (execeval.EvalSnap1, error) {
	ref, err := execrootadapter.DataToRef(dto.RootRef)
	if err != nil {
		return execeval.EvalSnap1{}, err
	}
	mode := execvar.Mode(dto.LiabMode)
	switch mode {
	case execvar.StructMode:
		if dto.StructVar == nil {
			return execeval.EvalSnap1{}, fmt.Errorf("struct liability variable payload is missing")
		}
		rec, err := execvaradapter.DataToStructRec(*dto.StructVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{RootRef: ref, LiabVar: rec}, nil
	case execvar.LinearMode:
		if dto.LinearVar == nil {
			return execeval.EvalSnap1{}, fmt.Errorf("linear liability variable payload is missing")
		}
		rec, err := execvaradapter.DataToLinearRec(*dto.LinearVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{RootRef: ref, LiabVar: rec}, nil
	default:
		return execeval.EvalSnap1{}, fmt.Errorf("unexpected liability mode %v", mode)
	}
}
