package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type EvalRec struct {
	EvalID   identity.ADT
	ExecPtr  execroot.RootPtr
	TermPtr  descterm.TermPtr
	LiabMode execvar.Mode
}

type EvalMod struct {
	ExecPtrs   []execroot.RootPtr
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

type EvalSnap struct {
	EvalID     identity.ADT
	ExecPtr    execroot.RootPtr
	LinearVars []execvar.LinearRec
}

type EvalVarsSnap struct {
	EvalID     identity.ADT
	ExecPtr    execroot.RootPtr
	LinearVars map[symbol.ADT]execvar.LinearRec
}

type TypeEnv struct {
	TypeDefs  map[uniqsym.ADT]desctype.DefRec
	TypeExprs map[contkey.ADT]desctype.ExprRec
}

func ChnlPH(rec execvar.LinearRec) symbol.ADT { return rec.ChnlPH }
