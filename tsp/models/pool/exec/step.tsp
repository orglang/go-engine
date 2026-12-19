import "./term/expr.tsp";

namespace OrgLang.Pool.Exec;

/** A pool execution step targets one specific Evaluation. */
model StepSpec {
  eval_ptr: Any.Exec.EvalPtr;
  pool_expr: Term.ExprSpec;
}
