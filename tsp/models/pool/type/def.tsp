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
  desc_ref: Any.Desc.RootRef;
  expr: ExprSpec;
}

/** Request to replace the current immutable Definition expression. */
model ModifyTypeDefinitionRequest {
  expr: ExprSpec;
}
