import "../../any/type.tsp";
import "./expr.tsp";

namespace OrgLang.Proc.Type;

model DefSpec {
  /**
   * Local name within the owning Program's namespace.
   */
  type_name: string;
  type_expr: ExprSpec;
}

model DefSnap {
  ref: Any.TypeRef;
  spec: DefSpec;
}
