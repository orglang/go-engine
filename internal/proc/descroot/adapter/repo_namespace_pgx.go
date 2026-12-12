package adapter

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (dao *daoPgx) UpdateNS(ctx context.Context, conn tx.Conn, oldNS, newNS uniqsym.ADT) error {
	tag, err := conn.Pgx.Exec(ctx, updateRootNamespaceQuery, uniqsym.ConvertToString(oldNS), uniqsym.ConvertToString(newNS))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: Description %s", descroot.ErrDoesNotExist, uniqsym.ConvertToString(oldNS))
	}
	return nil
}

var _ descroot.Repo = (*daoPgx)(nil)
