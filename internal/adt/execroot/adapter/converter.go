package adapter

import (
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
)

func DataFromRootRec(rec execroot.RootRec) RootRec {
	return RootRec{
		ExecID: rec.ExecID.String(),
		ExecRN: int64(rec.ExecRN),
	}
}

func (dto RootRec) ToDomain() (execroot.RootRec, error) {
	id, err := identity.ConvertFromString(dto.ExecID)
	if err != nil {
		return execroot.RootRec{}, err
	}
	return execroot.RootRec{RootPtr: execroot.RootPtr{
		ExecID: id,
		ExecRN: seqnum.ADT(dto.ExecRN),
	}}, nil
}
