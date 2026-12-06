package adapter

import (
 "context"
 "fmt"
 "github.com/jackc/pgx/v5"
 contkey "orglang/go-engine/internal/adt/contkey/core"
 "orglang/go-engine/internal/lib/entpgx"
 "orglang/go-engine/internal/lib/tx"
 "orglang/go-engine/internal/proc/ent"
 typeexprent "orglang/go-engine/internal/proc/ent/typeexpr"
 desctype "orglang/go-engine/internal/proc/desctype/core"
 desctype "orglang/go-engine/internal/proc/desctype/core"
)

func (r *RepoEnt) AddExpr(ctx context.Context, conn tx.Conn, spec desctype.ExprSpec) error {
 rec, err := desctype.ConvertSpecToRec(spec)
 if err != nil { return err }
 dto := dataFromExprRec(rec)
 builders := make([]*ent.TypeExprCreate, 0, len(dto.States))
 for _, state := range dto.States {
  builders = append(builders, r.client.TypeExpr.Create().SetID(state.ExprCK).SetSupExprCk(state.SupExprCK).SetKind(int16(state.K)).SetSpec(state.Spec))
 }
 return r.client.TypeExpr.CreateBulk(builders...).OnConflictColumns(typeexprent.FieldID).DoNothing().Exec(entpgx.WithConn(ctx, conn.Pgx))
}

func (r *RepoEnt) GetExprByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (desctype.ExprSpec, error) {
 rows, err := conn.Pgx.Query(ctx, selectTypeExprTree, int64(key))
 if err != nil { return nil, err }
 defer rows.Close()
 states, err := pgx.CollectRows(rows, pgx.RowToStructByName[State])
 if err != nil { return nil, err }
 if len(states)==0 { return nil, fmt.Errorf("type Definition expression %d does not exist", key) }
 rec, err := dataToExprRec(ExprRec{ExprCK:int64(key), States:states})
 if err != nil { return nil, err }
 return desctype.ConvertRecToSpec(rec), nil
}

const selectTypeExprTree = `
WITH RECURSIVE expr_tree AS (
 SELECT top.* FROM proc_type_exprs AS top WHERE top.expr_ck = $1
 UNION ALL
 SELECT sub.* FROM proc_type_exprs AS sub JOIN expr_tree AS sup ON sub.sup_expr_ck = sup.expr_ck
)
SELECT expr_ck, sup_expr_ck, kind, spec FROM expr_tree
`

var _ desctype.ExprRepo = (*RepoEnt)(nil)
