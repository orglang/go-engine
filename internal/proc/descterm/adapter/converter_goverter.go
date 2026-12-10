package adapter

import (
	"database/sql"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

// goverter:variables
// goverter:output:format assign-variable
// goverter:extend orglang/go-engine/internal/adt/identity/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/seqnum/core:Convert.*
// goverter:extend orglang/go-engine/internal/adt/uniqsym:Convert.*
// goverter:extend orglang/go-engine/internal/adt/symbol:Convert.*
// goverter:extend OgenTermVarToCore
var (
	// goverter:map . TermPtr | dataToDecTermPtr
	// goverter:map SigCK | dataToContKey
	DataToDecRec func(decRow) (descterm.DecRec, error)

	// goverter:map . TermPtr | dataToDefTermPtr
	// goverter:map ExprCK | dataToContKey
	DataToDefRec func(defRow) (descterm.DefRec, error)

	// goverter:map . TermPtr | dataToTermTermPtr
	// goverter:map SigCK | dataToOptionContKey
	// goverter:map ExprCK | dataToOptionContKey
	DataToTermRec func(termRow) (descterm.TermRec, error)

	OgenProcTermSigToCore func(ogenapi.ProcCreateTermDeclarationRequest) (termsig.SigSpec, error)
)

func dataToDecTermPtr(row decRow) (descterm.TermPtr, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	return descterm.TermPtr{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
		TermID:  termID,
	}, nil
}

func dataToDefTermPtr(row defRow) (descterm.TermPtr, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	return descterm.TermPtr{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
		TermID:  termID,
	}, nil
}

func dataToTermTermPtr(row termRow) (descterm.TermPtr, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermPtr{}, err
	}
	return descterm.TermPtr{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
		TermID:  termID,
	}, nil
}

func dataToContKey(value sql.NullInt64) contkey.ADT {
	key, _ := contkey.ConvertFromInt(value.Int64)
	return key
}

func dataToOptionContKey(value sql.NullInt64) option.ADT[contkey.ADT] {
	if !value.Valid {
		return option.None[contkey.ADT]()
	}
	key, _ := contkey.ConvertFromInt(value.Int64)
	return option.Some(key)
}
