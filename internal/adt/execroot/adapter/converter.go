package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
)

func DataFromRootRec(rec execroot.RootRec) RootRec {
	return RootRec{
		ExecID: identityadapter.ConvertToString(rec.ExecID),
		ExecRN: seqnumadapter.ConvertToInt(rec.ExecRN),
	}
}

func (dto RootRec) ToDomain() (execroot.RootRec, error) {
	id, err := identityadapter.ConvertFromString(dto.ExecID)
	if err != nil {
		return execroot.RootRec{}, err
	}
	return execroot.RootRec{RootPtr: execroot.RootPtr{
		ExecID: id,
		ExecRN: seqnumadapter.ConvertFromInt(dto.ExecRN),
	}}, nil
}
