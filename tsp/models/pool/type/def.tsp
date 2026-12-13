import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../desc/type/expr.tsp";

namespace OrgLang.Pool.Type;

model DefSpec {
  type_name: Any.Symbol;
  expr: Desc.Type.ExprSpec;
}

model DefSnap {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  expr: Desc.Type.ExprSpec;
}

/** Request to replace the current immutable Definition expression. */
model ModifyDefReq {
  expr: Desc.Type.ExprSpec;
}
