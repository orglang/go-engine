import "../../any/prog/root.tsp";
import "./expr.tsp";

namespace OrgLang.Proc.Type;

model DefSpec {
  type_name: string;
  type_expr: ExprSpec;
}

model DefSnap {
  type_id: string;
  prog_ref: Any.Prog.RootRef;
  spec: DefSpec;
}
