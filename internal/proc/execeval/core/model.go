package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type EvalRec struct {
	RootRef  execroot.RootRef
	LiabMode execvar.Mode
}

type EvalMod struct {
	ExecRefs   []execroot.RootRef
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

// aka Configuration
type EvalSnap struct {
	RootRef    execroot.RootRef
	LinearVars map[symbol.ADT]execvar.LinearRec
}

type Env struct {
	TypeDefs  map[uniqsym.ADT]typedef.DefRec
	TypeExprs map[contkey.ADT]typedef.ExprRec
	ProcDecs  map[identity.ADT]descterm.DecRec
}

func ChnlPH(rec execvar.LinearRec) symbol.ADT { return rec.ChnlPH }
