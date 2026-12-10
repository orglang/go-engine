package it

import (
	"context"
	"log/slog"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termsig"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/adt/typesig"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	dbadapter "orglang/go-engine/internal/lib/db/adapter"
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
	procAPI := procdesc.NewService(procdesc.ServiceDeps{
		RootRepo: procdescroot.NewDaoPgx(logger), ImportRepo: procdescimp.NewDaoPgx(logger),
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

	poolTypes := pooldesctypeadapter.NewrepoPgx(logger)
	poolTerms := pooldesctermadapter.NewRepoPgx(logger)
	poolAPI := pooldesc.NewService(pooldesc.ServiceDeps{
		RootRepo: pooldescroot.NewDaoPgx(logger), ImportRepo: pooldescimp.NewDaoPgx(logger),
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

	_ = typevar.VarSpec{}
	_ = procdesctype.TypeRec{}
	_ = procdescterm.TermRec{}
	_ = pooldesctype.TypeRec{}
	_ = pooldescterm.TermRec{}
}

func procAggregateSpec() procdesc.DescSpec {
	return procdesc.DescSpec{Def: &procdesc.DefSpec{
		Types: []procdesc.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T")},
			Def: &procdesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: procdesctype.OneSpec{}},
		}},
		Terms: []procdesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}},
			Def: &procdescterm.DefSpec{TermName: symbol.New("run"), TermExpr: procdescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}},
		}},
	}}
}

func poolAggregateSpec() pooldesc.DescSpec {
	return pooldesc.DescSpec{Def: &pooldesc.DefSpec{
		Types: []pooldesc.TypeSpec{{
			Decl: &typesig.SigSpec{TypeName: symbol.New("T")},
			Def: &pooldesctype.DefSpec{TypeName: symbol.New("T"), TypeExpr: pooldesctype.OneSpec{}},
		}},
		Terms: []pooldesc.TermSpec{{
			Decl: &termsig.SigSpec{TermName: symbol.New("run"), LiabVar: termvar.VarSpec{TypeQN: qualsym.New(symbol.New("T")), ChnlPH: symbol.New("x")}},
			Def: &pooldescterm.DefSpec{TermName: symbol.New("run"), TermExpr: pooldescterm.ExprCloseSpec{ContChnlPH: symbol.New("x")}},
		}},
	}}
}
