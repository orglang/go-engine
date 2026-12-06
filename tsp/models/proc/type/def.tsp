import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "./expr.tsp";
namespace OrgLang.Proc.Type;
model DefSpec {
  type_name: Any.Symbol;
  type_expr: ExprSpec;
}
model DefSnap {
  type_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
  spec: DefSpec;
}

/** Request to replace the current immutable Definition expression. */
model ModifyTypeDefinitionRequest {
  type_expr: ExprSpec;
}
