package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
)

type EvalRec struct {
	EvalID   string `db:"eval_id"`
	ExecID   string `db:"exec_id"`
	ExecRN   int64  `db:"exec_rn"`
	TermQN   string `db:"term_qn"`
	LiabMode int16  `db:"liab_mode"`
}

type EvalSnap1 struct {
	RootPtr   execrootadapter.RootPtr `db:"sem"`
	LiabMode  int16                   `db:"exec.liab_mode"`
	StructVar *execvaradapter.VarRec  `db:"struct_var"`
	LinearVar *execvaradapter.VarRec  `db:"linear_var"`
}

type EvalSnap2 struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	LiabMode   int16                   `db:"liab_mode"`
	StructVars []execvaradapter.VarRec `db:"struct_vars"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}
