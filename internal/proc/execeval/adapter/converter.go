package adapter

import (
	"orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func DataFromMod(source execeval.EvalMod) (EvalMod, error) {
	execRefs, err := adapter.DataFromRefs(source.ExecRootRefs)
	if err != nil {
		return EvalMod{}, err
	}
	return EvalMod{
		ExecRootRefs: execRefs,
		LinearVars:   execvaradapter.DataFromLinearRecs(source.LinearVars),
	}, nil
}
