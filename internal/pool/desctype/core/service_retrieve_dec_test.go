package core

import (
	"context"
	"errors"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type snapshotTestTransactor struct{}

func (snapshotTestTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}
func (snapshotTestTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type snapshotTestDecRepo struct {
	rec DecRec
	err error
}

func (r snapshotTestDecRepo) SaveDec(context.Context, tx.Conn, DecRec) error { return nil }
func (r snapshotTestDecRepo) GetDecByID(context.Context, tx.Conn, identity.ADT) (DecRec, error) {
	return r.rec, r.err
}
func (r snapshotTestDecRepo) GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error) {
	return r.rec, r.err
}
func (r snapshotTestDecRepo) GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error) {
	if r.err != nil {
		return nil, r.err
	}
	return []DecRec{r.rec}, nil
}

type snapshotTestSigRepo struct {
	rec typesig.SigRec
	err error
	key contkey.ADT
}

func (r snapshotTestSigRepo) AddSig(context.Context, tx.Conn, contkey.ADT, typesig.SigRec) error {
	return nil
}
func (r snapshotTestSigRepo) GetSigByCK(_ context.Context, _ tx.Conn, key contkey.ADT) (typesig.SigRec, error) {
	if r.key != 0 && key != r.key {
		return typesig.SigRec{}, errors.New("unexpected signature key")
	}
	return r.rec, r.err
}

func TestRetrieveDecSnapshot(t *testing.T) {
	id, descID := identity.New(), identity.New()
	qn, err := uniqsym.ConvertFromString("sample.widget")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := typesig.NewSigRec(symbol.ADT("Widget"), []typevar.VarRec{{Name: symbol.ADT("A")}})
	if err != nil {
		t.Fatal(err)
	}
	key, _, err := typesig.ContentKey(sig.TypeName, sig.Vars)
	if err != nil {
		t.Fatal(err)
	}
	rec := DecRec{
		TypeRef: TypeRef{RootRef: descroot.RootRef{DescID: descID, DescRN: 3}, TypeID: id},
		TypeQN:  qn, SigCK: key,
	}
	api := NewService(nil, snapshotTestDecRepo{rec: rec}, snapshotTestSigRepo{rec: sig, key: key}, nil, nil, nil, snapshotTestTransactor{})

	got, err := api.RetrieveDecSnapByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.TypeID != id || got.SigCK != key || got.Sig.TypeName != sig.TypeName || len(got.Sig.Vars) != 1 || got.Sig.Vars[0].Name != symbol.ADT("A") {
		t.Fatalf("unexpected declaration snapshot: %#v", got)
	}
	byQN, err := api.RetrieveDecSnapByQN(context.Background(), qn)
	if err != nil {
		t.Fatal(err)
	}
	if byQN.TypeID != id {
		t.Fatalf("snapshot TypeID = %v, want %v", byQN.TypeID, id)
	}
	many, err := api.RetrieveDecSnapsByIDs(context.Background(), []identity.ADT{id})
	if err != nil {
		t.Fatal(err)
	}
	if len(many) != 1 || many[0].SigCK != key {
		t.Fatalf("unexpected snapshots: %#v", many)
	}
}

func TestRetrieveDecSnapshotPropagatesSignatureError(t *testing.T) {
	wantErr := errors.New("signature unavailable")
	rec := DecRec{SigCK: 17}
	api := NewService(nil, snapshotTestDecRepo{rec: rec}, snapshotTestSigRepo{err: wantErr}, nil, nil, nil, snapshotTestTransactor{})
	_, err := api.RetrieveDecSnapByID(context.Background(), identity.New())
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
