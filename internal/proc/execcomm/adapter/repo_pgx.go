package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	commactadapter "orglang/go-engine/internal/proc/commact/adapter"
	commact "orglang/go-engine/internal/proc/commact/core"
	"orglang/go-engine/internal/proc/execcomm/core"
)

type daoPgx struct{ log *slog.Logger }

func NewDaoPgx(log *slog.Logger) core.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

// for compilation purposes
func newRepo() core.Repo { return new(daoPgx) }

func (dao *daoPgx) ModifyRec(ctx context.Context, conn tx.Conn, mod core.CommMod) error {
	refAttr := slog.Any("comm_id", mod.CommID)
	var offsetNr *int64
	if mod.OffsetNr != nil && !mod.OffsetNr.IsEmpty() {
		value := int64(mod.OffsetNr.Get())
		offsetNr = &value
	}
	var actNr *int64
	if len(mod.Acts) > 0 {
		value := int64(mod.ProviderExecRN) + 1
		actNr = &value
	}
	if offsetNr != nil || actNr != nil {
		var offsetValue, actValue int64
		if offsetNr != nil {
			offsetValue = *offsetNr
		}
		if actNr != nil {
			actValue = *actNr
		}
		tag, err := conn.Pgx.Exec(ctx, updateCommRec,
			identity.ConvertToString(mod.CommID), offsetNr != nil, offsetValue, actNr != nil, actValue)
		if err != nil {
			dao.log.Error("Communication update failed", refAttr, slog.Any("error", err))
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("process communication missing: %v", mod.CommID)
		}
	}
	for _, act := range mod.Acts {
		dto, err := commactadapter.DataFromStepRec(act)
		if err != nil {
			return err
		}
		dto.ActNr = int64(mod.ProviderExecRN) + 1
		if _, err = conn.Pgx.Exec(ctx, insertActRec, dto.EvalID, dto.CommID, dto.ActNr, dto.ExecID, dto.ExecRN, dto.ChnlID, dto.K, dto.Expr); err != nil {
			dao.log.Error("Act insertion failed", slog.Any("act", act), slog.Any("error", err))
			return err
		}
	}
	return nil
}

func (dao *daoPgx) GetSnapByQry(ctx context.Context, conn tx.Conn, qry core.CommQry) (core.CommSnap, error) {
	commID := identity.ConvertToString(qry.CommID)
	query := selectSnap
	args := []any{commID}
	if qry.ChnlID != nil && !qry.ChnlID.IsEmpty() {
		query = selectSnapByChannel
		args = append(args, identity.ConvertToString(qry.ChnlID.Get()))
	}
	rows, err := conn.Pgx.Query(ctx, query, args...)
	if err != nil {
		dao.log.Error("Communication snapshot query failed", slog.Any("comm_id", qry.CommID), slog.Any("error", err))
		return core.CommSnap{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[commSnapRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return core.CommSnap{CommID: qry.CommID}, nil
	}
	if err != nil {
		dao.log.Error("Communication snapshot scan failed", slog.Any("comm_id", qry.CommID), slog.Any("error", err))
		return core.CommSnap{}, err
	}
	parsedCommID, err := identity.ConvertFromString(dto.CommID)
	if err != nil {
		return core.CommSnap{}, err
	}
	providerExecID, err := identity.ConvertFromString(dto.ProviderExecID)
	if err != nil {
		return core.CommSnap{}, err
	}
	snap := core.CommSnap{CommID: parsedCommID, ProviderExecID: providerExecID,
		ProviderExecRN: seqnum.ADT(dto.ProviderExecRN), OffsetNr: seqnum.ADT(dto.OffsetNr),
		Acts: make([]commact.ActRec, 0, len(dto.Acts))}
	for _, actDTO := range dto.Acts {
		act, err := commactadapter.DataToStepRec(actDTO)
		if err != nil {
			return core.CommSnap{}, err
		}
		snap.Acts = append(snap.Acts, act)
	}
	dao.log.Log(ctx, lf.LevelTrace, "Communication snapshot loaded", slog.Any("comm_id", qry.CommID))
	return snap, nil
}
