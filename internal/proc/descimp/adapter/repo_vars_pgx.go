package adapter

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type varRecRow struct {
	ImportID string `db:"import_id"`
	ImporterDescID string `db:"importer_desc_id"`
	ImporterDescRN int64 `db:"importer_desc_rn"`
	ImporteeDescID string `db:"importee_desc_id"`
	ImporteeDescRN int64 `db:"importee_desc_rn"`
	ImporteeDescNS string `db:"importee_desc_ns"`
	AliasQN string `db:"alias_qn"`
}

func (dao *importDaoPgx) GetVarRecsByImporter(ctx context.Context, conn tx.Conn, importer descroot.RootPtr) ([]descimp.VarRec, error) {
	rows, err := conn.Pgx.Query(ctx, selectVarRecsByImporterQuery, importer.DescID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[varRecRow])
	if err != nil {
		return nil, err
	}
	result := make([]descimp.VarRec, 0, len(stored))
	for _, row := range stored {
		rec, err := varRecRowToRec(row)
		if err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	return result, nil
}

func (dao *importDaoPgx) ReplaceVarRecs(ctx context.Context, conn tx.Conn, importer descroot.RootPtr, recs []descimp.VarRec) error {
	if _, err := conn.Pgx.Exec(ctx, replaceVarRecsByImporterQuery, importer.DescID.String()); err != nil {
		return err
	}
	for _, rec := range recs {
		if rec.ImporterPtr.DescID != importer.DescID {
			return fmt.Errorf("import %s belongs to another Description", rec.ImportID)
		}
		if err := dao.AddVarRec(ctx, conn, rec); err != nil {
			return err
		}
	}
	return nil
}

func varRecRowToRec(row varRecRow) (descimp.VarRec, error) {
	importID, err := identity.ConvertFromString(row.ImportID)
	if err != nil { return descimp.VarRec{}, fmt.Errorf("invalid import identity: %w", err) }
	importerID, err := identity.ConvertFromString(row.ImporterDescID)
	if err != nil { return descimp.VarRec{}, fmt.Errorf("invalid importer Description identity: %w", err) }
	importeeID, err := identity.ConvertFromString(row.ImporteeDescID)
	if err != nil { return descimp.VarRec{}, fmt.Errorf("invalid importee Description identity: %w", err) }
	importeeNS, err := uniqsym.ConvertFromString(row.ImporteeDescNS)
	if err != nil { return descimp.VarRec{}, fmt.Errorf("invalid importee namespace: %w", err) }
	aliasQN, err := uniqsym.ConvertFromString(row.AliasQN)
	if err != nil { return descimp.VarRec{}, fmt.Errorf("invalid import alias: %w", err) }
	return descimp.VarRec{
		ImportID: importID,
		ImporterPtr: descroot.RootPtr{DescID: importerID, DescRN: seqnum.ADT(row.ImporterDescRN)},
		ImporteePtr: descroot.RootPtr{DescID: importeeID, DescRN: seqnum.ADT(row.ImporteeDescRN)},
		DescNS: importeeNS,
		AliasQN: aliasQN,
	}, nil
}

var _ descimp.Repo = (*importDaoPgx)(nil)
