package it

import (
	"context"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	pooldescroot "orglang/go-engine/internal/pool/descroot/adapter"
	pooldescimp "orglang/go-engine/internal/pool/descimp/adapter"
	procdescroot "orglang/go-engine/internal/proc/descroot/adapter"
	procdescimp "orglang/go-engine/internal/proc/descimp/adapter"
)

func TestIntegrationDescriptionImportConstraints(t *testing.T) {
	t.Parallel()

	database := "it_" + xid.New().String()
	require.NoError(t, suite.createDatabase(t.Context(), database))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		require.NoError(t, suite.dropDatabase(ctx, database))
	})

	conn, err := openPool(t.Context(), suite.databaseURL(database))
	require.NoError(t, err)
	t.Cleanup(conn.Close)

	procSourceID := xid.New().String()
	poolSourceID := xid.New().String()
	procImporterID := xid.New().String()
	poolImporterID := xid.New().String()
	descNS := "org.test.shared"

	insertRoot := func(contextName, id, namespace string) {
		t.Helper()
		_, err := conn.Exec(t.Context(), "INSERT INTO "+contextName+"_desc_roots (desc_id, desc_rn) VALUES ($1, 1)", id)
		require.NoError(t, err)
		_, err = conn.Exec(t.Context(), "INSERT INTO "+contextName+"_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 3)", namespace, id)
		require.NoError(t, err)
	}
	insertRoot("proc", procSourceID, descNS)
	insertRoot("pool", poolSourceID, descNS)

	// Description, Import, Type, and Term QNs share one registry.
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 1)", descNS, xid.New().String())
	requireUniqueViolation(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 2)", descNS, xid.New().String())
	requireUniqueViolation(t, err)
	sharedTypeTermQN := "org.test.shared_type_term"
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 1)", sharedTypeTermQN, poolSourceID)
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 2)", sharedTypeTermQN, poolSourceID)
	requireUniqueViolation(t, err)

	duplicateProcID := xid.New().String()
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_roots (desc_id, desc_rn) VALUES ($1, 1)", duplicateProcID)
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 3)", descNS, duplicateProcID)
	requireUniqueViolation(t, err)
	duplicatePoolID := xid.New().String()
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_roots (desc_id, desc_rn) VALUES ($1, 1)", duplicatePoolID)
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 3)", descNS, duplicatePoolID)
	requireUniqueViolation(t, err)

	insertRoot("proc", procImporterID, "org.test.importer")

	txConn := tx.Conn{Pgx: conn}
	procRepo := procdescroot.NewDaoPgx(slog.Default())
	procImportRepo := procdescimp.NewDaoPgx(slog.Default())
	procImportService := descimp.NewService(procRepo)
	sourceNS, err := uniqsym.ConvertFromString(descNS)
	require.NoError(t, err)
	importerNS, err := uniqsym.ConvertFromString("org.test.importer")
	require.NoError(t, err)
	sourceRoot, err := procRepo.GetRecByNS(t.Context(), txConn, sourceNS)
	require.NoError(t, err)
	importerRoot, err := procRepo.GetRecByNS(t.Context(), txConn, importerNS)
	require.NoError(t, err)
	importRec, err := procImportService.Create(t.Context(), txConn, importerRoot, descimp.ImportSpec{
		DescNS: sourceNS, AliasName: "shared",
	})
	require.NoError(t, err)
	require.Equal(t, sourceRoot.DescRef, importRec.DescRef)
	require.NoError(t, procImportRepo.AddImportRec(t.Context(), txConn, importRec))
	gotImport, err := procImportRepo.GetImportRecByAliasQN(t.Context(), txConn, importRec.AliasQN)
	require.NoError(t, err)
	require.Equal(t, importRec, gotImport)

	// A second alias to the same source is a distinct import record.
	secondImportRec, err := procImportService.Create(t.Context(), txConn, importerRoot, descimp.ImportSpec{
		DescNS: sourceNS, AliasName: "shared_again",
	})
	require.NoError(t, err)
	require.NotEqual(t, importRec.ImportID, secondImportRec.ImportID)
	require.Equal(t, importRec.DescRef, secondImportRec.DescRef)
	require.NoError(t, procImportRepo.AddImportRec(t.Context(), txConn, secondImportRec))
	gotSecondImport, err := procImportRepo.GetImportRecByAliasQN(t.Context(), txConn, secondImportRec.AliasQN)
	require.NoError(t, err)
	require.Equal(t, secondImportRec, gotSecondImport)

	aliasQN := uniqsym.ConvertToString(importRec.AliasQN)
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 4)", aliasQN, procSourceID)
	requireUniqueViolation(t, err)

	// Import identity and Description IDs are intentionally not constrained by foreign keys.
	invalidAlias := "org.test.importer.unchecked"
	unknownImportID := xid.New().String()
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_binds (bind_qn, bind_id, kind) VALUES ($1::ltree, $2, 4)", invalidAlias, unknownImportID)
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_imports (import_id, importer_desc_id, importee_desc_id, importee_desc_rn) VALUES ($1, $2, $3, 1)", unknownImportID, xid.New().String(), xid.New().String())
	require.NoError(t, err)

	insertRoot("pool", poolImporterID, "org.test.poolimporter")
	poolRepo := pooldescroot.NewDaoPgx(slog.Default())
	poolImportRepo := pooldescimp.NewDaoPgx(slog.Default())
	poolImportService := descimp.NewService(poolRepo)
	poolSourceRoot, err := poolRepo.GetRecByNS(t.Context(), txConn, sourceNS)
	require.NoError(t, err)
	poolImporterNS, err := uniqsym.ConvertFromString("org.test.poolimporter")
	require.NoError(t, err)
	poolImporterRoot, err := poolRepo.GetRecByNS(t.Context(), txConn, poolImporterNS)
	require.NoError(t, err)
	poolImportRec, err := poolImportService.Create(t.Context(), txConn, poolImporterRoot, descimp.ImportSpec{
		DescNS: sourceNS, AliasName: "shared",
	})
	require.NoError(t, err)
	require.Equal(t, poolSourceID, poolSourceRoot.DescRef.DescID.String())
	require.NoError(t, poolImportRepo.AddImportRec(t.Context(), txConn, poolImportRec))
	gotPoolImport, err := poolImportRepo.GetImportRecByAliasQN(t.Context(), txConn, poolImportRec.AliasQN)
	require.NoError(t, err)
	require.Equal(t, poolImportRec, gotPoolImport)
}

func requireUniqueViolation(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23505", pgErr.Code)
}

