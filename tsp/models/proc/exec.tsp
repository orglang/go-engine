import "../any/exec/root.tsp";
import "./term/expr.tsp";

namespace OrgLang.Proc.Exec;

model ExecSnap {
  root_ref: Any.Exec.RootRef;
}

model StepSpec {
  proc_expr: Term.ExprSpec;
}
