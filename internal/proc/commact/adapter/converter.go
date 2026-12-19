package adapter

import (
	"fmt"

	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"

	commact "orglang/go-engine/internal/proc/commact/core"
	execeval "orglang/go-engine/internal/proc/execeval/adapter"
)

func DataFromStepRec(r commact.ActRec) (ActRec, error) {
	switch rec := r.(type) {
	case commact.PubRec:
		expr, err := execeval.DataFromExprRec(rec.ValExpr)
		if err != nil {
			return ActRec{}, err
		}
		rootPtr := execrootadapter.DataFromRootPtr(rec.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalID),
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootPtr.ExecID,
			ExecRN: rootPtr.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      MsgStep,
			Expr:   expr,
		}, nil
	case commact.SubRec:
		expr, err := execeval.DataFromExprRec(rec.ContExpr)
		if err != nil {
			return ActRec{}, err
		}
		rootPtr := execrootadapter.DataFromRootPtr(rec.RootPtr)
		return ActRec{
			EvalID: identity.ConvertToString(rec.EvalID),
			CommID: identity.ConvertToString(rec.CommID),
			ActNr:  int64(rec.ActNr),
			ExecID: rootPtr.ExecID,
			ExecRN: rootPtr.ExecRN,
			ChnlID: identity.ConvertToString(rec.ChnlID),
			K:      SvcStep,
			Expr:   expr,
		}, nil
	default:
		panic(commact.ErrActRecTypeUnexpected(r))
	}
}

func DataToStepRec(dto ActRec) (commact.ActRec, error) {
	evalID, err := identity.ConvertFromString(dto.EvalID)
	if err != nil {
		return nil, err
	}
	commID, err := identity.ConvertFromString(dto.CommID)
	if err != nil {
		return nil, err
	}
	rootID, err := identity.ConvertFromString(dto.ExecID)
	if err != nil {
		return nil, err
	}
	chnlID, err := identity.ConvertFromString(dto.ChnlID)
	if err != nil {
		return nil, err
	}
	expr, err := execeval.DataToExprRec(dto.Expr)
	if err != nil {
		return nil, err
	}
	rootPtr := execroot.RootPtr{ExecID: rootID, ExecRN: seqnum.ADT(dto.ExecRN)}
	switch dto.K {
	case MsgStep:
		return commact.PubRec{EvalID: evalID, CommID: commID, ActNr: seqnum.ADT(dto.ActNr), RootPtr: rootPtr, ChnlID: chnlID, ValExpr: expr}, nil
	case SvcStep:
		return commact.SubRec{EvalID: evalID, CommID: commID, ActNr: seqnum.ADT(dto.ActNr), RootPtr: rootPtr, ChnlID: chnlID, ContExpr: expr}, nil
	default:
		return nil, fmt.Errorf("unexpected Act kind: %v", dto.K)
	}
}
