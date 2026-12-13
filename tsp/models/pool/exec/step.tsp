import "./term/expr.tsp";

namespace OrgLang.Pool.Exec;

/** A process execution step carries an execution-scoped expression. */
model StepSpec {
  root_ref: Any.Exec.RootRef;
  pool_expr: Term.ExprSpec;
}
