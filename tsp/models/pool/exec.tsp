import "../any/exec/root.tsp";
import "./term/expr.tsp";

namespace OrgLang.Pool.Exec;

model ExecSnap {
  root_ref: Any.Exec.RootRef;
}

model StepSpec {
  root_ref: Any.Exec.RootRef;
  pool_expr: Term.ExprSpec;
}
