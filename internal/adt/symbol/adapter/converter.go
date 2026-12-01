package adapter

import (
	"database/sql"

	"orglang/go-engine/internal/adt/symbol"
)

func ConvertFromNullString(str sql.NullString) (symbol.ADT, error) {
	if !str.Valid {
		return symbol.Zero, nil
	}
	return symbol.ConvertFromString(str.String)
}

func ConvertToNullString(adt symbol.ADT) sql.NullString {
	if adt == symbol.Zero {
		return sql.NullString{}
	}
	return sql.NullString{String: symbol.ConvertToString(adt), Valid: true}
}
