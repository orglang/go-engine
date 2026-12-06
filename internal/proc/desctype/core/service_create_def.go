package core

import (
 "context"
 "errors"
 "fmt"
 "orglang/go-engine/internal/adt/descroot"
 identity "orglang/go-engine/internal/adt/identity/core"
 "orglang/go-engine/internal/adt/symbol"
 "orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootRef, name symbol.ADT, spec ExprSpec) (TypeRef, error) {
 exprRec, err := ConvertSpecToRec(spec)
 if err != nil { return TypeRef{}, err }
 if exprRec == nil { return TypeRef{}, fmt.Errorf("type Definition expression is empty") }
 var createdRef TypeRef
 err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
  if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil { return err }
  root, err := s.descRootRepo.GetRec(txCtx, conn, rootRef.DescID)
  if err != nil { return err }
  typeQN := descroot.TypeQN(root.DescNS, name)
  typeRec, err := s.typeRepo.GetTypeByQN(txCtx, conn, typeQN)
  if err != nil {
   if errors.Is(err, ErrTypeMissing) { return ErrTypeMissing }
   return err
  }
  if typeRec.DescID != rootRef.DescID { return fmt.Errorf("%w: %v belongs to another description", ErrTypeMissing, typeQN) }
  if typeRec.SigCK.IsEmpty() { return fmt.Errorf("%w: %v", ErrDecMissing, typeRec.TypeID) }
  if !typeRec.ExprCK.IsEmpty() { return fmt.Errorf("%w: %v", ErrDefAlreadyExists, typeRec.TypeID) }
  if err := s.exprRepo.AddExpr(txCtx, conn, spec); err != nil { return err }
  createdRef = TypeRef{RootRef:root.DescRef, TypeID:typeRec.TypeID}
  return s.defRepo.SaveDef(txCtx, conn, DefRec{TypeRef:createdRef, TypeQN:typeQN, ExprCK:exprRec.Key()})
 })
 if err != nil { return TypeRef{}, err }
 return createdRef, nil
}
