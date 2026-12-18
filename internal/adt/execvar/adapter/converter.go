package adapter

import (
	"database/sql"

	contkeyadapter "orglang/go-engine/internal/adt/contkey/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
	"orglang/go-engine/internal/adt/symbol"
	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
)

func DataFromVarRec(rec execvar.VarRec) VarRec {
	switch value := rec.(type) {
	case execvar.StructRec:
		return DataFromStructRec(value)
	case execvar.LinearRec:
		return DataFromLinearRec(value)
	default:
		panic(execvar.ErrUnexpectedVarRecType(rec))
	}
}

func DataFromStructRec(rec execvar.StructRec) VarRec {
	return VarRec{
		EvalID:   identityadapter.ConvertToNullString(rec.EvalID),
		ExecID:   identityadapter.ConvertToNullString(rec.RootPtr.ExecID),
		ExecRN:   seqnumadapter.ConvertToNullInt(rec.RootPtr.ExecRN),
		CommID:   identityadapter.ConvertToNullString(rec.CommID),
		ChnlID:   identityadapter.ConvertToNullString(rec.ChnlID),
		ChnlPH:   symboladapter.ConvertToNullString(rec.ChnlPH),
		ExprCK:   contkeyadapter.ConvertToNullInt(rec.ExprCK),
		ChnlSide: ConvertSideToNullInt(rec.ChnlSide),
	}
}

func DataFromLinearRec(rec execvar.LinearRec) VarRec {
	return VarRec{
		ExecID:   identityadapter.ConvertToNullString(rec.RootPtr.ExecID),
		ExecRN:   seqnumadapter.ConvertToNullInt(rec.RootPtr.ExecRN),
		CommID:   identityadapter.ConvertToNullString(rec.CommID),
		ChnlID:   identityadapter.ConvertToNullString(rec.ChnlID),
		ChnlPH:   symboladapter.ConvertToNullString(rec.ChnlPH),
		ExprCK:   contkeyadapter.ConvertToNullInt(rec.ExprCK),
		ChnlSide: ConvertSideToNullInt(rec.ChnlSide),
	}
}

func DataFromStructMap(recMap map[symbol.ADT]execvar.StructRec) []VarRec {
	dtos := make([]VarRec, 0, len(recMap))
	for _, rec := range recMap {
		dtos = append(dtos, DataFromStructRec(rec))
	}
	return dtos
}

func DataToStructMap(dtos []VarRec) (map[symbol.ADT]execvar.StructRec, error) {
	recMap := make(map[symbol.ADT]execvar.StructRec, len(dtos))
	for _, dto := range dtos {
		rec, err := DataToStructRec(dto)
		if err != nil {
			return nil, err
		}
		recMap[rec.ChnlPH] = rec
	}
	return recMap, nil
}

func DataFromLinearMap(recMap map[symbol.ADT]execvar.LinearRec) []VarRec {
	dtos := make([]VarRec, 0, len(recMap))
	for _, rec := range recMap {
		dtos = append(dtos, DataFromLinearRec(rec))
	}
	return dtos
}

func DataToLinearMap(dtos []VarRec) (map[symbol.ADT]execvar.LinearRec, error) {
	recMap := make(map[symbol.ADT]execvar.LinearRec, len(dtos))
	for _, dto := range dtos {
		rec, err := DataToLinearRec(dto)
		if err != nil {
			return nil, err
		}
		recMap[rec.ChnlPH] = rec
	}
	return recMap, nil
}

func DataToStructRec(dto VarRec) (execvar.StructRec, error) {
	ref, err := dataToRootPtr(dto)
	if err != nil {
		return execvar.StructRec{}, err
	}
	commID, err := identityadapter.ConvertFromNullString(dto.CommID)
	if err != nil {
		return execvar.StructRec{}, err
	}
	chnlID, err := identityadapter.ConvertFromNullString(dto.ChnlID)
	if err != nil {
		return execvar.StructRec{}, err
	}
	chnlPH, err := symboladapter.ConvertFromNullString(dto.ChnlPH)
	if err != nil {
		return execvar.StructRec{}, err
	}
	evalID, err := identityadapter.ConvertFromNullString(dto.EvalID)
	if err != nil { return execvar.StructRec{}, err }
	return execvar.StructRec{
		EvalID:   evalID,
		RootPtr:  ref,
		CommID:   commID,
		ChnlID:   chnlID,
		ChnlPH:   chnlPH,
		ChnlSide: ConvertSideFromNullInt(dto.ChnlSide),
		ExprCK:   contkeyadapter.ConvertFromNullInt(dto.ExprCK),
	}, nil
}

