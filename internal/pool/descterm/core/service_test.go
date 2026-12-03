package core

import (
	"context"
	"errors"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type testTransactor struct{}

func (testTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}
func (testTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type testDecRepo struct {
	rec DecRec
	ids []identity.ADT
	qn  uniqsym.ADT
	err error
}

func (r *testDecRepo) AddDec(context.Context, tx.Conn, DecRec) error { return nil }
func (r *testDecRepo) GetDecByID(context.Context, tx.Conn, identity.ADT) (DecRec, error) {
	return r.rec, r.err
}
func (r *testDecRepo) GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error) {
	return r.rec, r.err
}
func (r *testDecRepo) GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error) {
	return []DecRec{r.rec}, r.err
}
func (r *testDecRepo) GetDecIDs(context.Context, tx.Conn) ([]identity.ADT, error) {
	return r.ids, r.err
}
func (r *testDecRepo) GetTermQNByID(context.Context, tx.Conn, identity.ADT) (uniqsym.ADT, error) {
	return r.qn, r.err
}

type testSigRepo struct {
	sig termsig.SigRec
	err error
}

func (*testSigRepo) AddSig(context.Context, tx.Conn, contkey.ADT, termsig.SigRec) error { return nil }
func (r *testSigRepo) GetSigByCK(context.Context, tx.Conn, contkey.ADT) (termsig.SigRec, error) {
	return r.sig, r.err
}

type testDefRepo struct {
	rec DefRec
	err error
}

func (*testDefRepo) AddDef(context.Context, tx.Conn, identity.ADT, identity.ADT) error { return nil }
func (r *testDefRepo) GetDefByID(context.Context, tx.Conn, identity.ADT) (DefRec, error) {
	return r.rec, r.err
}
func (*testDefRepo) SetDefExprCK(context.Context, tx.Conn, identity.ADT, contkey.ADT) error {
	return nil
}

type testExprRepo struct {
	spec ExprSpec
	err  error
}

func (*testExprRepo) AddExpr(context.Context, tx.Conn, ExprSpec) error { return nil }
func (r *testExprRepo) GetExprByCK(context.Context, tx.Conn, contkey.ADT) (ExprSpec, error) {
	return r.spec, r.err
}

func TestUnifiedReadAPI(t *testing.T) {
	id := identity.New()
	descID := identity.New()
	qn, err := uniqsym.ConvertFromString("example.term")
	if err != nil {
		t.Fatal(err)
	}
	decRepo := &testDecRepo{rec: DecRec{TermID: id, DescRef: descroot.RootRef{DescID: descID, DescRN: 7}, SigCK: contkey.ADT(11)}, qn: qn, ids: []identity.ADT{id}}
	sig := termsig.SigRec{}
	expr := ExprReleaseSpec{}
	api := NewService(decRepo, &testSigRepo{sig: sig}, &testDefRepo{rec: DefRec{TermID: id, DescID: descID, ExprCK: contkey.ADT(42)}}, &testExprRepo{spec: expr}, nil, nil, testTransactor{})

	got, err := api.RetrieveDecByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.TermID != id || got.TermQN != qn || got.DescRef.DescRN != 7 {
		t.Fatalf("unexpected Dec: %#v", got)
	}
	gotMany, err := api.RetrieveDecsByIDs(context.Background(), []identity.ADT{id})
	if err != nil || len(gotMany) != 1 {
		t.Fatalf("RetrieveDecsByIDs() = %v, %v", gotMany, err)
	}
	ids, err := api.GetDecIDs(context.Background())
	if err != nil || len(ids) != 1 || ids[0] != id {
		t.Fatalf("GetDecIDs() = %v, %v", ids, err)
	}
	def, err := api.RetrieveDefByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if def.TermQN != qn {
		t.Fatalf("Definition TermQN = %v, want %v", def.TermQN, qn)
	}
	if _, ok := def.Expr.(ExprReleaseSpec); !ok {
		t.Fatalf("Definition Expr = %T", def.Expr)
	}
}

func TestGetDefByIDReturnsMissingDefinition(t *testing.T) {
	id := identity.New()
	qn, _ := uniqsym.ConvertFromString("example.term")
	api := NewService(&testDecRepo{qn: qn}, &testSigRepo{}, &testDefRepo{rec: DefRec{TermID: id}}, &testExprRepo{}, nil, nil, testTransactor{})
	_, err := api.RetrieveDefByID(context.Background(), id)
	if !errors.Is(err, ErrDefinitionMissing) {
		t.Fatalf("RetrieveDefByID() error = %v, want ErrDefinitionMissing", err)
	}
}
