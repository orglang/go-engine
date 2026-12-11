package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/symbol"
	descrootcore "orglang/go-engine/internal/pool/descroot/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func TestDescSpecValidate(t *testing.T) {
	require.NoError(t, (descrootcore.DescSpec{}).Validate())

	require.Error(t, (descrootcore.DescSpec{Imports: []descimp.VarSpec{}}).Validate())
	require.Error(t, (descrootcore.DescSpec{Def: &descrootcore.descrootcore.DefSpec{Types: []descrootcore.descrootcore.TypeSpec{}}}).Validate())
	require.Error(t, (descrootcore.DescSpec{Imports: []descimp.VarSpec{
		{DescNS: uniqNamespace("org.test.shared"), AliasName: symbol.New("shared")},
		{DescNS: uniqNamespace("org.test.other"), AliasName: symbol.New("shared")},
	}}}).Validate())

	spec := descrootcore.DescSpec{Def: &descrootcore.DefSpec{
		Types: []descrootcore.TypeSpec{{Decl: &typesig.SigSpec{TypeName: symbol.New("same")}}},
		Terms: []descrootcore.descrootcore.TermSpec{{Def: &descterm.descrootcore.DefSpec{TermName: symbol.New("same"), TermExpr: descterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}}},
	}}
	require.Error(t, spec.Validate())
}

func uniqNamespace(value string) uniqsym.ADT {
	ns, err := uniqsym.ConvertFromString(value)
	if err != nil { panic(err) }
	return ns
}
