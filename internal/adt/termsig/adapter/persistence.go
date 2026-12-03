package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
)

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

type dbtx interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type leafSpec struct {
	TypeID string `json:"type_id"`
	ExprCK int64  `json:"expr_ck"`
	ChnlPH string `json:"chnl_ph"`
}
type rootSpec struct {
	TermName   string  `json:"term_name"`
	ValExprCKs []int64 `json:"val_expr_cks"`
	ContExprCK int64   `json:"cont_expr_ck"`
}

// Insert stores deduplicated leaf rows and their signature root. table must be
// the fixed, caller-owned proc_term_sigs or pool_term_sigs identifier.
func Insert(ctx context.Context, tx dbtx, table string, rec termsig.SigRec) error {
	if table != "proc_term_sigs" && table != "pool_term_sigs" {
		return fmt.Errorf("invalid signature table %q", table)
	}
	key, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil {
		return err
	}
	if key != rec.SigCK {
		return fmt.Errorf("signature key mismatch: got %d, want %d", rec.SigCK, key)
	}
	insert := "INSERT INTO " + table + " (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING"
	insertLeaf := func(v termvar.VarRec) (int64, error) {
		k, _, e := termsig.LeafContentKey(v)
		if e != nil {
			return 0, e
		}
		spec := leafSpec{TypeID: v.TypeID.String(), ExprCK: int64(v.ExprCK), ChnlPH: string(v.ChnlPH)}
		raw, e := json.Marshal(spec)
		if e != nil {
			return 0, e
		}
		if _, e = tx.Exec(ctx, insert, int64(k), leafKind, raw); e != nil {
			return 0, e
		}
		var kind int16
		var stored []byte
		if kind, stored, e = selectRow(ctx, tx, "SELECT kind,spec FROM "+table+" WHERE sig_ck=$1", int64(k)); e != nil {
			return 0, e
		}
		var actual leafSpec
		if kind != leafKind || decodeStrict(stored, &actual) != nil || actual != spec {
			return 0, fmt.Errorf("signature leaf content conflict at key %d", k)
		}
		return int64(k), nil
	}
	values := make([]int64, len(rec.ValExprs))
	for i, v := range rec.ValExprs {
		values[i], err = insertLeaf(v)
		if err != nil {
			return err
		}
	}
	contKey, err := insertLeaf(rec.ContExpr)
	if err != nil {
		return err
	}
	// The root key is independent of input ordering, and the persisted array is
	// sorted for deterministic reconstruction.
	sortInt64(values)
	raw, err := json.Marshal(rootSpec{TermName: string(rec.TermName), ValExprCKs: values, ContExprCK: contKey})
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, insert, int64(rec.SigCK), rootKind, raw); err != nil {
		return err
	}
	var kind int16
	var stored []byte
	if kind, stored, err = selectRow(ctx, tx, "SELECT kind,spec FROM "+table+" WHERE sig_ck=$1", int64(rec.SigCK)); err != nil {
		return err
	}
	var actual rootSpec
	if kind != rootKind || decodeStrict(stored, &actual) != nil || actual.TermName != string(rec.TermName) || actual.ContExprCK != contKey || !equalInt64(actual.ValExprCKs, values) {
		return fmt.Errorf("signature root content conflict at key %d", rec.SigCK)
	}
	return nil
}

// Select reconstructs and verifies one flat signature by its root key.
func Select(ctx context.Context, tx dbtx, table string, key contkey.ADT) (termsig.SigRec, error) {
	if table != "proc_term_sigs" && table != "pool_term_sigs" {
		return termsig.SigRec{}, fmt.Errorf("invalid signature table %q", table)
	}
	var kind int16
	var raw []byte
	kind, raw, err := selectRow(ctx, tx, "SELECT kind,spec FROM "+table+" WHERE sig_ck=$1", int64(key))
	if err != nil {
		return termsig.SigRec{}, err
	}
	if kind != rootKind {
		return termsig.SigRec{}, fmt.Errorf("signature %d is not a root node", key)
	}
	var root rootSpec
	if err = decodeStrict(raw, &root); err != nil {
		return termsig.SigRec{}, err
	}
	if root.TermName == "" || root.ValExprCKs == nil || root.ContExprCK == 0 {
		return termsig.SigRec{}, fmt.Errorf("malformed signature root %d", key)
	}
	readLeaf := func(k int64) (termvar.VarRec, error) {
		leafKindDB, data, e := selectRow(ctx, tx, "SELECT kind,spec FROM "+table+" WHERE sig_ck=$1", k)
		if e != nil {
			return termvar.VarRec{}, e
		}
		if leafKindDB != leafKind {
			return termvar.VarRec{}, fmt.Errorf("signature child %d is not a leaf", k)
		}
		var v leafSpec
		if e := decodeStrict(data, &v); e != nil {
			return termvar.VarRec{}, e
		}
		id, e := identity.ConvertFromString(v.TypeID)
		if e != nil {
			return termvar.VarRec{}, e
		}
		rec := termvar.VarRec{TypeID: id, ExprCK: contkey.ADT(v.ExprCK), ChnlPH: symbol.ADT(v.ChnlPH)}
		actual, _, e := termsig.LeafContentKey(rec)
		if e != nil {
			return termvar.VarRec{}, e
		}
		if int64(actual) != k {
			return termvar.VarRec{}, fmt.Errorf("signature leaf key mismatch at %d", k)
		}
		return rec, nil
	}
	for i := 1; i < len(root.ValExprCKs); i++ {
		if root.ValExprCKs[i-1] >= root.ValExprCKs[i] {
			return termsig.SigRec{}, errors.New("signature value leaf keys are not canonical")
		}
	}
	values := make([]termvar.VarRec, len(root.ValExprCKs))
	for i, k := range root.ValExprCKs {
		values[i], err = readLeaf(k)
		if err != nil {
			return termsig.SigRec{}, err
		}
	}
	cont, err := readLeaf(root.ContExprCK)
	if err != nil {
		return termsig.SigRec{}, err
	}
	name := symbol.ADT(root.TermName)
	actual, err := termsig.NewSigRec(name, values, cont)
	if err != nil {
		return termsig.SigRec{}, err
	}
	if actual.SigCK != key {
		return termsig.SigRec{}, fmt.Errorf("signature root key mismatch: got %d, want %d", actual.SigCK, key)
	}
	return actual, nil
}

func sortInt64(v []int64) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}
func equalInt64(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func selectRow(ctx context.Context, tx dbtx, query string, args ...any) (int16, []byte, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, nil, err
		}
		return 0, nil, pgx.ErrNoRows
	}
	var kind int16
	var spec []byte
	if err := rows.Scan(&kind, &spec); err != nil {
		return 0, nil, err
	}
	if rows.Next() {
		return 0, nil, errors.New("signature query returned multiple rows")
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	return kind, spec, nil
}

func decodeStrict(raw []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("trailing JSON data")
		}
		return err
	}
	return nil
}
