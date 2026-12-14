package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
)

func identityToString(id identity.ADT) string {
	return identity.ConvertToString(id)
}

func dataToCommID(dto CommSnap) (identity.ADT, error) {
	return identity.ConvertFromString(dto.CommID)
}

func DataFromRec(rec execcomm.CommRec) CommRec {
	return CommRec{
		CommID:         identity.ConvertToString(rec.CommID),
		ProviderExecID: identity.ConvertToString(rec.ProviderRootPtr.ExecID),
		ProviderExecRN: int64(rec.ProviderRootPtr.ExecRN),
		ClientExecID:   identity.ConvertToString(rec.ClientRootPtr.ExecID),
		ClientExecRN:   int64(rec.ClientRootPtr.ExecRN),
		OffsetNr:       int64(rec.OffsetNr),
		ActNr:          int64(rec.ActNr),
	}
}
