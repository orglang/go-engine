import "./term/expr.tsp";

namespace OrgLang.Pool.Exec;

/** A process execution step carries an execution-scoped expression. */
model StepSpec {
  exec_ref: Any.Exec.ExecRef;
  pool_expr: Term.ExprSpec;
}
