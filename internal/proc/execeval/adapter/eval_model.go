package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
)

type EvalRec struct {
	EvalID   string `db:"eval_id"`
	ExecID   string `db:"exec_id"`
	ExecRN   int64  `db:"exec_rn"`
	TermQN   string
	LiabMode int16 `db:"liab_mode"`
}

type EvalMod struct {
	ExecRootPtrs []execrootadapter.RootPtr
	LinearVars   []execvaradapter.VarRec
}

type EvalSnap struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	LiabMode   int16                   `db:"liab_mode"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}
