package adapter

import execeval "orglang/go-engine/internal/proc/execeval/adapter"

type ActRec struct {
	EvalID string           `db:"eval_id"`
	CommID string           `db:"comm_id"`
	ActNr  int64            `db:"act_nr"`
	ExecID string           `db:"exec_id"`
	ExecRN int64            `db:"exec_rn"`
	ChnlID string           `db:"chnl_id"`
	K      StepKind         `db:"kind"`
	Expr   execeval.ExprRec `db:"expr" fieldopt:"noexpand"`
}

type StepKind int16

const (
	NonStep StepKind = iota
	MsgStep
	SvcStep
)
