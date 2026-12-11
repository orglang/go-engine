package it

import (
	"context"
	"log/slog"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/adt/descroot"
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/typevar"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	dbadapter "orglang/go-engine/internal/lib/db/adapter"
	procdescrootcore "orglang/go-engine/internal/proc/descroot/core"
	procdescimpa "orglang/go-engine/internal/proc/descimp/adapter"
	procdescroota "orglang/go-engine/internal/proc/descroot/adapter"
	procdesctypea "orglang/go-engine/internal/proc/desctype/adapter"
	procdesctermadapter "orglang/go-engine/internal/proc/descterm/adapter"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	pooldescrootcore "orglang/go-engine/internal/pool/descroot/core"
	pooldescimpa "orglang/go-engine/internal/pool/descimp/adapter"
	pooldescroota "orglang/go-engine/internal/pool/descroot/adapter"
	pooldesctypea "orglang/go-engine/internal/pool/desctype/adapter"
	pooldesctermadapter "orglang/go-engine/internal/pool/descterm/adapter"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
)

// TestEditDescriptionAggregate exercises the public core APIs against PostgreSQL.
// The Description edit API is not exposed by the HTTP handler yet, so newTestHarness
// cannot exercise this boundary without testing the handler's unimplemented fallback.
func TestEditDescriptionAggregate(t *testing.T) {
	t.Parallel()

	database := "it_" + xid.New().String()
	require.NoError(t, suite.createDatabase(t.Context(), database))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		require.NoError(t, suite.dropDatabase(ctx, database))
	})

	pool, err := openPool(t.Context(), suite.databaseURL(database))
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	transactor := dbadapter.NewTransactorPgx(pool)
	logger := slog.Default()

	procTypes := procdesctypea.NewrepoPgx(logger)
	procTerms := procdesctermadapter.NewRepoPgx(logger)
	procAPI := procdescrootcore.NewService(procdescrootcore.ServiceDeps{
		RootRepo: procdescroota.NewDaoPgx(logger),
		ImportRepo: procdescimpa.NewDaoPgx(logger),
		TypeRepo: procTypes, TypeDecRepo: procTypes, TypeSigRepo: procTypes, TypeDefRepo: procTypes, TypeExprRepo: procTypes,
		TermRepo: procTerms, TermDecRepo: procTerms, TermSigRepo: procTerms, TermDefRepo: procTerms, TermExprRepo: procTerms,
		Transactor: transactor,
	})
	poolTypes := pooldesctypea.NewrepoPgx(logger)
	poolTerms := pooldesctermadapter.NewRepoPgx(logger)
	poolAPI := pooldescrootcore.NewService(pooldescrootcore.ServiceDeps{
		RootRepo: pooldescroota.NewDaoPgx(logger),
		ImportRepo: pooldescimpa.NewDaoPgx(logger),
		TypeRepo: poolTypes, TypeDecRepo: poolTypes, TypeSigRepo: poolTypes, TypeDefRepo: poolTypes, TypeExprRepo: poolTypes,
		TermRepo: poolTerms, TermDecRepo: poolTerms, TermSigRepo: poolTerms, TermDefRepo: poolTerms, TermExprRepo: poolTerms,
		Transactor: transactor,
	})

	testProcDescriptionAggregate(t, procAPI)
	testPoolDescriptionAggregate(t, poolAPI)

	exerciseDescriptionImports(t, func(ref descroot.RootRef, imports []descimp.VarSpec) (descroot.RootPtr, error) {
		return procAPI.EditDesc(t.Context(), ref, procdescrootcore.DescSpec{Imports: imports})
	})
	exerciseDescriptionImports(t, func(ref descroot.RootRef, imports []descimp.VarSpec) (descroot.RootPtr, error) {
		return poolAPI.EditDesc(t.Context(), ref, pooldescrootcore.DescSpec{Imports: imports})
	})
}

