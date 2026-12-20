package core

import (
	"context"
	"errors"
	"strings"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

type testTransactor struct{}

func (testTransactor) ExplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

func (testTransactor) ImplicitTx(ctx context.Context, fn func(context.Context, tx.Conn) error) error {
	return fn(ctx, tx.Conn{})
}

type testRepo struct {
	records map[string]RootRec
}

func newTestRepo(records ...RootRec) *testRepo {
	repo := &testRepo{records: make(map[string]RootRec)}
	for _, rec := range records {
		repo.records[strings.ToLower(string(rec.AgcySN))] = rec
	}
	return repo
}

func (repo *testRepo) AddRec(_ context.Context, _ tx.Conn, rec RootRec) error {
	key := strings.ToLower(string(rec.AgcySN))
	if _, exists := repo.records[key]; exists {
		return AlreadyExists(rec.AgcySN)
	}
	repo.records[key] = rec
	return nil
}

func (repo *testRepo) GetRecByID(_ context.Context, _ tx.Conn, id identity.ADT) (RootRec, error) {
	for _, rec := range repo.records {
		if rec.AgcyPtr.AgcyID == id {
			return rec, nil
		}
	}
	return RootRec{}, DoesNotExist(id.String())
}

func (repo *testRepo) GetRecBySN(_ context.Context, _ tx.Conn, name symbol.ADT) (RootRec, error) {
	rec, ok := repo.records[strings.ToLower(string(name))]
	if !ok {
		return RootRec{}, DoesNotExist(string(name))
	}
	return rec, nil
}

func (repo *testRepo) TouchRec(_ context.Context, _ tx.Conn, ptr RootPtr) error {
	for key, rec := range repo.records {
		if rec.AgcyPtr.AgcyID != ptr.AgcyID {
			continue
		}
		if rec.AgcyPtr.AgcyRN != ptr.AgcyRN {
			return ErrConcurrentModification
		}
		rec.AgcyPtr.AgcyRN = rec.AgcyPtr.AgcyRN.Next()
		repo.records[key] = rec
		return nil
	}
	return ErrConcurrentModification
}

func (repo *testRepo) UpdateSN(_ context.Context, _ tx.Conn, id identity.ADT, name symbol.ADT) error {
	for key, rec := range repo.records {
		if rec.AgcyPtr.AgcyID != id {
			continue
		}
		newKey := strings.ToLower(string(name))
		if other, exists := repo.records[newKey]; exists && other.AgcyPtr.AgcyID != id {
			return AlreadyExists(name)
		}
		delete(repo.records, key)
		rec.AgcySN = name
		repo.records[newKey] = rec
		return nil
	}
	return ErrDoesNotExist
}

func newTestService(repo *testRepo) API {
	return NewService(ServiceDeps{RootRepo: repo, Transactor: testTransactor{}})
}

func TestEditAgcy(t *testing.T) {
	t.Run("creates with initial revision", func(t *testing.T) {
		repo := newTestRepo()
		service := newTestService(repo)
		ptr, err := service.EditAgcy(context.Background(),
			RootRef{AgcySN: "Alice"},
			RootSpec{AgcySN: "Alice"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if ptr.AgcyRN != 1 {
			t.Fatalf("revision = %d, want 1", ptr.AgcyRN)
		}
	})

	t.Run("renames and increments revision", func(t *testing.T) {
		rec := RootRec{AgcyPtr: New(), AgcySN: "Alice"}
		repo := newTestRepo(rec)
		service := newTestService(repo)
		ptr, err := service.EditAgcy(context.Background(),
			RootRef{AgcySN: "alice", AgcyRN: 1},
			RootSpec{AgcySN: "Bob"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if ptr.AgcyRN != 2 {
			t.Fatalf("revision = %d, want 2", ptr.AgcyRN)
		}
		stored, err := repo.GetRecBySN(context.Background(), tx.Conn{}, "bob")
		if err != nil {
			t.Fatal(err)
		}
		if stored.AgcySN != "Bob" {
			t.Fatalf("stored name = %q, want Bob", stored.AgcySN)
		}
	})

	t.Run("case-only rename preserves spelling and increments revision", func(t *testing.T) {
		rec := RootRec{AgcyPtr: New(), AgcySN: "Alice"}
		repo := newTestRepo(rec)
		ptr, err := newTestService(repo).EditAgcy(context.Background(),
			RootRef{AgcySN: "alice", AgcyRN: 1},
			RootSpec{AgcySN: "alice"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if ptr.AgcyRN != 2 {
			t.Fatalf("revision = %d, want 2", ptr.AgcyRN)
		}
	})

	t.Run("no-op does not increment revision", func(t *testing.T) {
		rec := RootRec{AgcyPtr: New(), AgcySN: "Alice"}
		ptr, err := newTestService(newTestRepo(rec)).EditAgcy(context.Background(),
			RootRef{AgcySN: "alice", AgcyRN: 1},
			RootSpec{AgcySN: "Alice"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if ptr.AgcyRN != 1 {
			t.Fatalf("revision = %d, want 1", ptr.AgcyRN)
		}
	})

	t.Run("stale revision is rejected", func(t *testing.T) {
		rec := RootRec{AgcyPtr: New(), AgcySN: "Alice"}
		_, err := newTestService(newTestRepo(rec)).EditAgcy(context.Background(),
			RootRef{AgcySN: "Alice", AgcyRN: 2},
			RootSpec{AgcySN: "Bob"},
		)
		if !errors.Is(err, ErrConcurrentModification) {
			t.Fatalf("error = %v, want ErrConcurrentModification", err)
		}
	})

	t.Run("duplicate name is rejected", func(t *testing.T) {
		alice := RootRec{AgcyPtr: New(), AgcySN: "Alice"}
		bob := RootRec{AgcyPtr: New(), AgcySN: "Bob"}
		_, err := newTestService(newTestRepo(alice, bob)).EditAgcy(context.Background(),
			RootRef{AgcySN: "Alice", AgcyRN: 1},
			RootSpec{AgcySN: "bob"},
		)
		if !errors.Is(err, ErrAlreadyExists) {
			t.Fatalf("error = %v, want ErrAlreadyExists", err)
		}
	})
}
