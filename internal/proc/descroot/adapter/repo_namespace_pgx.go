package adapter

import (
	"context"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (dao *daoPgx) UpdateDescNS(ctx context.Context, conn tx.Conn, root descroot.RootPtr, oldNamespace, namespace uniqsym.ADT) error {
	tag, err := conn.Pgx.Exec(ctx, updateRootNamespaceQuery, uniqsym.ConvertToString(oldNamespace), uniqsym.ConvertToString(namespace), root.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: Description %s", descroot.ErrDoesNotExist, root.DescID)
	}
	return nil
}

var _ descroot.Repo = (*daoPgx)(nil)
