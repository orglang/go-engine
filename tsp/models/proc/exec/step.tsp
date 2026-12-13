import "./term/expr.tsp";

namespace OrgLang.Proc.Exec;

/** A process execution step carries an execution-scoped expression. */
model StepSpec {
  proc_expr: Term.ExprSpec;
}
