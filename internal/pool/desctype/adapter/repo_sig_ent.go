package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

type sigRow struct {
	Kind int16  `db:"kind"`
	Spec []byte `db:"spec"`
}

type sigPayload struct {
	TypeName string   `json:"type_name"`
	Vars     []string `json:"vars"`
}

func (r *repoEnt) AddSig(ctx context.Context, conn tx.Conn, key contkey.ADT, rec typesig.SigRec) error {
	actual, _, err := typesig.ContentKey(rec.TypeName, rec.Vars)
	if err != nil {
		return err
	}
	if actual != key {
		return fmt.Errorf("type signature key mismatch: got %d, want %d", key, actual)
	}
	names := make([]string, len(rec.Vars))
	for i, variable := range rec.Vars {
		names[i] = string(variable.Name)
	}
	slices.Sort(names)
	payload, err := json.Marshal(sigPayload{TypeName: string(rec.TypeName), Vars: names})
	if err != nil {
		return err
	}
	_, err = conn.Pgx.Exec(ctx, `
INSERT INTO pool_type_sigs (sig_ck, kind, spec)
VALUES ($1, 1, $2::jsonb)
ON CONFLICT (sig_ck) DO NOTHING
`, int64(key), payload)
	if err != nil {
		return err
	}
	rows, err := conn.Pgx.Query(ctx, `SELECT kind, spec FROM pool_type_sigs WHERE sig_ck = $1`, int64(key))
	if err != nil {
		return err
	}
	defer rows.Close()
	stored, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[sigRow])
	if err != nil {
		return err
	}
	if stored.Kind != 1 || !bytes.Equal(normalizeJSON(stored.Spec), normalizeJSON(payload)) {
		return fmt.Errorf("type signature content conflict at key %d", key)
	}
	return nil
}

func (r *repoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (typesig.SigRec, error) {
	rows, err := conn.Pgx.Query(ctx, `SELECT kind, spec FROM pool_type_sigs WHERE sig_ck = $1`, int64(key))
	if err != nil {
		return typesig.SigRec{}, err
	}
	defer rows.Close()
	stored, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[sigRow])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return typesig.SigRec{}, fmt.Errorf("type signature %d does not exist", key)
		}
		return typesig.SigRec{}, err
	}
	if stored.Kind != 1 {
		return typesig.SigRec{}, fmt.Errorf("type signature %d is not a root record", key)
	}
	var payload sigPayload
	if err := json.Unmarshal(stored.Spec, &payload); err != nil {
		return typesig.SigRec{}, err
	}
	vars := make([]typevar.VarRec, len(payload.Vars))
	for i, name := range payload.Vars {
		vars[i] = typevar.VarRec{Name: symbol.ADT(name)}
	}
	rec, err := typesig.NewSigRec(symbol.ADT(payload.TypeName), vars)
	if err != nil {
		return typesig.SigRec{}, err
	}
	actual, _, err := typesig.ContentKey(rec.TypeName, rec.Vars)
	if err != nil {
		return typesig.SigRec{}, err
	}
	if actual != key {
		return typesig.SigRec{}, fmt.Errorf("type signature key mismatch: stored %d, calculated %d", key, actual)
	}
	return rec, nil
}

func normalizeJSON(raw []byte) []byte {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return raw
	}
	normalized, err := json.Marshal(value)
	if err != nil {
		return raw
	}
	return normalized
}

var _ desctype.SigRepo = (*repoEnt)(nil)
