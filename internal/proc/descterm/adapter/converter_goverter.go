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
	// goverter:map . TermRef | dataToDecTermRef
	// goverter:map SigCK | dataToContKey
	DataToDecRec func(decRow) (descterm.DecRec, error)

	// goverter:map . TermRef | dataToDefTermRef
	// goverter:map ExprCK | dataToContKey
	DataToDefRec func(defRow) (descterm.DefRec, error)

	// goverter:map . TermRef | dataToTermTermRef
	// goverter:map SigCK | dataToOptionContKey
	// goverter:map ExprCK | dataToOptionContKey
	DataToTermRec func(termRow) (descterm.TermRec, error)

	OgenProcTermSigToCore func(ogenapi.ProcCreateTermDeclarationRequest) (termsig.SigSpec, error)
)

func dataToDecTermRef(row decRow) (descterm.TermRef, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	return descterm.TermRef{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
		TermID:  termID,
	}, nil
}

func dataToDefTermRef(row defRow) (descterm.TermRef, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	return descterm.TermRef{
		RootPtr: descroot.RootPtr{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
		TermID:  termID,
	}, nil
}

func dataToTermTermRef(row termRow) (descterm.TermRef, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermRef{}, err
	}
	return descterm.TermRef{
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
