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
	"orglang/go-engine/internal/adt/uniqsym"
	procdescrootcore "orglang/go-engine/internal/proc/descroot/core"
	procdescimpa "orglang/go-engine/internal/proc/descimp/adapter"
	procdescroota "orglang/go-engine/internal/proc/descroot/adapter"
	procdesctypea "orglang/go-engine/internal/proc/desctype/adapter"
	procdesctermadapter "orglang/go-engine/internal/proc/descterm/adapter"
	pooldescrootcore "orglang/go-engine/internal/pool/descroot/core"
	pooldescimpa "orglang/go-engine/internal/pool/descimp/adapter"
	pooldescroota "orglang/go-engine/internal/pool/descroot/adapter"
	pooldesctypea "orglang/go-engine/internal/pool/desctype/adapter"
	pooldesctermadapter "orglang/go-engine/internal/pool/descterm/adapter"
	dbadapter "orglang/go-engine/internal/lib/db/adapter"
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
	logger := slog.Default()

	procRootRepo := procdescroota.NewDaoPgx(logger)
	procImports := procdescimpa.NewDaoPgx(logger)
	procTypes := procdesctypea.NewrepoPgx(logger)
	procTerms := procdesctermadapter.NewRepoPgx(logger)
	procAPI := procdescrootcore.NewService(procdescrootcore.ServiceDeps{
		RootRepo: procRootRepo, ImportRepo: procImports,
		TypeRepo: procTypes, TypeDecRepo: procTypes, TypeSigRepo: procTypes, TypeDefRepo: procTypes, TypeExprRepo: procTypes,
		TermRepo: procTerms, TermDecRepo: procTerms, TermSigRepo: procTerms, TermDefRepo: procTerms, TermExprRepo: procTerms,
		Transactor: transactor,
	})
	procEdit := func(ref descroot.RootRef, imports []descimp.VarSpec) (descroot.RootPtr, error) {
		return procAPI.EditDesc(t.Context(), ref, procdescrootcore.DescSpec{Imports: imports})
	}

	poolRootRepo := pooldescroota.NewDaoPgx(logger)
	poolImports := pooldescimpa.NewDaoPgx(logger)
	poolTypes := pooldesctypea.NewrepoPgx(logger)
	poolTerms := pooldesctermadapter.NewRepoPgx(logger)
	poolAPI := pooldescrootcore.NewService(pooldescrootcore.ServiceDeps{
		RootRepo: poolRootRepo, ImportRepo: poolImports,
		TypeRepo: poolTypes, TypeDecRepo: poolTypes, TypeSigRepo: poolTypes, TypeDefRepo: poolTypes, TypeExprRepo: poolTypes,
		TermRepo: poolTerms, TermDecRepo: poolTerms, TermSigRepo: poolTerms, TermDefRepo: poolTerms, TermExprRepo: poolTerms,
		Transactor: transactor,
	})
	poolEdit := func(ref descroot.RootRef, imports []descimp.VarSpec) (descroot.RootPtr, error) {
		return poolAPI.EditDesc(t.Context(), ref, pooldescrootcore.DescSpec{Imports: imports})
	}

	exerciseDescriptionImports(t, procEdit)
	exerciseDescriptionImports(t, poolEdit)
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

	// Duplicate aliases are rejected by the public aggregate contract.
	importerRef.DescRN = updated.DescRN
	_, err = edit(importerRef, []descimp.VarSpec{
		{DescNS: sourceNS, AliasName: symbol.New("duplicate")},
		{DescNS: otherSourceNS, AliasName: symbol.New("duplicate")},
	})
	require.Error(t, err)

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
