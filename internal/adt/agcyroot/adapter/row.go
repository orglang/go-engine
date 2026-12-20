package adapter

import (
	"fmt"

	agcyroot "orglang/go-engine/internal/adt/agcyroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
)

type rootRow struct {
	AgcyID string `db:"agcy_id"`
	AgcyRN int64  `db:"agcy_rn"`
	AgcySN string `db:"agcy_sn"`
}

func (row rootRow) ToRec() (agcyroot.RootRec, error) {
	id, err := identity.ConvertFromString(row.AgcyID)
	if err != nil {
		return agcyroot.RootRec{}, fmt.Errorf("invalid stored Agency identity: %w", err)
	}
	name, err := symbol.ConvertFromString(row.AgcySN)
	if err != nil {
		return agcyroot.RootRec{}, fmt.Errorf("invalid stored Agency symbolic name: %w", err)
	}
	return agcyroot.RootRec{
		AgcyPtr: agcyroot.RootPtr{AgcyID: id, AgcyRN: seqnum.ADT(row.AgcyRN)},
		AgcySN:  name,
	}, nil
}
