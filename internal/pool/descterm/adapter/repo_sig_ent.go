package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"entgo.io/ent/dialect/sql/jsontext"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	"orglang/go-engine/internal/pool/ent"
	enttermsig "orglang/go-engine/internal/pool/ent/termsig"
)

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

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

func (r *repoEnt) AddSig(ctx context.Context, conn tx.Conn, key contkey.ADT, rec termsig.SigRec) error {
	actualKey, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil {
		return err
	}
	if actualKey != key {
		return fmt.Errorf("signature key mismatch: got %d, want %d", key, actualKey)
	}
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	builders := make([]*ent.TermSigCreate, 0, len(rec.ValExprs)+2)
	leafKeys := make([]int64, 0, len(rec.ValExprs)+1)
	addLeaf := func(v termvar.VarRec) (int64, error) {
		leafKey, _, err := termsig.LeafContentKey(v)
		if err != nil {
			return 0, err
		}
		spec := signatureLeafSpec{TypeID: v.TypeID.String(), ExprCK: int64(v.ExprCK), ChnlPH: string(v.ChnlPH)}
		raw, err := json.Marshal(spec)
		if err != nil {
			return 0, err
		}
		builders = append(builders, r.client.TermSig.Create().
			SetID(int64(leafKey)).
			SetKind(leafKind).
			SetSpec(jsontext.Value(raw)))
		leafKeys = append(leafKeys, int64(leafKey))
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
	sortSignatureKeys(values)
	rootRaw, err := json.Marshal(signatureRootSpec{
		TermName: string(rec.TermName), ValExprCKs: values, ContExprCK: contKey,
	})
	if err != nil {
		return err
	}
	builders = append(builders, r.client.TermSig.Create().
		SetID(int64(key)).
		SetKind(rootKind).
		SetSpec(jsontext.Value(rootRaw)))
	if err := r.client.TermSig.CreateBulk(builders...).
		OnConflictColumns(enttermsig.FieldID).
		DoNothing().
		Exec(ctx); err != nil {
		return err
	}

	allKeys := append(leafKeys, int64(key))
	stored, err := r.client.TermSig.Query().Where(enttermsig.IDIn(allKeys...)).All(ctx)
	if err != nil {
		return err
	}
	storedByKey := make(map[int64]*ent.TermSig, len(stored))
	for _, node := range stored {
		storedByKey[node.ID] = node
	}
	for i, leafKey := range leafKeys {
		node := storedByKey[leafKey]
		if node == nil || node.Kind != leafKind {
			return fmt.Errorf("signature leaf content conflict at key %d", leafKey)
		}
		var expected signatureLeafSpec
		if err := json.Unmarshal([]byte(builders[i].Mutation().Spec()), &expected); err != nil {
			return err
		}
		var actual signatureLeafSpec
		if err := decodeSignatureJSON([]byte(node.Spec), &actual); err != nil || actual != expected {
			return fmt.Errorf("signature leaf content conflict at key %d", leafKey)
		}
	}
	root := storedByKey[int64(key)]
	if root == nil || root.Kind != rootKind {
		return fmt.Errorf("signature root content conflict at key %d", key)
	}
	var actualRoot signatureRootSpec
	if err := decodeSignatureJSON([]byte(root.Spec), &actualRoot); err != nil ||
		actualRoot.TermName != string(rec.TermName) ||
		actualRoot.ContExprCK != contKey ||
		!equalSignatureKeys(actualRoot.ValExprCKs, values) {
		return fmt.Errorf("signature root content conflict at key %d", key)
	}
	return nil
}

func (r *repoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	rootNode, err := r.client.TermSig.Query().Where(enttermsig.ID(int64(key))).Only(ctx)
	if err != nil {
		return termsig.SigRec{}, err
	}
	if rootNode.Kind != rootKind {
		return termsig.SigRec{}, fmt.Errorf("signature %d is not a root node", key)
	}
	var root signatureRootSpec
	if err := decodeSignatureJSON([]byte(rootNode.Spec), &root); err != nil {
		return termsig.SigRec{}, err
	}
	if root.TermName == "" || root.ValExprCKs == nil || root.ContExprCK == 0 {
		return termsig.SigRec{}, fmt.Errorf("malformed signature root %d", key)
	}
	childKeys := append(append([]int64(nil), root.ValExprCKs...), root.ContExprCK)
	nodes, err := r.client.TermSig.Query().Where(enttermsig.IDIn(childKeys...)).All(ctx)
	if err != nil {
		return termsig.SigRec{}, err
	}
	nodesByKey := make(map[int64]*ent.TermSig, len(nodes))
	for _, node := range nodes {
		nodesByKey[node.ID] = node
	}
	readLeaf := func(leafKey int64) (termvar.VarRec, error) {
		node := nodesByKey[leafKey]
		if node == nil {
			return termvar.VarRec{}, fmt.Errorf("signature child %d: %w", leafKey, ent.ErrNotFound)
		}
		if node.Kind != leafKind {
			return termvar.VarRec{}, fmt.Errorf("signature child %d is not a leaf", leafKey)
		}
		var spec signatureLeafSpec
		if err := decodeSignatureJSON([]byte(node.Spec), &spec); err != nil {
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
			return termvar.VarRec{}, fmt.Errorf("signature leaf key mismatch at %d", leafKey)
		}
		return rec, nil
	}
	for i := 1; i < len(root.ValExprCKs); i++ {
		if root.ValExprCKs[i-1] >= root.ValExprCKs[i] {
			return termsig.SigRec{}, errors.New("signature value leaf keys are not canonical")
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
	actualKey, err := termsig.ContentKey(actual.TermName, actual.ValExprs, actual.ContExpr)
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

var _ descterm.SigRepo = (*repoEnt)(nil)
