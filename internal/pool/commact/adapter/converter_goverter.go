package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"

	commact "orglang/go-engine/internal/pool/commact/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/seqnum/core:Convert.*
// goverter:extend orglang/go-engine/internal/pool/execeval/adapter:Data.*
var (
	// goverter:map EvalID EvalID
	// goverter:map ExecID ExecID
	// goverter:ignore ExecRN
	DataToEvalPtr func(ActRec) (execroot.EvalPtr, error)
	// goverter:map . EvalPtr
	// goverter:map Expr ValExpr
	DataToPubRec func(ActRec) (commact.PubRec, error)
	// goverter:map . EvalPtr
	// goverter:map Expr ContExpr
	DataToSubRec func(ActRec) (commact.SubRec, error)
)
