import "../../any/type.tsp";
import "./expr.tsp";

namespace OrgLang.Pool.Type;

model DefSpec {
  /**
   * Local name within the owning Program's namespace.
   */
  type_name: string;
  expr: ExprSpec;
}

model DefSnap {
  ref: Any.TypeRef;
  expr: ExprSpec;
}
