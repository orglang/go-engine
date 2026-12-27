package adapter

import execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"

type execRootPtrRow struct {
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}

type execRootRow struct {
	ExecRN int64 `db:"exec_rn"`
}

type evalSnapRow struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}

type execImportRow struct {
	AliasName      string `db:"alias_name"`
	ImporteeExecID string `db:"importee_exec_id"`
}

type execImportTargetExistsRow struct {
	TargetExists bool `db:"target_exists"`
}
