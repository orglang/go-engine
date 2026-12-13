package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type EvalRec struct {
	RootRef  execroot.RootRef
	TermQN   uniqsym.ADT
	LiabMode execvar.Mode
}

type EvalMod struct {
	ExecRootRefs   []execroot.RootRef
	LinearVars []execvar.LinearRec
}

type EvalEff struct {
	Steps []execstep.StepSpec
}

type takeResult struct {
	Mod           EvalMod
	Effects       EvalEff
	Communication execcomm.CommMod
}

type EvalVarsSnapRec struct {
	RootRef    execroot.RootRef
	LinearVars []execvar.LinearRec
}

type EvalSnap struct {
	RootRef    execroot.RootRef
	LinearVars map[symbol.ADT]execvar.LinearRec
}

type TypeEnv struct {
	TypeDefs  map[uniqsym.ADT]desctype.DefRec
	TypeExprs map[contkey.ADT]desctype.ExprRec
}

func ChnlPH(rec execvar.LinearRec) symbol.ADT { return rec.ChnlPH }
