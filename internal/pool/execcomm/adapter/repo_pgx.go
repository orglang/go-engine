package adapter

import (
	"context"
	"database/sql"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	commactadapter "orglang/go-engine/internal/pool/commact/adapter"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
)

type daoPgx struct {
	log *slog.Logger
}

func NewDaoPgx(log *slog.Logger) execcomm.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

// for compilation purposes
func newRepo() execcomm.Repo { return new(daoPgx) }

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec execcomm.CommRec) error {
	dto := DataFromRec(rec)
	refAttr := slog.Any("comm_id", rec.CommID)
	_, err := conn.Pgx.Exec(ctx, insertCommRec,
		dto.CommID, dto.ProviderExecID, dto.ProviderExecRN, dto.ProviderEvalID,
		dto.ClientExecID, dto.ClientExecRN, dto.ClientEvalID, dto.OffsetNr, dto.ActNr,
	)
	if err != nil {
		dao.log.Error("Communication insertion failed", refAttr, slog.Any("error", err))
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "Communication insertion succeeded", refAttr)
	return nil
}

func (dao *daoPgx) ModifyRec(ctx context.Context, conn tx.Conn, mod execcomm.CommMod) error {
	refAttr := slog.Any("comm_id", mod.CommID)
	if (mod.OffsetNr != nil && !mod.OffsetNr.IsEmpty()) || len(mod.Acts) > 0 {
		dto := DataFromMod(mod)
		if len(mod.Acts) > 0 {
			// The provider CAS advances exec_rn once per operation; ActNr follows it.
			dto.ActNr = sql.Null[int64]{V: int64(mod.ProviderExecRN) + 1, Valid: true}
		}
		tag, err := conn.Pgx.Exec(ctx, updateCommRec,
			dto.CommID,
			dto.OffsetNr.Valid, dto.OffsetNr.V,
			dto.ActNr.Valid, dto.ActNr.V,
		)
		if err != nil {
			dao.log.Error("Communication update failed", refAttr, slog.Any("error", err))
			return err
		}
		if tag.RowsAffected() == 0 {
			return execcomm.ErrMissingComm(mod.CommID)
		}
	}

	for _, act := range mod.Acts {
		dto := commactadapter.DataFromStepRec(act)
		dto.ActNr = int64(mod.ProviderExecRN) + 1
		_, err := conn.Pgx.Exec(ctx, insertActRec,
			dto.EvalID, dto.CommID, dto.ActNr, dto.ExecID, dto.ExecRN, dto.ChnlID, dto.K, dto.Expr,
		)
		if err != nil {
			dao.log.Error("Act insertion failed", refAttr, slog.Any("error", err))
			return err
		}
	}

	dao.log.Log(ctx, lf.LevelTrace, "Communication modification succeeded", refAttr)
	return nil
}

func (dao *daoPgx) GetSnapByQry(ctx context.Context, conn tx.Conn, qry execcomm.CommQry) (execcomm.CommSnap, error) {
	refAttr := slog.Any("comm_id", qry.CommID)
	qryDTO := DataFromQry(qry)
	querySQL := selectSnap
	args := []any{qryDTO.CommID}
	if qryDTO.ChnlID.Valid {
		querySQL = selectSnapByChannel
		args = append(args, qryDTO.ChnlID.V)
	}
	dao.log.Log(ctx, lf.LevelTrace, "Communication snapshot selection started", slog.Any("qry", qryDTO))
	rows, err := conn.Pgx.Query(ctx, querySQL, args...)
	if err != nil {
		dao.log.Error("Communication snapshot query failed", refAttr, slog.Any("error", err))
		return execcomm.CommSnap{}, err
	}
	defer rows.Close()

	snapDTO, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[commSnapRow])
	if err != nil {
		dao.log.Error("Communication snapshot scan failed", refAttr, slog.Any("error", err))
		return execcomm.CommSnap{}, err
	}
	snap, err := DataToSnap(snapDTO)
	if err != nil {
		dao.log.Error("Communication snapshot conversion failed", refAttr, slog.Any("error", err))
		return execcomm.CommSnap{}, err
	}
	providerExecID, err := identity.ConvertFromString(snapDTO.ProviderExecID)
	if err != nil {
		return execcomm.CommSnap{}, err
	}
	snap.ProviderExecID = providerExecID
	snap.ProviderExecRN = seqnum.ADT(snapDTO.ProviderExecRN)
	dao.log.Log(ctx, lf.LevelTrace, "Communication snapshot loaded", slog.Any("dto", snapDTO))
	return snap, nil
}
