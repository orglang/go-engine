package adapter

import (
	"fmt"
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	execeval "orglang/go-engine/internal/pool/execeval/adapter"

	commact "orglang/go-engine/internal/pool/commact/core"
)

func DataFromStepRec(r commact.ActRec) ActRec {
	switch rec := r.(type) {
	case commact.PubRec:
		rootPtr := execrootadapter.DataFromRootPtr(rec.EvalPtr.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalPtr.EvalID),
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootPtr.ExecID,
			ExecRN: rootPtr.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      PubKind,
			Expr:   execeval.DataFromExprRec(rec.ValExpr),
		}
	case commact.SubRec:
		rootPtr := execrootadapter.DataFromRootPtr(rec.EvalPtr.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalPtr.EvalID),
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
		return DataToPubRec(dto)
	case SubKind:
		return DataToSubRec(dto)
	default:
		panic(fmt.Errorf("act kind unexpected: %v", dto.K))
	}
}

func dataToEvalPtr(source ActRec) (execroot.EvalPtr, error) {
	evalID, err := identity.ConvertFromString(source.EvalID)
	if err != nil {
		return execroot.EvalPtr{}, err
	}
	execID, err := identity.ConvertFromString(source.ExecID)
	if err != nil {
		return execroot.EvalPtr{}, err
	}
	return execroot.EvalPtr{
		EvalID: evalID,
		RootPtr: execroot.RootPtr{
			ExecID: execID,
			ExecRN: seqnum.ADT(source.ExecRN),
		},
	}, nil
}
