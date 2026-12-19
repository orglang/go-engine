package core

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"

	commact "orglang/go-engine/internal/pool/commact/core"
)

type EvalPtr struct {
	EvalID identity.ADT
	execroot.RootPtr
}

type CommRec struct {
	CommID          identity.ADT
	ProviderEvalPtr EvalPtr
	ClientEvalPtr   EvalPtr
	OffsetNr        seqnum.ADT
	ActNr           seqnum.ADT
}

type CommMod struct {
	CommID         identity.ADT
	ProviderExecID identity.ADT
	ProviderExecRN seqnum.ADT
	OffsetNr       option.ADT[seqnum.ADT]
	Acts           []commact.ActRec
}

type CommQry struct {
	CommID identity.ADT
	ChnlID option.ADT[identity.ADT]
}

// aka Configuration
type CommSnap struct {
	CommID         identity.ADT
	ProviderExecID identity.ADT
	ProviderExecRN seqnum.ADT
	OffsetNr       seqnum.ADT
	Acts           []commact.ActRec
}

func (s CommSnap) NextAct() commact.ActRec {
	if len(s.Acts) > 0 {
		return s.Acts[0]
	}
	return nil
}
