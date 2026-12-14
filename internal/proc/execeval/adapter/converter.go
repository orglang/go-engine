package adapter

import (
	"orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func DataFromMod(source execeval.EvalMod) (EvalMod, error) {
	execRootPtrs, err := adapter.DataFromRootPtrs(source.ExecRootPtrs)
	if err != nil {
		return EvalMod{}, err
	}
	return EvalMod{
		ExecRootPtrs: execRootPtrs,
		LinearVars:   execvaradapter.DataFromLinearRecs(source.LinearVars),
	}, nil
}
