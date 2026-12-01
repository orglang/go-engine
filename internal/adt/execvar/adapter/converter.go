package adapter

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"

	contkeyadapter "orglang/go-engine/internal/adt/contkey/adapter"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
)

func DataFromVarRec(rec execvar.VarRec) (VarRec, error) {
	if rec == nil {
		return VarRec{}, fmt.Errorf("nil execution variable record")
	}
	switch value := rec.(type) {
	case execvar.StructRec:
		return DataFromStructRec(value), nil
	case execvar.LinearRec:
		return DataFromLinearRec(value), nil
	default:
		return VarRec{}, execvar.ErrUnexpectedRecType(rec)
	}
}

func DataFromStructRec(rec execvar.StructRec) VarRec {
	return VarRec{
		ExecID: identityadapter.ConvertToNullString(rec.RootRef.ExecID),
		ExecRN: seqnumadapter.ConvertToNullInt(rec.RootRef.ExecRN),
		CommID: identityadapter.ConvertToNullString(rec.CommID),
		ChnlID: identityadapter.ConvertToNullString(rec.ChnlID),
		ChnlPH: symboladapter.ConvertToNullString(rec.ChnlPH),
		ExprCK: contkeyadapter.ConvertToNullInt(rec.ExprCK),
		ChnlBS: ConvertSideToNullInt(rec.ChnlBS),
	}
}

func DataFromLinearRec(rec execvar.LinearRec) VarRec {
	return VarRec{
		ExecID: identityadapter.ConvertToNullString(rec.RootRef.ExecID),
		ExecRN: seqnumadapter.ConvertToNullInt(rec.RootRef.ExecRN),
		CommID: identityadapter.ConvertToNullString(rec.CommID),
		ChnlID: identityadapter.ConvertToNullString(rec.ChnlID),
		ChnlPH: symboladapter.ConvertToNullString(rec.ChnlPH),
		ExprCK: contkeyadapter.ConvertToNullInt(rec.ExprCK),
		ChnlBS: ConvertSideToNullInt(rec.ChnlBS),
	}
}

func DataFromStructMap(recMap map[symbol.ADT]execvar.StructRec) []VarRec {
	keys := make([]symbol.ADT, 0, len(recMap))
	for key := range recMap {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b symbol.ADT) int {
		return strings.Compare(symbol.ConvertToString(a), symbol.ConvertToString(b))
	})

	dtos := make([]VarRec, 0, len(recMap))
	for _, key := range keys {
		dtos = append(dtos, DataFromStructRec(recMap[key]))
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
		if _, exists := recMap[rec.ChnlPH]; exists {
			return nil, fmt.Errorf("duplicate struct execution variable channel placeholder %q", symbol.ConvertToString(rec.ChnlPH))
		}
		recMap[rec.ChnlPH] = rec
	}
	return recMap, nil
}

func DataFromLinearMap(recMap map[symbol.ADT]execvar.LinearRec) []VarRec {
	keys := make([]symbol.ADT, 0, len(recMap))
	for key := range recMap {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b symbol.ADT) int {
		return strings.Compare(symbol.ConvertToString(a), symbol.ConvertToString(b))
	})

	dtos := make([]VarRec, 0, len(recMap))
	for _, key := range keys {
		dtos = append(dtos, DataFromLinearRec(recMap[key]))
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
		if _, exists := recMap[rec.ChnlPH]; exists {
			return nil, fmt.Errorf("duplicate linear execution variable channel placeholder %q", symbol.ConvertToString(rec.ChnlPH))
		}
		recMap[rec.ChnlPH] = rec
	}
	return recMap, nil
}

func DataToStructRec(dto VarRec) (execvar.StructRec, error) {
	ref, err := dataToRootRef(dto)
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
	return execvar.StructRec{
		RootRef: ref,
		CommID:  commID,
		ChnlID:  chnlID,
		ChnlPH:  chnlPH,
		ChnlBS:  ConvertSideFromNullInt(dto.ChnlBS),
		ExprCK:  contkeyadapter.ConvertFromNullInt(dto.ExprCK),
	}, nil
}

func DataToLinearRec(dto VarRec) (execvar.LinearRec, error) {
	ref, err := dataToRootRef(dto)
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
	return execvar.LinearRec{
		RootRef: ref,
		CommID:  commID,
		ChnlID:  chnlID,
		ChnlPH:  chnlPH,
		ChnlBS:  ConvertSideFromNullInt(dto.ChnlBS),
		ExprCK:  contkeyadapter.ConvertFromNullInt(dto.ExprCK),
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

func dataToRootRef(dto VarRec) (execroot.RootRef, error) {
	execID, err := identityadapter.ConvertFromNullString(dto.ExecID)
	if err != nil {
		return execroot.RootRef{}, err
	}
	return execroot.RootRef{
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
