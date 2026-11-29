import "../../any/type.tsp";
import "../../any/identifiers.tsp";
import "./expr.tsp";

namespace OrgLang.Pool.Type;

model DefSpec {
  type_name: Any.Symbol;

  expr: ExprSpec;
}

model DefSnap {
  ref: Any.TypeRef;
  expr: ExprSpec;
}
