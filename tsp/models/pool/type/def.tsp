import "../../any/prog/root.tsp";
import "./expr.tsp";

namespace OrgLang.Pool.Type;

model DefSpec {
  type_name: string;
  expr: ExprSpec;
}

model DefSnap {
  type_id: string;
  prog_ref: Any.Prog.RootRef;
  expr: ExprSpec;
}
