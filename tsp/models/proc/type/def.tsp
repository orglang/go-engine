import "../../any/type.tsp";
import "../../any/identifiers.tsp";
import "./expr.tsp";

namespace OrgLang.Proc.Type;

model DefSpec {
  type_name: Any.Symbol;

  type_expr: ExprSpec;
}

model DefSnap {
  ref: Any.TypeRef;
  spec: DefSpec;
}
