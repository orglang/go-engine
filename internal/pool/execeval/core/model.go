package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"

	desctype "orglang/go-engine/internal/pool/desctype/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
)

type EvalSpec struct {
	// ссылка на декларацию вновь создаваемого пула
	TermQN uniqsym.ADT
	// внутренняя и внешняя ссылки на вновь создаваемый пул
	LiabVar execvar.VarSpec
	// внутренние и внешние ссылки на ранее созданные пулы
	AssetVars []execvar.VarSpec
}

type EvalPtr struct {
	EvalID  identity.ADT
	RootPtr execroot.RootPtr
}

type EvalRec struct {
	EvalID   identity.ADT
	RootPtr  execroot.RootPtr
	TermQN   uniqsym.ADT
	LiabMode execvar.Mode
}

type EvalMod struct {
	RootPtr execroot.RootPtr
	Vars    []execvar.VarRec
}

func (mod EvalMod) isEmpty() bool { return len(mod.Vars) == 0 }

type EvalEff struct {
	Steps []execstep.StepSpec
}

type EvalSnap1 struct {
	RootPtr execroot.RootPtr
	LiabVar execvar.VarRec
}

type EvalSnap2 struct {
	EvalID     identity.ADT
	RootPtr    execroot.RootPtr
	LiabMode   execvar.Mode
	StructVars []execvar.StructRec
	LinearVars []execvar.LinearRec
}

type EvalSnap3 struct {
	EvalID      identity.ADT
	RootPtr     execroot.RootPtr
	StructVars  map[symbol.ADT]execvar.StructRec
	StructExprs map[symbol.ADT]desctype.ExprRec
	LinearVars  map[symbol.ADT]execvar.LinearRec
	LinearExprs map[symbol.ADT]desctype.ExprRec
}
