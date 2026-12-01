package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"

	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

type EvalSpec struct {
	// ссылка на декларацию вновь создаваемого пула
	TermQN uniqsym.ADT
	// внутренняя и внешняя ссылки на вновь создаваемый пул
	LiabVar execvar.VarSpec
	// внутренние и внешние ссылки на ранее созданные пулы
	AssetVars []execvar.VarSpec
}

type EvalRec struct {
	RootRef  execroot.RootRef
	TermQN   uniqsym.ADT
	LiabMode execvar.Mode
}

type EvalMod struct {
	RootRef execroot.RootRef
	Vars    []execvar.VarRec
}

func (mod EvalMod) isEmpty() bool { return len(mod.Vars) == 0 }

type EvalEff struct {
	Steps []execstep.StepSpec
}

type EvalSnap1 struct {
	RootRef execroot.RootRef
	LiabVar execvar.VarRec
}

type EvalSnap2 struct {
	RootRef    execroot.RootRef
	LiabMode   execvar.Mode
	StructVars []execvar.StructRec
	LinearVars []execvar.LinearRec
}

type EvalSnap3 struct {
	RootRef     execroot.RootRef
	StructVars  map[symbol.ADT]execvar.StructRec
	StructExprs map[symbol.ADT]typedef.ExprRec
	LinearVars  map[symbol.ADT]execvar.LinearRec
	LinearExprs map[symbol.ADT]typedef.ExprRec
}
