import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../desc/type/expr.tsp";

namespace OrgLang.Proc.Type;

model DefSpec {
  type_name: Any.Symbol;
  type_expr: Desc.Type.ExprSpec;
}

model DefSnap {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  spec: DefSpec;
}

/** Request to replace the current immutable Definition expression. */
model ModifyDefReq {
  type_expr: Desc.Type.ExprSpec;
}
