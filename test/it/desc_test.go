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
	"orglang/go-engine/internal/adt/typevar"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	dbadapter "orglang/go-engine/internal/lib/db/adapter"
	"orglang/go-engine/internal/lib/tx"
	pooldescroot "orglang/go-engine/internal/pool/descroot/adapter"
	pooldescimp "orglang/go-engine/internal/pool/descimp/adapter"
	pooldesctypeadapter "orglang/go-engine/internal/pool/desctype/adapter"
	pooldesctermadapter "orglang/go-engine/internal/pool/descterm/adapter"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesc "orglang/go-engine/internal/pool/desc/core"
	procdescroot "orglang/go-engine/internal/proc/descroot/adapter"
	procdescimp "orglang/go-engine/internal/proc/descimp/adapter"
	procdesctypeadapter "orglang/go-engine/internal/proc/desctype/adapter"
	procdesctermadapter "orglang/go-engine/internal/proc/descterm/adapter"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesc "orglang/go-engine/internal/proc/desc/core"
)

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

	procTypes := procdesctypeadapter.NewrepoPgx(logger)
	procTerms := procdesctermadapter.NewRepoPgx(logger)
	procImports := procdescimp.NewDaoPgx(logger)
	procAPI := procdesc.NewService(procdesc.ServiceDeps{
		RootRepo: procdescroot.NewDaoPgx(logger), ImportRepo: procImports,
		TypeRepo: procTypes, TypeDecRepo: procTypes, TypeSigRepo: procTypes, TypeDefRepo: procTypes, TypeExprRepo: procTypes,
		TermRepo: procTerms, TermDecRepo: procTerms, TermSigRepo: procTerms, TermDefRepo: procTerms, TermExprRepo: procTerms,
		Transactor: transactor,
	})
	procNS, err := uniqsym.ConvertFromString("org.test.proc_aggregate")
	require.NoError(t, err)
	procSpec := procAggregateSpec()
	procPtr, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procNS}, procSpec)
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(procPtr.DescRN))
	procNoop, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procNS, DescRN: procPtr.DescRN}, procSpec)
	require.NoError(t, err)
	require.Equal(t, procPtr, procNoop)
	var procTypeBefore procdesctype.TypeRec
	var procTermBefore procdescterm.TermRec
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		procTypeBefore, readErr = procTypes.GetTypeByQN(ctx, conn, descroot.TypeQN(procNS, symbol.New("T")))
		if readErr != nil { return readErr }
		procTermBefore, readErr = procTerms.GetTermByQN(ctx, conn, procNS.New(symbol.New("run")))
		return readErr
	})
	require.NoError(t, err)
	procRenamedNS, err := uniqsym.ConvertFromString("org.test.proc_aggregate_renamed")
	require.NoError(t, err)
	procRenamed, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procNS, DescRN: procPtr.DescRN}, procdesc.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: procRenamedNS},
	})
	require.NoError(t, err)
	require.Equal(t, procPtr.DescID, procRenamed.DescID)
	require.Equal(t, procPtr.DescRN.Next(), procRenamed.DescRN)
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		var typeAfter procdesctype.TypeRec
		var termAfter procdescterm.TermRec
		typeAfter, readErr = procTypes.GetTypeByQN(ctx, conn, descroot.TypeQN(procRenamedNS, symbol.New("T")))
		if readErr != nil { return readErr }
		termAfter, readErr = procTerms.GetTermByQN(ctx, conn, procRenamedNS.New(symbol.New("run")))
		if readErr != nil { return readErr }
		require.Equal(t, procTypeBefore.TypeID, typeAfter.TypeID)
		require.Equal(t, procTermBefore.TermID, termAfter.TermID)
		return nil
	})
	require.NoError(t, err)
	procUpdatedSpec := procAggregateUpdatedSpec()
	procUpdated, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procRenamedNS, DescRN: procRenamed.DescRN}, procUpdatedSpec)
	require.NoError(t, err)
	require.Equal(t, procRenamed.DescID, procUpdated.DescID)
	require.Equal(t, procRenamed.DescRN.Next(), procUpdated.DescRN)
	procUpdatedNoop, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procRenamedNS, DescRN: procUpdated.DescRN}, procUpdatedSpec)
	require.NoError(t, err)
	require.Equal(t, procUpdated, procUpdatedNoop)
	procImporterNS, err := uniqsym.ConvertFromString("org.test.proc_aggregate_importer")
	require.NoError(t, err)
	procImporter, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procImporterNS}, procdesc.DescSpec{
		Decl: &descroot.DeclSpec{Imports: []descimp.VarSpec{{DescNS: procRenamedNS, AliasName: symbol.New("shared")}}},
		Def: &procdesc.DefSpec{Terms: []procdesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("use"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")).Qualify(symbol.New("shared")), ChnlPH: symbol.New("x")}},
		}}},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(procImporter.DescRN))
	procFinalNS, err := uniqsym.ConvertFromString("org.test.proc_aggregate_final")
	require.NoError(t, err)
	procFinal, err := procAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: procRenamedNS, DescRN: procUpdated.DescRN}, procdesc.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: procFinalNS},
	})
	require.NoError(t, err)
	var procImportee descroot.RootRec
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		procImportee, readErr = procImports.GetImporteeRootRecByAliasQN(ctx, conn, procImporterNS.New(symbol.New("shared")))
		return readErr
	})
	require.NoError(t, err)
	require.Equal(t, procFinal.DescID, procImportee.RootPtr.DescID)
	require.True(t, procFinalNS.Equal(procImportee.DescNS))

	poolTypes := pooldesctypeadapter.NewrepoPgx(logger)
	poolTerms := pooldesctermadapter.NewRepoPgx(logger)
	poolImports := pooldescimp.NewDaoPgx(logger)
	poolAPI := pooldesc.NewService(pooldesc.ServiceDeps{
		RootRepo: pooldescroot.NewDaoPgx(logger), ImportRepo: poolImports,
		TypeRepo: poolTypes, TypeDecRepo: poolTypes, TypeSigRepo: poolTypes, TypeDefRepo: poolTypes, TypeExprRepo: poolTypes,
		TermRepo: poolTerms, TermDecRepo: poolTerms, TermSigRepo: poolTerms, TermDefRepo: poolTerms, TermExprRepo: poolTerms,
		Transactor: transactor,
	})
	poolNS, err := uniqsym.ConvertFromString("org.test.pool_aggregate")
	require.NoError(t, err)
	poolSpec := poolAggregateSpec()
	poolPtr, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolNS}, poolSpec)
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(poolPtr.DescRN))
	poolNoop, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolNS, DescRN: poolPtr.DescRN}, poolSpec)
	require.NoError(t, err)
	require.Equal(t, poolPtr, poolNoop)
	var poolTypeBefore pooldesctype.TypeRec
	var poolTermBefore pooldescterm.TermRec
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		poolTypeBefore, readErr = poolTypes.GetTypeByQN(ctx, conn, descroot.TypeQN(poolNS, symbol.New("T")))
		if readErr != nil { return readErr }
		poolTermBefore, readErr = poolTerms.GetTermByQN(ctx, conn, poolNS.New(symbol.New("run")))
		return readErr
	})
	require.NoError(t, err)
	poolRenamedNS, err := uniqsym.ConvertFromString("org.test.pool_aggregate_renamed")
	require.NoError(t, err)
	poolRenamed, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolNS, DescRN: poolPtr.DescRN}, pooldesc.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: poolRenamedNS},
	})
	require.NoError(t, err)
	require.Equal(t, poolPtr.DescID, poolRenamed.DescID)
	require.Equal(t, poolPtr.DescRN.Next(), poolRenamed.DescRN)
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		var typeAfter pooldesctype.TypeRec
		var termAfter pooldescterm.TermRec
		typeAfter, readErr = poolTypes.GetTypeByQN(ctx, conn, descroot.TypeQN(poolRenamedNS, symbol.New("T")))
		if readErr != nil { return readErr }
		termAfter, readErr = poolTerms.GetTermByQN(ctx, conn, poolRenamedNS.New(symbol.New("run")))
		if readErr != nil { return readErr }
		require.Equal(t, poolTypeBefore.TypeID, typeAfter.TypeID)
		require.Equal(t, poolTermBefore.TermID, termAfter.TermID)
		return nil
	})
	require.NoError(t, err)
	poolUpdatedSpec := poolAggregateUpdatedSpec()
	poolUpdated, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolRenamedNS, DescRN: poolRenamed.DescRN}, poolUpdatedSpec)
	require.NoError(t, err)
	require.Equal(t, poolRenamed.DescID, poolUpdated.DescID)
	require.Equal(t, poolRenamed.DescRN.Next(), poolUpdated.DescRN)
	poolUpdatedNoop, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolRenamedNS, DescRN: poolUpdated.DescRN}, poolUpdatedSpec)
	require.NoError(t, err)
	require.Equal(t, poolUpdated, poolUpdatedNoop)
	poolImporterNS, err := uniqsym.ConvertFromString("org.test.pool_aggregate_importer")
	require.NoError(t, err)
	poolImporter, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolImporterNS}, pooldesc.DescSpec{
		Imports: []descimp.VarSpec{{DescNS: poolRenamedNS, AliasName: symbol.New("shared")}},
		Def: &pooldesc.DefSpec{Terms: []pooldesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("use"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")).Qualify(symbol.New("shared")), ChnlPH: symbol.New("x")}},
		}}},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(poolImporter.DescRN))
	poolFinalNS, err := uniqsym.ConvertFromString("org.test.pool_aggregate_final")
	require.NoError(t, err)
	poolFinal, err := poolAPI.EditDesc(t.Context(), descroot.RootRef{DescNS: poolRenamedNS, DescRN: poolUpdated.DescRN}, pooldesc.DescSpec{
		Decl: &descroot.DeclSpec{DescNS: poolFinalNS},
	})
	require.NoError(t, err)
	var poolImportee descroot.RootRec
	err = transactor.ImplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		poolImportee, readErr = poolImports.GetImporteeRootRecByAliasQN(ctx, conn, poolImporterNS.New(symbol.New("shared")))
		return readErr
	})
	require.NoError(t, err)
	require.Equal(t, poolFinal.DescID, poolImportee.RootPtr.DescID)
	require.True(t, poolFinalNS.Equal(poolImportee.DescNS))
}

