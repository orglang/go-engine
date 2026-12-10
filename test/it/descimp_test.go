package it

import (
	"context"
	"log/slog"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	dbadapter "orglang/go-engine/internal/lib/db/adapter"
	"orglang/go-engine/internal/lib/tx"
	pooldescimp "orglang/go-engine/internal/pool/descimp/adapter"
	pooldescroot "orglang/go-engine/internal/pool/descroot/adapter"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescimp "orglang/go-engine/internal/proc/descimp/adapter"
	procdescroot "orglang/go-engine/internal/proc/descroot/adapter"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
)

func TestDescriptionImports(t *testing.T) {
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
	descNS, err := uniqsym.ConvertFromString("org.test.shared")
	require.NoError(t, err)
	procImporterNS, err := uniqsym.ConvertFromString("org.test.proc_importer")
	require.NoError(t, err)
	poolImporterNS, err := uniqsym.ConvertFromString("org.test.pool_importer")
	require.NoError(t, err)

	procRootRepo := procdescroot.NewDaoPgx(slog.Default())
	procDescAPI := procdesctype.NewService(nil, nil, nil, nil, nil, procRootRepo, transactor)
	procSourceRef, err := procDescAPI.CreateDescription(t.Context(), descNS)
	require.NoError(t, err)
	procImporterPtr, err := procDescAPI.CreateDescription(t.Context(), procImporterNS)
	require.NoError(t, err)

	// A Description namespace is unique within its context.
	_, err = procDescAPI.CreateDescription(t.Context(), descNS)
	require.Error(t, err)

	procImportRepo := procdescimp.NewDaoPgx(slog.Default())
	procImportAPI := descimp.NewService(procRootRepo)
	procImport := createAndCheckDescriptionImport(
		t, transactor, procRootRepo, procImportRepo, procImportAPI,
		procImporterNS, descNS, "shared",
	)
	require.Equal(t, procSourceRef.DescID, procImport.ImporteePtr.DescID)
	require.Equal(t, seqnum.One, procImport.ImporteePtr.DescRN)
	require.True(t, procImport.DescNS.Equal(descNS))
	// Live imports resolve the current revision instead of pinning the revision at creation.
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		return procRootRepo.TouchPtr(ctx, conn, procSourceRef)
	})
	require.NoError(t, err)
	var liveProcImportee descroot.RootRec
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		liveProcImportee, readErr = procImportRepo.GetImporteeRootRecByAliasQN(ctx, conn, procImport.AliasQN)
		return readErr
	})
	require.NoError(t, err)
	require.Equal(t, procSourceRef.DescRN.Next(), liveProcImportee.RootPtr.DescRN)
	require.Equal(t, procImporterPtr.DescID, procImport.ImporterPtr.DescID)

	// Multiple aliases may refer to the same source Description.
	secondProcImport := createAndCheckDescriptionImport(
		t, transactor, procRootRepo, procImportRepo, procImportAPI,
		procImporterNS, descNS, "shared_again",
	)
	require.NotEqual(t, procImport.ImportID, secondProcImport.ImportID)
	require.Equal(t, procImport.ImporteePtr, secondProcImport.ImporteePtr)

	var procVars []descimp.VarRec
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		procVars, readErr = procImportRepo.GetVarRecsByImporter(ctx, conn, procImporterPtr)
		return readErr
	})
	require.NoError(t, err)
	require.Len(t, procVars, 2)
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		return procImportRepo.ReplaceVarRecs(ctx, conn, procImporterPtr, []descimp.VarRec{procImport})
	})
	require.NoError(t, err)
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		procVars, readErr = procImportRepo.GetVarRecsByImporter(ctx, conn, procImporterPtr)
		return readErr
	})
	require.NoError(t, err)
	require.Len(t, procVars, 1)

	poolRootRepo := pooldescroot.NewDaoPgx(slog.Default())
	poolDescAPI := pooldesctype.NewService(nil, nil, nil, nil, nil, poolRootRepo, transactor)
	poolSourceRef, err := poolDescAPI.CreateDesc(t.Context(), descNS)
	require.NoError(t, err)
	poolImporterPtr, err := poolDescAPI.CreateDesc(t.Context(), poolImporterNS)
	require.NoError(t, err)

	// The same namespace may be used in the other bounded context.
	require.NotEqual(t, procSourceRef.DescID, poolSourceRef.DescID)
	_, err = poolDescAPI.CreateDesc(t.Context(), descNS)
	require.Error(t, err)

	poolImportRepo := pooldescimp.NewDaoPgx(slog.Default())
	poolImportAPI := descimp.NewService(poolRootRepo)
	poolImport := createAndCheckDescriptionImport(
		t, transactor, poolRootRepo, poolImportRepo, poolImportAPI,
		poolImporterNS, descNS, "shared",
	)
	require.Equal(t, poolSourceRef.DescID, poolImport.ImporteePtr.DescID)
	require.Equal(t, seqnum.One, poolImport.ImporteePtr.DescRN)
	require.True(t, poolImport.DescNS.Equal(descNS))
	require.Equal(t, poolImporterPtr.DescID, poolImport.ImporterPtr.DescID)

	secondPoolImport := createAndCheckDescriptionImport(
		t, transactor, poolRootRepo, poolImportRepo, poolImportAPI,
		poolImporterNS, descNS, "shared_again",
	)
	require.NotEqual(t, poolImport.ImportID, secondPoolImport.ImportID)
	var poolVars []descimp.VarRec
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		poolVars, readErr = poolImportRepo.GetVarRecsByImporter(ctx, conn, poolImporterPtr)
		return readErr
	})
	require.NoError(t, err)
	require.Len(t, poolVars, 2)
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		return poolImportRepo.ReplaceVarRecs(ctx, conn, poolImporterPtr, []descimp.VarRec{poolImport})
	})
	require.NoError(t, err)
	err = transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		var readErr error
		poolVars, readErr = poolImportRepo.GetVarRecsByImporter(ctx, conn, poolImporterPtr)
		return readErr
	})
	require.NoError(t, err)
	require.Len(t, poolVars, 1)
}

func createAndCheckDescriptionImport(
	t *testing.T,
	transactor tx.Transactor,
	rootRepo descroot.Repo,
	importRepo descimp.Repo,
	importAPI descimp.API,
	importerNS, sourceNS uniqsym.ADT,
	alias string,
) descimp.VarRec {
	t.Helper()

	var got descimp.VarRec
	var gotImporteeRoot descroot.RootRec
	err := transactor.ExplicitTx(t.Context(), func(ctx context.Context, conn tx.Conn) error {
		importerRoot, err := rootRepo.GetRecByNS(ctx, conn, importerNS)
		if err != nil {
			return err
		}
		rec, err := importAPI.Create(ctx, conn, importerRoot, descimp.VarSpec{
			DescNS: sourceNS, AliasName: symbol.New(alias),
		})
		if err != nil {
			return err
		}
		if err := importRepo.AddVarRec(ctx, conn, rec); err != nil {
			return err
		}
		got, err = importRepo.GetVarRecByAliasQN(ctx, conn, rec.AliasQN)
		if err != nil {
			return err
		}
		gotImporteeRoot, err = importRepo.GetImporteeRootRecByAliasQN(ctx, conn, rec.AliasQN)
		return err
	})
	require.NoError(t, err)
	require.Equal(t, got.ImporteePtr.DescID, gotImporteeRoot.RootPtr.DescID)
	require.True(t, gotImporteeRoot.DescNS.Equal(sourceNS))
	return got
}
