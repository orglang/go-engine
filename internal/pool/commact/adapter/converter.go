package adapter

import (
	"fmt"
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	identity "orglang/go-engine/internal/adt/identity/core"
	execeval "orglang/go-engine/internal/pool/execeval/adapter"

	commact "orglang/go-engine/internal/pool/commact/core"
)

func DataFromStepRec(r commact.ActRec) (ActRec, error) {
	switch rec := r.(type) {
	case commact.PubRec:
		expr, err := execeval.DataFromExprRec(rec.ValExpr)
		if err != nil {
			return ActRec{}, err
		}
		rootRef := execrootadapter.DataFromRef(rec.RootRef)
		return ActRec{
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootRef.ExecID,
			ExecRN: rootRef.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      PubKind,
			Expr:   expr,
		}, nil
	case commact.SubRec:
		expr, err := execeval.DataFromExprRec(rec.ContExpr)
		if err != nil {
			return ActRec{}, err
		}
		rootRef := execrootadapter.DataFromRef(rec.RootRef)
		return ActRec{
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootRef.ExecID,
			ExecRN: rootRef.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      SubKind,
			Expr:   expr,
		}, nil
	default:
		return ActRec{}, commact.ErrActRecTypeUnexpected(r)
	}
}

func DataToStepRec(dto ActRec) (commact.ActRec, error) {
	switch dto.K {
	case PubKind:
		return DataToPubRec(dto)
	case SubKind:
		return DataToSubRec(dto)
	default:
		return nil, fmt.Errorf("act kind unexpected: %v", dto.K)
	}
}
