package adapter

import (
	"orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func DataFromMod(source execeval.EvalMod) (EvalMod, error) {
	execRootPtrs, err := adapter.DataFromRootPtrs(source.ExecPtrs)
	if err != nil {
		return EvalMod{}, err
	}
	return EvalMod{
		ExecPtrs: execRootPtrs,
		LinearVars:   execvaradapter.DataFromLinearRecs(source.LinearVars),
	}, nil
}