func procAggregateSpec() procdesc.DescSpec {
	return procdesc.DescSpec{Def: &procdesc.DefSpec{
		Types: []procdesc.TypeSpec{
			{Decl: &typesig.SigSpec{TypeName: symbol.New("T")}, Def: &procdesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: procdesctype.OneSpec{}}},
			{Decl: &typesig.SigSpec{TypeName: symbol.New("DeclaredOnly")}},
			{Def: &procdesctype.DefSpec{TypeName: symbol.New("DefinedOnly"), TypeExpr: procdesctype.OneSpec{}}},
		},
		Terms: []procdesc.TermSpec{
			{Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}, Def: &procdescterm.DefSpec{TermName: symbol.New("run"), TermExpr: procdescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}}},
			{Decl: &termsig.SigSpec{TermName: symbol.New("TermDeclarationOnly"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}},
			{Def: &procdescterm.DefSpec{TermName: symbol.New("DefinitionOnly"), TermExpr: procdescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}}},
		},
	}}
}

func poolAggregateSpec() pooldesc.DescSpec {
	return pooldesc.DescSpec{Def: &pooldesc.DefSpec{
		Types: []pooldesc.TypeSpec{
			{Decl: &typesig.SigSpec{TypeName: symbol.New("T")}, Def: &pooldesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: pooldesctype.OneSpec{}}},
			{Decl: &typesig.SigSpec{TypeName: symbol.New("DeclaredOnly")}},
			{Def: &pooldesctype.DefSpec{TypeName: symbol.New("DefinedOnly"), TypeExpr: pooldesctype.OneSpec{}}},
		},
		Terms: []pooldesc.TermSpec{
			{Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}, Def: &pooldescterm.DefSpec{TermName: symbol.New("run"), TermExpr: pooldescterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}},
			{Decl: &termsig.SigSpec{TermName: symbol.New("DeclarationOnly"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}}},
			{Def: &pooldescterm.DefSpec{TermName: symbol.New("DefinitionOnly"), TermExpr: pooldescterm.ExprReleaseSpec{CommChnlPH: symbol.New("x")}}},
		},
	}}
}

func procAggregateUpdatedSpec() procdesc.DescSpec {
	return procdesc.DescSpec{Def: &procdesc.DefSpec{
		Types: []procdesc.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T"), Vars: []typevar.VarSpec{{Name: symbol.New("A")}}},
			Def: &procdesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: procdesctype.DownSpec{Cont: procdesctype.OneSpec{}}},
		}},
		Terms: []procdesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("y")}},
			Def: &procdescterm.DefSpec{TermName: symbol.New("run"), TermExpr: procdescterm.ExprDetachSpec{CommChnlPH: symbol.New("y")}},
		}},
	}}
}

func poolAggregateUpdatedSpec() pooldesc.DescSpec {
	return pooldesc.DescSpec{Def: &pooldesc.DefSpec{
		Types: []pooldesc.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T"), Vars: []typevar.VarSpec{{Name: symbol.New("A")}}},
			Def: &pooldesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: pooldesctype.DownSpec{ContExpr: pooldesctype.OneSpec{}}},
		}},
		Terms: []pooldesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("y")}},
			Def: &pooldescterm.DefSpec{TermName: symbol.New("run"), TermExpr: pooldescterm.ExprDetachSpec{CommChnlPH: symbol.New("y")}},
		}},
	}}
}
