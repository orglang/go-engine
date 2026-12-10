import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "./expr.tsp";
namespace OrgLang.Pool.Type;
model DefSpec {
  type_name: Any.Symbol;
  expr: ExprSpec;
}
model DefSnap {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  expr: ExprSpec;
}

/** Request to replace the current immutable Definition expression. */
model ModifyTypeDefinitionRequest {
  expr: ExprSpec;
}
