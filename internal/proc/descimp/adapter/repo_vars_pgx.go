package adapter

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (dao *importDaoPgx) GetRecsByImporterPtr(ctx context.Context, conn tx.Conn, importer descroot.RootPtr) ([]descimp.VarRec, error) {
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

func (dao *importDaoPgx) UpsertRecs(ctx context.Context, conn tx.Conn, recs []descimp.VarRec) error {
	if len(recs) == 0 {
		return nil
	}
	importerID := recs[0].ImporterPtr.DescID
	for _, rec := range recs[1:] {
		if rec.ImporterPtr.DescID != importerID {
			return fmt.Errorf("imports belong to different Descriptions")
		}
	}
	for _, rec := range recs {
		tag, err := conn.Pgx.Exec(
			ctx,
			upsertVarRecQuery,
			uniqsym.ConvertToString(rec.AliasQN),
			rec.ImportID.String(),
			rec.ImporterPtr.DescID.String(),
			rec.ImporteePtr.DescID.String(),
			int64(rec.ImporteePtr.DescRN),
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("import alias %s conflicts with a non-import binding", uniqsym.ConvertToString(rec.AliasQN))
		}
	}
	return nil
}

func varRecRowToRec(row varRecRow) (descimp.VarRec, error) {
	importID, err := identity.ConvertFromString(row.ImportID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid import identity: %w", err)
	}
	importerID, err := identity.ConvertFromString(row.ImporterDescID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid importer Description identity: %w", err)
	}
	importeeID, err := identity.ConvertFromString(row.ImporteeDescID)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid importee Description identity: %w", err)
	}
	importeeNS, err := uniqsym.ConvertFromString(row.ImporteeDescNS)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid importee namespace: %w", err)
	}
	aliasQN, err := uniqsym.ConvertFromString(row.AliasQN)
	if err != nil {
		return descimp.VarRec{}, fmt.Errorf("invalid import alias: %w", err)
	}
	return descimp.VarRec{
		ImportID:    importID,
		ImporterPtr: descroot.RootPtr{DescID: importerID, DescRN: seqnum.ADT(row.ImporterDescRN)},
		ImporteePtr: descroot.RootPtr{DescID: importeeID, DescRN: seqnum.ADT(row.ImporteeDescRN)},
		DescNS:      importeeNS,
		AliasQN:     aliasQN,
	}, nil
}

var _ descimp.Repo = (*importDaoPgx)(nil)
