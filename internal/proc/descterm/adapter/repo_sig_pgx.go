package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

type sigLeafSpec struct {
	TypeID string `json:"type_id"`
	ExprCK int64  `json:"expr_ck"`
	ChnlPH string `json:"chnl_ph"`
}

type sigRootSpec struct {
	TermName   string  `json:"term_name"`
	ValExprCKs []int64 `json:"val_expr_cks"`
	ContExprCK int64   `json:"cont_expr_ck"`
}

type sigRow struct {
	ID   int64  `db:"sig_ck"`
	Kind int16  `db:"kind"`
	Spec []byte `db:"spec"`
}

func (r *RepoPgx) AddSig(ctx context.Context, conn tx.Conn, key contkey.ADT, rec termsig.SigRec) error {
	actualKey, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil {
		return err
	}
	if actualKey != key {
		return fmt.Errorf("sig key mismatch: got %d, want %d", key, actualKey)
	}

	batch := &pgx.Batch{}
	leafKeys := make([]int64, 0, len(rec.ValExprs)+1)
	expectedLeaves := make([]sigLeafSpec, 0, len(rec.ValExprs)+1)
	addLeaf := func(v termvar.VarRec) (int64, error) {
		leafKey, _, err := termsig.LeafContentKey(v)
		if err != nil {
			return 0, err
		}
		spec := sigLeafSpec{TypeID: v.TypeID.String(), ExprCK: int64(v.ExprCK), ChnlPH: string(v.ChnlPH)}
		raw, err := json.Marshal(spec)
		if err != nil {
			return 0, err
		}
		batch.Queue(insertTermSigNode, int64(leafKey), leafKind, string(raw))
		leafKeys = append(leafKeys, int64(leafKey))
		expectedLeaves = append(expectedLeaves, spec)
		return int64(leafKey), nil
	}
	values := make([]int64, len(rec.ValExprs))
	for i, value := range rec.ValExprs {
		values[i], err = addLeaf(value)
		if err != nil {
			return err
		}
	}
	contKey, err := addLeaf(rec.ContExpr)
	if err != nil {
		return err
	}
	sortSigKeys(values)
	rootRaw, err := json.Marshal(sigRootSpec{TermName: string(rec.TermName), ValExprCKs: values, ContExprCK: contKey})
	if err != nil {
		return err
	}
	batch.Queue(insertTermSigNode, int64(key), rootKind, string(rootRaw))

	results := conn.Pgx.SendBatch(ctx, batch)
	var batchErr error
	for range batch.Len() {
		if _, err := results.Exec(); err != nil {
			batchErr = errors.Join(batchErr, err)
			break
		}
	}
	if err := errors.Join(batchErr, results.Close()); err != nil {
		return err
	}

	allKeys := append(append([]int64(nil), leafKeys...), int64(key))
	rows, err := conn.Pgx.Query(ctx, selectTermSigNodes, allKeys)
	if err != nil {
		return err
	}
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[sigRow])
	if err != nil {
		return err
	}
	storedByKey := make(map[int64]sigRow, len(stored))
	for _, node := range stored {
		storedByKey[node.ID] = node
	}
	for i, leafKey := range leafKeys {
		node, ok := storedByKey[leafKey]
		if !ok || node.Kind != leafKind {
			return fmt.Errorf("sig leaf content conflict at key %d", leafKey)
		}
		var actual sigLeafSpec
		if err := decodeSigJSON(node.Spec, &actual); err != nil || actual != expectedLeaves[i] {
			return fmt.Errorf("sig leaf content conflict at key %d", leafKey)
		}
	}
	root, ok := storedByKey[int64(key)]
	if !ok || root.Kind != rootKind {
		return fmt.Errorf("sig root content conflict at key %d", key)
	}
	var actualRoot sigRootSpec
	if err := decodeSigJSON(root.Spec, &actualRoot); err != nil ||
		actualRoot.TermName != string(rec.TermName) ||
		actualRoot.ContExprCK != contKey ||
		!equalSigKeys(actualRoot.ValExprCKs, values) {
		return fmt.Errorf("sig root content conflict at key %d", key)
	}
	return nil
}

func (r *RepoPgx) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	rows, err := conn.Pgx.Query(ctx, selectTermSigRoot, int64(key))
	if err != nil {
		return termsig.SigRec{}, err
	}
	rootRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[sigRow])
	if err != nil {
		return termsig.SigRec{}, err
	}
	if len(rootRows) == 0 {
		return termsig.SigRec{}, fmt.Errorf("signature %d does not exist", key)
	}
	rootNode := rootRows[0]
	if rootNode.Kind != rootKind {
		return termsig.SigRec{}, fmt.Errorf("sig %d is not a root node", key)
	}
	var root sigRootSpec
	if err := decodeSigJSON(rootNode.Spec, &root); err != nil {
		return termsig.SigRec{}, err
	}
	if root.TermName == "" || root.ValExprCKs == nil || root.ContExprCK == 0 {
		return termsig.SigRec{}, fmt.Errorf("malformed sig root %d", key)
	}
	childKeys := append(append([]int64(nil), root.ValExprCKs...), root.ContExprCK)
	rows, err = conn.Pgx.Query(ctx, selectTermSigNodes, childKeys)
	if err != nil {
		return termsig.SigRec{}, err
	}
	nodes, err := pgx.CollectRows(rows, pgx.RowToStructByName[sigRow])
	if err != nil {
		return termsig.SigRec{}, err
	}
	nodesByKey := make(map[int64]sigRow, len(nodes))
	for _, node := range nodes {
		nodesByKey[node.ID] = node
	}
	readLeaf := func(leafKey int64) (termvar.VarRec, error) {
		node, ok := nodesByKey[leafKey]
		if !ok {
			return termvar.VarRec{}, fmt.Errorf("sig child %d not found", leafKey)
		}
		if node.Kind != leafKind {
			return termvar.VarRec{}, fmt.Errorf("sig child %d is not a leaf", leafKey)
		}
		var spec sigLeafSpec
		if err := decodeSigJSON(node.Spec, &spec); err != nil {
			return termvar.VarRec{}, err
		}
		id, err := identity.ConvertFromString(spec.TypeID)
		if err != nil {
			return termvar.VarRec{}, err
		}
		rec := termvar.VarRec{TypeID: id, ExprCK: contkey.ADT(spec.ExprCK), ChnlPH: symbol.ADT(spec.ChnlPH)}
		actual, _, err := termsig.LeafContentKey(rec)
		if err != nil {
			return termvar.VarRec{}, err
		}
		if int64(actual) != leafKey {
			return termvar.VarRec{}, fmt.Errorf("sig leaf key mismatch at %d", leafKey)
		}
		return rec, nil
	}
	for i := 1; i < len(root.ValExprCKs); i++ {
		if root.ValExprCKs[i-1] >= root.ValExprCKs[i] {
			return termsig.SigRec{}, errors.New("sig value leaf keys are not canonical")
		}
	}
	values := make([]termvar.VarRec, len(root.ValExprCKs))
	for i, leafKey := range root.ValExprCKs {
		values[i], err = readLeaf(leafKey)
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
		return termsig.SigRec{}, fmt.Errorf("sig root key mismatch: got %d, want %d", actualKey, key)
	}
	return actual, nil
}

func sortSigKeys(values []int64) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func equalSigKeys(a, b []int64) bool {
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

func decodeSigJSON(raw []byte, target any) error {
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

var _ descterm.SigRepo = (*RepoPgx)(nil)
