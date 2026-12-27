package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
)

type evalRecRow struct {
	EvalID string `db:"eval_id"`
	ExecID string `db:"exec_id"`
	TermID string `db:"term_id"`
}

type execRootRow struct {
	ExecRN int64 `db:"exec_rn"`
}

type execEvalPtrRow struct {
	EvalID string `db:"eval_id"`
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}

type evalSnap1Row struct {
	ExecPtr   execrootadapter.RootPtr `db:"sem"`
	StructVar *execvaradapter.VarRec  `db:"struct_var"`
	LinearVar *execvaradapter.VarRec  `db:"linear_var"`
}

type evalSnap2Row struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	StructVars []execvaradapter.VarRec `db:"struct_vars"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}

type execImportRow struct {
	AliasName      string `db:"alias_name"`
	ImporteeExecID string `db:"importee_exec_id"`
}

type execImportTargetExistsRow struct {
	TargetExists bool `db:"target_exists"`
}
