import "../desc/term/expr.tsp";
import "../../any/exec/root.tsp";
import "../../any/identifiers.tsp";

namespace OrgLang.Proc.Exec;

/** Aggregate mutation request; the target Execution is supplied by the route, never the body. */
model DriveExecReq {
  decl?: Any.Exec.DeclSpec;
  evals?: EvalSpec[];
  exchs?: Any.Exec.ExchSpec[];
}

/** Initialize or append a Step to one Evaluation. */
model EvalSpec {
  eval_id: Any.Identity;
  init_spec?: InitSpec;
  step?: DriveExecStepSpec;
}

/** Initialize an Evaluation from a Term and its Exchange references. */
model InitSpec {
  term_qn: Any.Uniqsym;
  liab_name: Any.Symbol;
  asset_qns: Any.Uniqsym[];
}

/** Append a Process execution expression to an Evaluation. */
model DriveExecStepSpec {
  act_expr: Desc.Term.ExprSpec;
}

/** Result of creating or driving an Execution. */
model DriveExecRes {
  exec_ptr: Any.Exec.RootPtr;
  eval_ids: Any.Identity[];
}
