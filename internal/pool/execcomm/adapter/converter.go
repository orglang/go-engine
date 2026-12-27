package adapter

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
)

func identityToString(id identity.ADT) string {
	return identity.ConvertToString(id)
}

func dataToCommID(dto commSnapRow) (identity.ADT, error) {
	return identity.ConvertFromString(dto.CommID)
}

func DataFromRec(rec execcomm.CommRec) CommRec {
	return CommRec{
		CommID:         identity.ConvertToString(rec.CommID),
		ProviderExecID: identity.ConvertToString(rec.ProviderEvalPtr.ExecID),
		ProviderExecRN: int64(rec.ProviderEvalPtr.ExecRN),
		ProviderEvalID: identity.ConvertToString(rec.ProviderEvalPtr.EvalID),
		ClientExecID:   identity.ConvertToString(rec.ClientEvalPtr.ExecID),
		ClientExecRN:   int64(rec.ClientEvalPtr.ExecRN),
		ClientEvalID:   identity.ConvertToString(rec.ClientEvalPtr.EvalID),
		OffsetNr:       int64(rec.OffsetNr),
		ActNr:          int64(rec.ActNr),
	}
}
