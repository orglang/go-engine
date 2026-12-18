package adapter

import (
	"fmt"
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	identity "orglang/go-engine/internal/adt/identity/core"
	execeval "orglang/go-engine/internal/pool/execeval/adapter"

	commact "orglang/go-engine/internal/pool/commact/core"
)

func DataFromStepRec(r commact.ActRec) ActRec {
	switch rec := r.(type) {
	case commact.PubRec:
		rootPtr := execrootadapter.DataFromRootPtr(rec.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalID),
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootPtr.ExecID,
			ExecRN: rootPtr.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      PubKind,
			Expr:   execeval.DataFromExprRec(rec.ValExpr),
		}
	case commact.SubRec:
		rootPtr := execrootadapter.DataFromRootPtr(rec.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalID),
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootPtr.ExecID,
			ExecRN: rootPtr.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      SubKind,
			Expr:   execeval.DataFromExprRec(rec.ContExpr),
		}
	default:
		panic(commact.ErrActRecTypeUnexpected(r))
	}
}

func DataToStepRec(dto ActRec) (commact.ActRec, error) {
	switch dto.K {
	case PubKind:
		rec, err := DataToPubRec(dto)
		if err != nil { return nil, err }
		rec.EvalID, err = identity.ConvertFromString(dto.EvalID)
		return rec, err
	case SubKind:
		rec, err := DataToSubRec(dto)
		if err != nil { return nil, err }
		rec.EvalID, err = identity.ConvertFromString(dto.EvalID)
		return rec, err
	default:
		panic(fmt.Errorf("act kind unexpected: %v", dto.K))
	}
}
