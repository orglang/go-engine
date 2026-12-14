package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

func OgenUniqsymToCore(value ogenapi.AnyUniqsym) (uniqsym.ADT, error) {
	return uniqsym.ConvertFromString(string(value))
}

func DataToEvalSnap1(dto EvalSnap1) (execeval.EvalSnap1, error) {
	rootPtr, err := execrootadapter.DataToRootPtr(dto.RootPtr)
	if err != nil {
		return execeval.EvalSnap1{}, err
	}
	mode := execvar.Mode(dto.LiabMode)
	switch mode {
	case execvar.StructMode:
		rec, err := execvaradapter.DataToStructRec(*dto.StructVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{RootPtr: rootPtr, LiabVar: rec}, nil
	case execvar.LinearMode:
		rec, err := execvaradapter.DataToLinearRec(*dto.LinearVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{RootPtr: rootPtr, LiabVar: rec}, nil
	default:
		panic(execvar.ErrUnexpectedVarMode(mode))
	}
}