func DataToLinearRec(dto VarRec) (execvar.LinearRec, error) {
	ref, err := dataToRootPtr(dto)
	if err != nil {
		return execvar.LinearRec{}, err
	}
	commID, err := identityadapter.ConvertFromNullString(dto.CommID)
	if err != nil {
		return execvar.LinearRec{}, err
	}
	chnlID, err := identityadapter.ConvertFromNullString(dto.ChnlID)
	if err != nil {
		return execvar.LinearRec{}, err
	}
	chnlPH, err := symboladapter.ConvertFromNullString(dto.ChnlPH)
	if err != nil {
		return execvar.LinearRec{}, err
	}
	evalID, err := identityadapter.ConvertFromNullString(dto.EvalID)
	if err != nil { return execvar.LinearRec{}, err }
	return execvar.LinearRec{
		EvalID:   evalID,
		RootPtr:  ref,
		CommID:   commID,
		ChnlID:   chnlID,
		ChnlPH:   chnlPH,
		ChnlSide: ConvertSideFromNullInt(dto.ChnlSide),
		ExprCK:   contkeyadapter.ConvertFromNullInt(dto.ExprCK),
	}, nil
}

func DataFromStructRecs(recs []execvar.StructRec) []VarRec {
	if recs == nil {
		return nil
	}
	dtos := make([]VarRec, len(recs))
	for i, rec := range recs {
		dtos[i] = DataFromStructRec(rec)
	}
	return dtos
}

func DataFromLinearRecs(recs []execvar.LinearRec) []VarRec {
	if recs == nil {
		return nil
	}
	dtos := make([]VarRec, len(recs))
	for i, rec := range recs {
		dtos[i] = DataFromLinearRec(rec)
	}
	return dtos
}

func DataToStructRecs(dtos []VarRec) ([]execvar.StructRec, error) {
	if dtos == nil {
		return nil, nil
	}
	recs := make([]execvar.StructRec, len(dtos))
	for i, dto := range dtos {
		rec, err := DataToStructRec(dto)
		if err != nil {
			return nil, err
		}
		recs[i] = rec
	}
	return recs, nil
}

func DataToLinearRecs(dtos []VarRec) ([]execvar.LinearRec, error) {
	if dtos == nil {
		return nil, nil
	}
	recs := make([]execvar.LinearRec, len(dtos))
	for i, dto := range dtos {
		rec, err := DataToLinearRec(dto)
		if err != nil {
			return nil, err
		}
		recs[i] = rec
	}
	return recs, nil
}

func mustIdentity(value sql.NullString) identity.ADT {
	if !value.Valid { return identity.ADT(\"\") }
	id, err := identityadapter.ConvertFromString(value.String)
	if err != nil { panic(err) }
	return id
}

func dataToRootPtr(dto VarRec) (execroot.RootPtr, error) {
	execID, err := identityadapter.ConvertFromNullString(dto.ExecID)
	if err != nil {
		return execroot.RootPtr{}, err
	}
	return execroot.RootPtr{
		ExecID: execID,
		ExecRN: seqnumadapter.ConvertFromNullInt(dto.ExecRN),
	}, nil
}

func ConvertSideToNullInt(value execvar.Side) sql.NullInt16 {
	return sql.NullInt16{Int16: int16(value), Valid: true}
}

func ConvertSideFromNullInt(value sql.NullInt16) execvar.Side {
	if value.Valid {
		return execvar.Side(value.Int16)
	}
	return execvar.Side(0)
}

func ConvertModeToNullInt(value execvar.Mode) sql.NullInt16 {
	return sql.NullInt16{Int16: int16(value), Valid: true}
}

func ConvertModeFromNullInt(value sql.NullInt16) execvar.Mode {
	if value.Valid {
		return execvar.Mode(value.Int16)
	}
	return execvar.Mode(0)
}
