package it

import (
	"context"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	pooldescroot "orglang/go-engine/internal/pool/descroot/adapter"
	procdescroot "orglang/go-engine/internal/proc/descroot/adapter"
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

	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", procSourceID, descNS)
	require.NoError(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", poolSourceID, descNS)
	require.NoError(t, err, "the same namespace may exist in the other bounded context")

	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", xid.New().String(), descNS)
	requireUniqueViolation(t, err)
	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", xid.New().String(), descNS)
	requireUniqueViolation(t, err)

	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", procImporterID, "org.test.importer")
	require.NoError(t, err)

	txConn := tx.Conn{Pgx: conn}
	procRepo := procdescroot.NewDaoPgx(slog.Default())
	sourceNS, err := uniqsym.ConvertFromString(descNS)
	require.NoError(t, err)
	importerNS, err := uniqsym.ConvertFromString("org.test.importer")
	require.NoError(t, err)
	sourceRoot, err := procRepo.GetRecByNS(t.Context(), txConn, sourceNS)
	require.NoError(t, err)
	importerRoot, err := procRepo.GetRecByNS(t.Context(), txConn, importerNS)
	require.NoError(t, err)
	importRec, err := descroot.ResolveImportSpec(t.Context(), txConn, procRepo, importerRoot, descroot.ImportSpec{
		DescNS: sourceNS, AliasName: "shared",
	})
	require.NoError(t, err)
	require.Equal(t, sourceRoot.DescRef, importRec.DescRef)
	require.NoError(t, procRepo.AddImportRec(t.Context(), txConn, importerRoot.DescRef.DescID, importRec))
	gotImport, err := procRepo.GetImportRecByAliasQN(t.Context(), txConn, importRec.AliasQN)
	require.NoError(t, err)
	require.Equal(t, importRec, gotImport)

	aliasQN := uniqsym.ConvertToString(importRec.AliasQN)
	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_imports (importer_desc_id, source_desc_id, source_desc_rn, alias_qn) VALUES ($1, $2, 1, $3)", procImporterID, procSourceID, aliasQN)
	requireUniqueViolation(t, err)

	_, err = conn.Exec(t.Context(), "INSERT INTO proc_desc_imports (importer_desc_id, source_desc_id, source_desc_rn, alias_qn) VALUES ($1, $2, 1, $3)", procImporterID, poolSourceID, "org.test.importer.pool")
	requireForeignKeyViolation(t, err)

	_, err = conn.Exec(t.Context(), "INSERT INTO pool_desc_roots (desc_id, desc_rn, desc_ns) VALUES ($1, 1, $2)", poolImporterID, "org.test.poolimporter")
	require.NoError(t, err)
	poolRepo := pooldescroot.NewDaoPgx(slog.Default())
	poolSourceRoot, err := poolRepo.GetRecByNS(t.Context(), txConn, sourceNS)
	require.NoError(t, err)
	poolImporterNS, err := uniqsym.ConvertFromString("org.test.poolimporter")
	require.NoError(t, err)
	poolImporterRoot, err := poolRepo.GetRecByNS(t.Context(), txConn, poolImporterNS)
	require.NoError(t, err)
	poolImportRec, err := descroot.ResolveImportSpec(t.Context(), txConn, poolRepo, poolImporterRoot, descroot.ImportSpec{
		DescNS: sourceNS, AliasName: "shared",
	})
	require.NoError(t, err)
	require.Equal(t, poolSourceID, poolSourceRoot.DescRef.DescID.String())
	require.NoError(t, poolRepo.AddImportRec(t.Context(), txConn, poolImporterRoot.DescRef.DescID, poolImportRec))
	gotPoolImport, err := poolRepo.GetImportRecByAliasQN(t.Context(), txConn, poolImportRec.AliasQN)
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

func requireForeignKeyViolation(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "23503", pgErr.Code)
}
