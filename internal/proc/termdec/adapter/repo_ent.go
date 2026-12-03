package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf\n\t"orglang/go-engine/internal/lib/tx\n\t"orglang/go-engine/internal/proc/ent"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)
type daoEnt struct {
	client *ent.Client
	log    *slog.Logger
}

func NewDaoEnt(client *ent.Client, log *slog.Logger) termdec.Repo {
	return &daoEnt{client: client, log: log}
}

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec termdec.DecRec, sig termsig.SigRec) error {
	key, _, err := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
	if err != nil {
		return err
	}
	if rec.SigCK != key {
		return errors.New("declaration signature key mismatch")
	}
	if err := insertSignature(ctx, conn, rec.SigCK, sig); err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO proc_desc_terms (term_id,desc_id,sig_ck) VALUES ($1,$2,$3)`, rec.TermID.String(), rec.DescRef.DescID.String(), int64(rec.SigCK))
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `INSERT INTO proc_desc_binds (desc_qn,desc_id,kind) VALUES ($1,$2,2)`, uniqsym.ConvertToString(rec.TermQN), rec.TermID.String())
	if err != nil {
		if ok, e := classifyPGError(err, termdec.ErrAlreadyExists); ok {
			return e
		}
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "term declaration insertion succeeded", slog.Any("termID", rec.TermID), slog.Any("sigCK", rec.SigCK))
	return nil
}
func (dao *daoEnt) GetSnap(ctx context.Context, conn tx.Conn, id identity.ADT) (termdec.DecSnap, error) {
	rows, err := conn.Pgx.Query(ctx, selectByID, id.String())
	if err != nil {
		return termdec.DecSnap{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DecRec])
	if err != nil {
		return termdec.DecSnap{}, err
	}
	sig, err := dao.GetSigByCK(ctx, conn, contkey.ADT(dto.SigCK))
	if err != nil {
		return termdec.DecSnap{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return termdec.DecSnap{}, err
	}
	termID, err := identity.ConvertFromString(dto.TermID)
	if err != nil {
		return termdec.DecSnap{}, err
	}
	return termdec.DecSnap{TermID: termID, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, LiabVar: sig.ContExpr, AssetVars: sig.ValExprs}, nil
}
func (dao *daoEnt) SelectEnv(ctx context.Context, conn tx.Conn, ids []identity.ADT) (map[identity.ADT]termdec.DecRec, error) {
	recs, err := dao.GetRecs(ctx, conn, ids)
	if err != nil {
		return nil, err
	}
	env := make(map[identity.ADT]termdec.DecRec, len(recs))
	for _, rec := range recs {
		env[rec.TermID] = rec
	}
	return env, nil
}
func (dao *daoEnt) GetRecs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]termdec.DecRec, error) {
	recs := make([]termdec.DecRec, 0, len(ids))
	for _, id := range ids {
		if id.IsEmpty() {
			return nil, identity.ErrEmpty
		}
		rows, err := conn.Pgx.Query(ctx, selectByID, id.String())
		if err != nil {
			return nil, err
		}
		dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DecRec])
		rows.Close()
		if err != nil {
			return nil, err
		}
		termID, err := identity.ConvertFromString(dto.TermID)
		if err != nil {
			return nil, err
		}
		descID, err := identity.ConvertFromString(dto.DescID)
		if err != nil {
			return nil, err
		}
		recs = append(recs, termdec.DecRec{TermID: termID, DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(dto.DescRN)}, SigCK: contkey.ADT(dto.SigCK)})
	}
	return recs, nil
}
func (dao *daoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	return selectSignature(ctx, conn, key)
}
func (dao *daoEnt) GetQNByID(ctx context.Context, conn tx.Conn, id identity.ADT) (uniqsym.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT desc_qn FROM proc_desc_binds WHERE desc_id=$1`, id.String())
	if err != nil {
		return uniqsym.ADT{}, err
	}
	defer rows.Close()
	qn, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[string])
	if err != nil {
		return uniqsym.ADT{}, err
	}
	return uniqsym.ConvertFromString(qn)
}
func (dao *daoEnt) GetIDs(ctx context.Context, conn tx.Conn) ([]identity.ADT, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT term_id FROM proc_desc_terms`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	ids := make([]identity.ADT, len(values))
	for i, v := range values {
		ids[i], err = identity.ConvertFromString(v)
		if err != nil {
			return nil, err
		}
	}
	return ids, nil
}

const selectByID = `SELECT d.term_id,d.desc_id,r.desc_rn,d.sig_ck FROM proc_desc_terms d JOIN proc_desc_roots r ON r.desc_id=d.desc_id WHERE d.term_id=$1`

func classifyPGError(err error, alreadyExists error) (bool, error) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false, err
	}
	if pgErr.Code == "23505" {
		return true, fmt.Errorf("%w: %s", alreadyExists, pgErr.ConstraintName)
	}
	return false, err
}

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

const selectSignatureQuery = `SELECT kind,spec FROM proc_term_sigs WHERE sig_ck=$1`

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

func insertSignature(ctx context.Context, conn tx.Conn, key contkey.ADT, rec termsig.SigRec) error {
	actualKey, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil {
		return err
	}
	if actualKey != key {
		return fmt.Errorf("signature key mismatch: got %d, want %d", key, actualKey)
	}
	const insert = `INSERT INTO proc_term_sigs (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING`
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
		kind, stored, e := selectSignatureRow(ctx, conn.Pgx, selectSignatureQuery, int64(k))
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
	kind, stored, err := selectSignatureRow(ctx, conn.Pgx, selectSignatureQuery, int64(key))
	if err != nil {
		return err
	}
	var actual signatureRootSpec
	if kind != rootKind || decodeSignatureJSON(stored, &actual) != nil || actual.TermName != string(rec.TermName) || actual.ContExprCK != contKey || !equalSignatureKeys(actual.ValExprCKs, values) {
		return fmt.Errorf("signature root content conflict at key %d", key)
	}
	return nil
}

func selectSignature(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	kind, raw, err := selectSignatureRow(ctx, conn.Pgx, selectSignatureQuery, int64(key))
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
		leafKindDB, data, e := selectSignatureRow(ctx, conn.Pgx, selectSignatureQuery, k)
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

func selectSignatureRow(ctx context.Context, conn signatureDBTX, query string, key int64) (int16, []byte, error) {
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

var _ termdec.Repo = (*daoEnt)(nil)
