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

type EvalMod struct {
	ExecPtrs   []execrootadapter.RootPtr
	LinearVars []execvaradapter.VarRec
}

type EvalSnap struct {
	EvalID     string                  `db:"eval_id"`
	ExecID     string                  `db:"exec_id"`
	ExecRN     int64                   `db:"exec_rn"`
	LinearVars []execvaradapter.VarRec `db:"linear_vars"`
}
