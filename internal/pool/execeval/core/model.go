package core

import (
	evalptr "orglang/go-engine/internal/adt/evalptr/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"

	descterm "orglang/go-engine/internal/pool/descterm/core"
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

type EvalPtr = evalptr.Ptr

type EvalRec struct {
	EvalPtr  EvalPtr
	TermPtr  descterm.TermPtr
	LiabMode execvar.Mode
}

type EvalMod struct {
	ExecPtr execroot.RootPtr
	Vars    []execvar.VarRec
}

func (mod EvalMod) isEmpty() bool { return len(mod.Vars) == 0 }

type EvalEff struct {
	Steps []execstep.StepSpec
}

type EvalSnap1 struct {
	ExecPtr execroot.RootPtr
	LiabVar execvar.VarRec
}

type EvalSnap2 struct {
	EvalPtr    EvalPtr
	LiabMode   execvar.Mode
	StructVars []execvar.StructRec
	LinearVars []execvar.LinearRec
}

type EvalSnap3 struct {
	EvalPtr     EvalPtr
	StructVars  map[symbol.ADT]execvar.StructRec
	StructExprs map[symbol.ADT]desctype.ExprRec
	LinearVars  map[symbol.ADT]execvar.LinearRec
	LinearExprs map[symbol.ADT]desctype.ExprRec
}
