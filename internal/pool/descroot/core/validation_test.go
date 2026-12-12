package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func TestDescSpecValidate(t *testing.T) {
	require.NoError(t, (DescSpec{}).Validate())

	require.Error(t, (DescSpec{Decl: &descroot.DeclSpec{ImpVars: []descimp.VarSpec{}}}).Validate())
	require.Error(t, (DescSpec{Def: &DefSpec{Types: []TypeSpec{}}}).Validate())
	require.Error(t, (DescSpec{Decl: &descroot.DeclSpec{ImpVars: []descimp.VarSpec{
		{DescNS: uniqNamespace("org.test.shared"), AliasName: symbol.New("shared")},
		{DescNS: uniqNamespace("org.test.other"), AliasName: symbol.New("shared")},
	}}}).Validate())

	spec := DescSpec{Def: &DefSpec{
		Types: []TypeSpec{{Decl: &typesig.SigSpec{TypeName: symbol.New("same")}}},
		Terms: []TermSpec{{Def: &descterm.DefSpec{TermName: symbol.New("same"), TermExpr: descterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}}},
	}}
	require.Error(t, spec.Validate())
}

func uniqNamespace(value string) uniqsym.ADT {
	ns, err := uniqsym.ConvertFromString(value)
	if err != nil {
		panic(err)
	}
	return ns
}
