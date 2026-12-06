package core

import (
 "context"
 identity "orglang/go-engine/internal/adt/identity/core"
 "orglang/go-engine/internal/lib/tx"
)

func (s *service) RetrieveDefByID(ctx context.Context, id identity.ADT) (DefRec, error) {
 return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefRec, error) {
  return s.defRepo.GetDefByRef(txCtx, conn, TypeRef{TypeID:id})
 })
}

func (s *service) RetrieveDefSpecByID(ctx context.Context, id identity.ADT) (DefSpec, error) {
 return tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (DefSpec, error) {
  rec, err := s.defRepo.GetDefByRef(txCtx, conn, TypeRef{TypeID:id})
  if err != nil { return DefSpec{}, err }
  expr, err := s.exprRepo.GetExprByCK(txCtx, conn, rec.ExprCK)
  if err != nil { return DefSpec{}, err }
  return DefSpec{TypeExpr:expr}, nil
 })
}
