package adapter

import (
	execrootadapter "orglang/go-engine/internal/adt/execroot/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"

	descterm "orglang/go-engine/internal/pool/descterm/core"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

func OgenUniqsymToCore(value ogenapi.AnyUniqsym) (uniqsym.ADT, error) {
	return uniqsym.ConvertFromString(string(value))
}

func DataToEvalSnap1(dto EvalSnap1) (execeval.EvalSnap1, error) {
	rootPtr, err := execrootadapter.DataToRootPtr(dto.ExecPtr)
	if err != nil {
		return execeval.EvalSnap1{}, err
	}
	mode := execvar.Mode(dto.LiabMode)
	switch mode {
	case execvar.StructMode:
		rec, err := execvaradapter.DataToStructRec(*dto.StructVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{EvalPtr: execroot.EvalPtr{EvalID: rec.GetEvalPtr().EvalID, RootPtr: rootPtr}, LiabVar: rec}, nil
	case execvar.LinearMode:
		rec, err := execvaradapter.DataToLinearRec(*dto.LinearVar)
		if err != nil {
			return execeval.EvalSnap1{}, err
		}
		return execeval.EvalSnap1{EvalPtr: execroot.EvalPtr{EvalID: rec.GetEvalPtr().EvalID, RootPtr: rootPtr}, LiabVar: rec}, nil
	default:
		panic(execvar.ErrUnexpectedVarMode(mode))
	}
}

func DataToEvalRec(dto EvalRec) (execeval.EvalRec, error) {
	evalID, err := identity.ConvertFromString(dto.EvalID)
	if err != nil {
		return execeval.EvalRec{}, err
	}
	execID, err := identity.ConvertFromString(dto.ExecID)
	if err != nil {
		return execeval.EvalRec{}, err
	}
	termID, err := identity.ConvertFromString(dto.TermID)
	if err != nil {
		return execeval.EvalRec{}, err
	}
	return execeval.EvalRec{
		EvalPtr: execroot.EvalPtr{
			EvalID:  evalID,
			RootPtr: execroot.RootPtr{ExecID: execID},
		},
		TermPtr:  descterm.TermPtr{TermID: termID},
		LiabMode: execvar.Mode(dto.LiabMode),
	}, nil
}

func DataFromEvalRec(rec execeval.EvalRec) EvalRec {
	return EvalRec{
		EvalID:   identity.ConvertToString(rec.EvalPtr.EvalID),
		ExecID:   identity.ConvertToString(rec.EvalPtr.RootPtr.ExecID),
		TermID:   identity.ConvertToString(rec.TermPtr.TermID),
		LiabMode: int16(rec.LiabMode),
	}
}

func DataToEvalSnap2(dto EvalSnap2) (execeval.EvalSnap2, error) {
	evalID, err := identity.ConvertFromString(dto.EvalID)
	if err != nil {
		return execeval.EvalSnap2{}, err
	}
	execID, err := identity.ConvertFromString(dto.ExecID)
	if err != nil {
		return execeval.EvalSnap2{}, err
	}
	structVars, err := execvaradapter.DataToStructRecs(dto.StructVars)
	if err != nil {
		return execeval.EvalSnap2{}, err
	}
	linearVars, err := execvaradapter.DataToLinearRecs(dto.LinearVars)
	if err != nil {
		return execeval.EvalSnap2{}, err
	}
	return execeval.EvalSnap2{
		EvalPtr: execroot.EvalPtr{
			EvalID:  evalID,
			RootPtr: execroot.RootPtr{ExecID: execID, ExecRN: seqnum.ADT(dto.ExecRN)},
		},
		LiabMode:   execvar.Mode(dto.LiabMode),
		StructVars: structVars,
		LinearVars: linearVars,
	}, nil
}

func DataFromEvalSnap2(rec execeval.EvalSnap2) EvalSnap2 {
	return EvalSnap2{
		EvalID:     identity.ConvertToString(rec.EvalPtr.EvalID),
		ExecID:     identity.ConvertToString(rec.EvalPtr.RootPtr.ExecID),
		ExecRN:     int64(rec.EvalPtr.RootPtr.ExecRN),
		LiabMode:   int16(rec.LiabMode),
		StructVars: execvaradapter.DataFromStructRecs(rec.StructVars),
		LinearVars: execvaradapter.DataFromLinearRecs(rec.LinearVars),
	}
}