func testProcDescriptionAggregate(t *testing.T, api procdescrootcore.API) {
	t.Helper()

	ns, err := uniqsym.ConvertFromString("org.test.proc_aggregate_" + xid.New().String())
	require.NoError(t, err)
	ref := descroot.RootRef{DescNS: ns}

	created, err := api.EditDesc(t.Context(), ref, procAggregateSpec())
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(created.DescRN))

	unchanged, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: ns, DescRN: created.DescRN}, procAggregateSpec())
	require.NoError(t, err)
	require.Equal(t, created, unchanged)

	renamedNS, err := uniqsym.ConvertFromString("org.test.proc_aggregate_renamed_" + xid.New().String())
	require.NoError(t, err)
	renamed, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: ns, DescRN: created.DescRN}, procdescrootcore.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: renamedNS},
	})
	require.NoError(t, err)
	require.Equal(t, created.DescID, renamed.DescID)
	require.Equal(t, created.DescRN.Next(), renamed.DescRN)

	updatedSpec := procAggregateUpdatedSpec()
	updated, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: renamedNS, DescRN: renamed.DescRN}, updatedSpec)
	require.NoError(t, err)
	require.Equal(t, renamed.DescID, updated.DescID)
	require.Equal(t, renamed.DescRN.Next(), updated.DescRN)

	unchanged, err = api.EditDesc(t.Context(), descroot.RootRef{DescNS: renamedNS, DescRN: updated.DescRN}, updatedSpec)
	require.NoError(t, err)
	require.Equal(t, updated, unchanged)

	// A new importer can resolve the Type after the aggregate namespace changes.
	importerNS, err := uniqsym.ConvertFromString("org.test.proc_importer_" + xid.New().String())
	require.NoError(t, err)
	_, err = api.EditDesc(t.Context(), descroot.RootRef{DescNS: importerNS}, procdescrootcore.DescSpec{
		Imports: []descimp.VarSpec{{DescNS: renamedNS, AliasName: symbol.New("shared")}},
		Def: &procdescrootcore.DefSpec{Terms: []procdescrootcore.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("use"), LiabVar: termvar.VarSpec{
				TypeQN: qualsym.New(symbol.New("T")).Qualify(symbol.New("shared")),
				ChnlPH: symbol.New("x"),
			}},
		}}},
	})
	require.NoError(t, err)
}

func testPoolDescriptionAggregate(t *testing.T, api pooldescrootcore.API) {
	t.Helper()

	ns, err := uniqsym.ConvertFromString("org.test.pool_aggregate_" + xid.New().String())
	require.NoError(t, err)
	ref := descroot.RootRef{DescNS: ns}

	created, err := api.EditDesc(t.Context(), ref, poolAggregateSpec())
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(created.DescRN))

	unchanged, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: ns, DescRN: created.DescRN}, poolAggregateSpec())
	require.NoError(t, err)
	require.Equal(t, created, unchanged)

	renamedNS, err := uniqsym.ConvertFromString("org.test.pool_aggregate_renamed_" + xid.New().String())
	require.NoError(t, err)
	renamed, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: ns, DescRN: created.DescRN}, pooldescrootcore.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: renamedNS},
	})
	require.NoError(t, err)
	require.Equal(t, created.DescID, renamed.DescID)
	require.Equal(t, created.DescRN.Next(), renamed.DescRN)

	updatedSpec := poolAggregateUpdatedSpec()
	updated, err := api.EditDesc(t.Context(), descroot.RootRef{DescNS: renamedNS, DescRN: renamed.DescRN}, updatedSpec)
	require.NoError(t, err)
	require.Equal(t, renamed.DescID, updated.DescID)
	require.Equal(t, renamed.DescRN.Next(), updated.DescRN)

	unchanged, err = api.EditDesc(t.Context(), descroot.RootRef{DescNS: renamedNS, DescRN: updated.DescRN}, updatedSpec)
	require.NoError(t, err)
	require.Equal(t, updated, unchanged)

	// A new importer can resolve the Type after the aggregate namespace changes.
	importerNS, err := uniqsym.ConvertFromString("org.test.pool_importer_" + xid.New().String())
	require.NoError(t, err)
	_, err = api.EditDesc(t.Context(), descroot.RootRef{DescNS: importerNS}, pooldescrootcore.DescSpec{
		Imports: []descimp.VarSpec{{DescNS: renamedNS, AliasName: symbol.New("shared")}},
		Def: &pooldescrootcore.DefSpec{Terms: []pooldescrootcore.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("use"), LiabVar: termvar.VarSpec{
				TypeQN: qualsym.New(symbol.New("T")).Qualify(symbol.New("shared")),
				ChnlPH: symbol.New("x"),
			}},
		}}},
	})
	require.NoError(t, err)
}

func procAggregateSpec() procdescrootcore.DescSpec {
	return procdescrootcore.DescSpec{Def: &procdescrootcore.DefSpec{
		Types: []procdescrootcore.TypeSpec{
			{Decl: &typesig.SigSpec{TypeName: symbol.New("T")}, Def: &procdesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: procdesctype.OneSpec{}}},
			{Decl: &typesig.SigSpec{TypeName: symbol.New("DeclaredOnly")}},
			{Def: &procdesctype.DefSpec{TypeName: symbol.New("DefinedOnly"), TypeExpr: procdesctype.OneSpec{}}},
		},
		Terms: []procdescrootcore.TermSpec{
			{Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}, Def: &procdescterm.DefSpec{TermName: symbol.New("run"), TermExpr: procdescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}}},
			{Decl: &termsig.SigSpec{TermName: symbol.New("TermDeclarationOnly"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}},
			{Def: &procdescterm.DefSpec{TermName: symbol.New("DefinitionOnly"), TermExpr: procdescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}}},
		},
	}}
}

