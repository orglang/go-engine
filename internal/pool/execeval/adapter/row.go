package adapter

type execEvalPtrRow struct {
	EvalID string `db:"eval_id"`
	ExecID string `db:"exec_id"`
	ExecRN int64  `db:"exec_rn"`
}

type execImportRow struct {
	AliasName      string `db:"alias_name"`
	ImporteeExecID string `db:"importee_exec_id"`
}

type execImportTargetExistsRow struct {
	TargetExists bool `db:"target_exists"`
}
