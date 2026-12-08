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

func (testTransactor) ExplicitTx(c context.Context, f func(context.Context, tx.Conn) error) error {
	return f(c, tx.Conn{})
}
func (testTransactor) ImplicitTx(c context.Context, f func(context.Context, tx.Conn) error) error {
	return f(c, tx.Conn{})
}

type testTermRepo struct {
	rec TermRec
	err error
}

func (r *testTermRepo) GetTermByQN(context.Context, tx.Conn, uniqsym.ADT) (TermRec, error) {
	return r.rec, r.err
}
func (r *testTermRepo) GetTermByRef(context.Context, tx.Conn, TermRef) (TermRec, error) {
	return r.rec, r.err
}
func (*testTermRepo) AddTerm(context.Context, tx.Conn, TermRec) error { return nil }

type testDecRepo struct {
	rec DecRec
	err error
}

func (r *testDecRepo) SaveDec(context.Context, tx.Conn, DecRec) error { return nil }
func (r *testDecRepo) GetDecByRef(context.Context, tx.Conn, TermRef) (DecRec, error) {
	return r.rec, r.err
}
func (r *testDecRepo) GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error) {
	return r.rec, r.err
}
func (r *testDecRepo) GetDecsByIDs(_ context.Context, _ tx.Conn, ids []identity.ADT) ([]DecRec, error) {
	if r.err != nil {
		if errors.Is(r.err, ErrDecMissing) {
			return []DecRec{}, nil
		}
		return nil, r.err
	}
	records := make([]DecRec, len(ids))
	for i := range ids {
		records[i] = r.rec
	}
	return records, nil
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

func (*testDefRepo) SaveDef(context.Context, tx.Conn, DefRec) error { return nil }
func (*testDefRepo) SetDef(context.Context, tx.Conn, DefRec, contkey.ADT) error { return nil }
func (r *testDefRepo) GetDefByRef(context.Context, tx.Conn, TermRef) (DefRec, error) {
	return r.rec, r.err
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
	id, descID := identity.New(), identity.New()
	qn, e := uniqsym.ConvertFromString("example.term")
	if e != nil {
		t.Fatal(e)
	}
	tr := &testTermRepo{rec: TermRec{RootRef: descroot.RootRef{DescID: descID, DescRN: 7}, TermID: id, TermQN: qn}}
	sig := termsig.SigRec{}
	expr := ExprReleaseSpec{}
	api := NewService(ServiceDeps{TermRepo: tr, DecRepo: &testDecRepo{rec: DecRec{RootRef: tr.rec.RootRef, TermID: tr.rec.TermID, TermQN: qn, SigCK: 11}}, SigRepo: &testSigRepo{sig: sig}, DefRepo: &testDefRepo{rec: DefRec{RootRef: tr.rec.RootRef, TermID: tr.rec.TermID, TermQN: qn, ExprCK: 42}}, ExprRepo: &testExprRepo{spec: expr}, Transactor: testTransactor{}})
	dec, e := api.RetrieveDecByID(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	if dec.TermID != id || dec.TermQN != qn || dec.DescRN != 7 {
		t.Fatalf("unexpected Declaration: %#v", dec)
	}
	many, e := api.RetrieveDecsByIDs(context.Background(), []identity.ADT{id})
	if e != nil || len(many) != 1 {
		t.Fatalf("RetrieveDecsByIDs() = %v, %v", many, e)
	}
	def, e := api.RetrieveDefByID(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	if def.TermQN != qn {
		t.Fatalf("Definition TermQN = %v, want %v", def.TermQN, qn)
	}
	defSpec, e := api.RetrieveDefSpecByID(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	if defSpec.TermName != qn.Sym() {
		t.Fatalf("Definition TermName = %v, want %v", defSpec.TermName, qn.Sym())
	}
	if _, ok := defSpec.Expr.(ExprReleaseSpec); !ok {
		t.Fatalf("Definition Expr = %T", defSpec.Expr)
	}
}
func TestGetDefByIDReturnsMissingDefinition(t *testing.T) {
	id, descID := identity.New(), identity.New()
	qn, _ := uniqsym.ConvertFromString("example.term")
	api := NewService(ServiceDeps{TermRepo: &testTermRepo{rec: TermRec{RootRef: descroot.RootRef{DescID: descID}, TermID: id, TermQN: qn}}, DecRepo: &testDecRepo{}, SigRepo: &testSigRepo{}, DefRepo: &testDefRepo{err: ErrDefMissing}, ExprRepo: &testExprRepo{}, Transactor: testTransactor{}})
	_, e := api.RetrieveDefByID(context.Background(), id)
	if !errors.Is(e, ErrDefMissing) {
		t.Fatalf("RetrieveDefByID() error = %v, want ErrDefMissing", e)
	}
}

func TestRetrieveDecsByIDsOmitsTermsWithoutDeclaration(t *testing.T) {
	id := identity.New()
	qn, err := uniqsym.ConvertFromString("example.term")
	if err != nil {
		t.Fatal(err)
	}
	termRepo := &testTermRepo{rec: TermRec{TermID: id, TermQN: qn}}
	api := NewService(ServiceDeps{TermRepo: termRepo, DecRepo: &testDecRepo{err: ErrDecMissing}, SigRepo: &testSigRepo{}, DefRepo: &testDefRepo{}, ExprRepo: &testExprRepo{}, Transactor: testTransactor{}})
	got, err := api.RetrieveDecsByIDs(context.Background(), []identity.ADT{id})
	if err != nil {
		t.Fatalf("RetrieveDecsByIDs() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("RetrieveDecsByIDs() returned %d Declaration(s), want 0", len(got))
	}
}
