package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/adt/impvar"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
)

type bindRow struct {
	BindID string ` + "`db:"bind_id"`" + `
}

type varRow struct {
	ImporterDescID string `db:"importer_desc_id"`
	ImporteeDescID string `db:"importee_desc_id"`
	ImporteeDescNS string `db:"importee_desc_ns"`
	AliasQN        string `db:"alias_qn"`
}

type varDAO struct{}

func NewDao() impvar.Repo { return &varDAO{} }

func (dao *varDAO) GetVarByAliasQN(ctx context.Context, conn tx.Conn, aliasQN uniqsym.ADT) (impvar.Var, error) {
	row, err := db.QueryOne[varRow](ctx, conn, selectVarByAliasQNQuery, uniqsym.ConvertToString(aliasQN))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return impvar.Var{}, fmt.Errorf("%w: %s", impvar.ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
		}
		return impvar.Var{}, err
	}
	return rowToVar(row)
}

func (dao *varDAO) GetVarsByImporterID(ctx context.Context, conn tx.Conn, importerID identity.ADT) ([]impvar.Var, error) {
	rows, err := conn.Pgx.Query(ctx, selectVarsByImporterIDQuery, importerID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[varRow])
	if err != nil {
		return nil, err
	}
	result := make([]impvar.Var, 0, len(stored))
	for _, row := range stored {
		item, err := rowToVar(row)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (dao *varDAO) UpsertVars(ctx context.Context, conn tx.Conn, importerNS uniqsym.ADT, vars []impvar.Var) error {
	for _, item := range vars {
		aliasQN := importerNS.New(item.Spec.AliasName)
		if importerNS == (uniqsym.ADT{}) {
			aliasQN = uniqsym.New(item.Spec.AliasName)
		}
		binding, err := db.QueryOne[bindRow](ctx, conn, upsertImportBindingQuery,
			uniqsym.ConvertToString(aliasQN), identity.New().String(),
		)
		if err != nil {
			return err
		}
		_, err = conn.Pgx.Exec(ctx, upsertImportRecQuery,
			binding.BindID, item.Rec.ImporterID.String(), item.Rec.ImporteeID.String(),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func rowToVar(row varRow) (impvar.Var, error) {
	importerID, err := identity.ConvertFromString(row.ImporterDescID)
	if err != nil {
		return impvar.Var{}, fmt.Errorf("invalid importer Description identity: %w", err)
	}
	importeeID, err := identity.ConvertFromString(row.ImporteeDescID)
	if err != nil {
		return impvar.Var{}, fmt.Errorf("invalid importee Description identity: %w", err)
	}
	importeeNS, err := uniqsym.ConvertFromString(row.ImporteeDescNS)
	if err != nil {
		return impvar.Var{}, fmt.Errorf("invalid importee namespace: %w", err)
	}
	aliasQN, err := uniqsym.ConvertFromString(row.AliasQN)
	if err != nil {
		return impvar.Var{}, fmt.Errorf("invalid import alias: %w", err)
	}
	return impvar.Var{
		Spec: impvar.VarSpec{DescNS: importeeNS, AliasName: symbol.ADT(aliasQN.Sym())},
		Rec: impvar.VarRec{ImporterID: importerID, ImporteeID: importeeID},
	}, nil
}

var _ impvar.Repo = (*varDAO)(nil)