func poolAggregateSpec() pooldescrootcore.DescSpec {
	return pooldescrootcore.DescSpec{Def: &pooldescrootcore.DefSpec{
		Types: []pooldescrootcore.TypeSpec{
			{Decl: &typesig.SigSpec{TypeName: symbol.New("T")}, Def: &pooldesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: pooldesctype.OneSpec{}}},
			{Decl: &typesig.SigSpec{TypeName: symbol.New("DeclaredOnly")}},
			{Def: &pooldesctype.DefSpec{TypeName: symbol.New("DefinedOnly"), TypeExpr: pooldesctype.OneSpec{}}},
		},
		Terms: []pooldescrootcore.TermSpec{
			{Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}, Def: &pooldescterm.DefSpec{TermName: symbol.New("run"), TermExpr: pooldescterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}},
			{Decl: &termsig.SigSpec{TermName: symbol.New("DeclarationOnly"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}},
			{Def: &pooldescterm.DefSpec{TermName: symbol.New("DefinitionOnly"), TermExpr: pooldescterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}},
		},
	}}
}

func procAggregateUpdatedSpec() procdescrootcore.DescSpec {
	return procdescrootcore.DescSpec{Def: &procdescrootcore.DefSpec{
		Types: []procdescrootcore.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T"), Vars: []typevar.VarSpec{{Name: symbol.New("A")}}},
			Def: &procdesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: procdesctype.DownSpec{Cont: procdesctype.OneSpec{}}},
		}},
		Terms: []procdescrootcore.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("y")}},
			Def: &procdescterm.DefSpec{TermName: symbol.New("run"), TermExpr: procdescterm.ExprDetachSpec{CommChnlPH: symbol.New("y")}},
		}},
	}}
}

func poolAggregateUpdatedSpec() pooldescrootcore.DescSpec {
	return pooldescrootcore.DescSpec{Def: &pooldescrootcore.DefSpec{
		Types: []pooldescrootcore.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T"), Vars: []typevar.VarSpec{{Name: symbol.New("A")}}},
			Def: &pooldesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: pooldesctype.DownSpec{ContExpr: pooldesctype.OneSpec{}}},
		}},
		Terms: []pooldescrootcore.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("y")}},
			Def: &pooldescterm.DefSpec{TermName: symbol.New("run"), TermExpr: pooldescterm.ExprDetachSpec{CommChnlPH: symbol.New("y")}},
		}},
	}}
}

func exerciseDescriptionImports(
	t *testing.T,
	edit func(descroot.RootRef, []descimp.VarSpec) (descroot.RootPtr, error),
) {
	t.Helper()

	sourceNS, err := uniqsym.ConvertFromString("org.test." + xid.New().String())
	require.NoError(t, err)
	otherSourceNS, err := uniqsym.ConvertFromString("org.test." + xid.New().String())
	require.NoError(t, err)
	importerNS, err := uniqsym.ConvertFromString("org.test." + xid.New().String())
	require.NoError(t, err)

	_, err = edit(descroot.RootRef{DescNS: sourceNS}, nil)
	require.NoError(t, err)
	_, err = edit(descroot.RootRef{DescNS: otherSourceNS}, nil)
	require.NoError(t, err)
	importer, err := edit(descroot.RootRef{DescNS: importerNS}, nil)
	require.NoError(t, err)

	importSpec := []descimp.VarSpec{{DescNS: sourceNS, AliasName: symbol.New("shared")}}
	importerRef := descroot.RootRef{DescNS: importerNS, DescRN: importer.DescRN}
	importer, err = edit(importerRef, importSpec)
	require.NoError(t, err)
	require.Equal(t, importerRef.DescRN.Next(), importer.DescRN)

	// Reapplying the same import does not create a new Description revision.
	importerRef.DescRN = importer.DescRN
	unchanged, err := edit(importerRef, importSpec)
	require.NoError(t, err)
	require.Equal(t, importer.DescRN, unchanged.DescRN)

	// Replacing the import target changes the aggregate revision.
	replacement := []descimp.VarSpec{{DescNS: otherSourceNS, AliasName: symbol.New("shared")}}
	importerRef.DescRN = unchanged.DescRN
	updated, err := edit(importerRef, replacement)
	require.NoError(t, err)
	require.Equal(t, unchanged.DescRN.Next(), updated.DescRN)

	// A missing import target is reported without advancing the aggregate revision.
	missingNS, err := uniqsym.ConvertFromString("org.test.missing." + xid.New().String())
	require.NoError(t, err)
	importerRef.DescRN = updated.DescRN
	_, err = edit(importerRef, []descimp.VarSpec{{DescNS: missingNS, AliasName: symbol.New("missing")}})
	require.Error(t, err)

	unchanged, err = edit(importerRef, replacement)
	require.NoError(t, err)
	require.Equal(t, updated.DescRN, unchanged.DescRN)
}
