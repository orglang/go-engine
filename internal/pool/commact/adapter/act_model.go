package adapter

import execeval "orglang/go-engine/internal/pool/execeval/adapter"

type ActRec struct {
	EvalID string           `db:"eval_id"`
	CommID string           `db:"comm_id"`
	ActNr  int64            `db:"act_nr"`
	ExecID string           `db:"exec_id"`
	ExecRN int64            `db:"exec_rn"`
	ChnlID string           `db:"chnl_id"`
	K      actKind          `db:"kind"`
	Expr   execeval.ExprRec `db:"expr" fieldopt:"noexpand"`
}

type actKind int16

const (
	unkKind actKind = iota
	PubKind
	SubKind
)
