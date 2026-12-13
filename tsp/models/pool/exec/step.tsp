import "./expr.tsp";

namespace OrgLang.Pool.Exec;

model StepSpec {
  root_ref: Any.Exec.RootRef;
  pool_expr: ExprSpec;
}
