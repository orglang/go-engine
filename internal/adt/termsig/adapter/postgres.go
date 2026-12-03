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
	"orglang/go-engine/internal/lib/tx"
)

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

type Table uint8

const (
	ProcTable Table = iota + 1
	PoolTable
)

func insertSignatureQuery(table Table) (string, error) {
	switch table {
	case ProcTable:
		return `INSERT INTO proc_term_sigs (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING`, nil
	case PoolTable:
		return `INSERT INTO pool_term_sigs (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING`, nil
	default:
		return "", fmt.Errorf("unknown signature table %d", table)
	}
}

func selectSignatureQuery(table Table) (string, error) {
	switch table {
	case ProcTable:
		return `SELECT kind,spec FROM proc_term_sigs WHERE sig_ck=$1`, nil
	case PoolTable:
		return `SELECT kind,spec FROM pool_term_sigs WHERE sig_ck=$1`, nil
	default:
		return "", fmt.Errorf("unknown signature table %d", table)
	}
}

type signatureDBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type signatureLeafSpec struct {
	TypeID string `json:"type_id"`
	ExprCK int64  `json:"expr_ck"`
	ChnlPH string `json:"chnl_ph"`
}

type signatureRootSpec struct {
	TermName   string  `json:"term_name"`
	ValExprCKs []int64 `json:"val_expr_cks"`
	ContExprCK int64   `json:"cont_expr_ck"`
}

func Insert(ctx context.Context, conn tx.Conn, table Table, key contkey.ADT, rec termsig.SigRec) error {
	actualKey, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil {
		return err
	}
	if actualKey != key {
		return fmt.Errorf("signature key mismatch: got %d, want %d", key, actualKey)
	}
	insert, err := insertSignatureQuery(table)
	if err != nil {
		return err
	}
	insertLeaf := func(v termvar.VarRec) (int64, error) {
		k, _, e := termsig.LeafContentKey(v)
		if e != nil {
			return 0, e
		}
		spec := signatureLeafSpec{TypeID: v.TypeID.String(), ExprCK: int64(v.ExprCK), ChnlPH: string(v.ChnlPH)}
		raw, e := json.Marshal(spec)
		if e != nil {
			return 0, e
		}
		if _, e = conn.Pgx.Exec(ctx, insert, int64(k), leafKind, raw); e != nil {
			return 0, e
		}
		kind, stored, e := selectSignatureRow(ctx, conn.Pgx, table, int64(k))
		if e != nil {
			return 0, e
		}
		var actual signatureLeafSpec
		if kind != leafKind || decodeSignatureJSON(stored, &actual) != nil || actual != spec {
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
	sortSignatureKeys(values)
	raw, err := json.Marshal(signatureRootSpec{TermName: string(rec.TermName), ValExprCKs: values, ContExprCK: contKey})
	if err != nil {
		return err
	}
	if _, err = conn.Pgx.Exec(ctx, insert, int64(key), rootKind, raw); err != nil {
		return err
	}
	kind, stored, err := selectSignatureRow(ctx, conn.Pgx, table, int64(key))
	if err != nil {
		return err
	}
	var actual signatureRootSpec
	if kind != rootKind || decodeSignatureJSON(stored, &actual) != nil || actual.TermName != string(rec.TermName) || actual.ContExprCK != contKey || !equalSignatureKeys(actual.ValExprCKs, values) {
		return fmt.Errorf("signature root content conflict at key %d", key)
	}
	return nil
}

func Select(ctx context.Context, conn tx.Conn, table string, key contkey.ADT) (termsig.SigRec, error) {
	kind, raw, err := selectSignatureRow(ctx, conn.Pgx, table, int64(key))
	if err != nil {
		return termsig.SigRec{}, err
	}
	if kind != rootKind {
		return termsig.SigRec{}, fmt.Errorf("signature %d is not a root node", key)
	}
	var root signatureRootSpec
	if err = decodeSignatureJSON(raw, &root); err != nil {
		return termsig.SigRec{}, err
	}
	if root.TermName == "" || root.ValExprCKs == nil || root.ContExprCK == 0 {
		return termsig.SigRec{}, fmt.Errorf("malformed signature root %d", key)
	}
	readLeaf := func(k int64) (termvar.VarRec, error) {
		leafKindDB, data, e := selectSignatureRow(ctx, conn.Pgx, table, k)
		if e != nil {
			return termvar.VarRec{}, e
		}
		if leafKindDB != leafKind {
			return termvar.VarRec{}, fmt.Errorf("signature child %d is not a leaf", k)
		}
		var v signatureLeafSpec
		if e := decodeSignatureJSON(data, &v); e != nil {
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
	actual, err := termsig.NewSigRec(symbol.ADT(root.TermName), values, cont)
	if err != nil {
		return termsig.SigRec{}, err
	}
	actualKey, _, err := termsig.ContentKey(actual.TermName, actual.ValExprs, actual.ContExpr)
	if err != nil {
		return termsig.SigRec{}, err
	}
	if actualKey != key {
		return termsig.SigRec{}, fmt.Errorf("signature root key mismatch: got %d, want %d", actualKey, key)
	}
	return actual, nil
}

func sortSignatureKeys(values []int64) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func equalSignatureKeys(a, b []int64) bool {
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

func selectSignatureRow(ctx context.Context, conn signatureDBTX, table Table, key int64) (int16, []byte, error) {
	query, err := selectSignatureQuery(table)
	if err != nil {
		return 0, nil, err
	}
	rows, err := conn.Query(ctx, query, key)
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

func decodeSignatureJSON(raw []byte, target any) error {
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
