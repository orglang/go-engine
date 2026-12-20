package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
)

type EvalRec struct {
	EvalID string `db:"eval_id"`
	ExecID string `db:"exec_id"`
	TermID string `db:"term_id"`
}

type EvalSnap1 struct {
	ExecPtr   execrootadapter.RootPtr `db:"sem"`
	StructVar *execvaradapter.VarRec  `db:"struct_var"`
	LinearVar *execvaradapter.VarRec  `db:"linear_var"`
}

type EvalSnap2 struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	StructVars []execvaradapter.VarRec `db:"struct_vars"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}
