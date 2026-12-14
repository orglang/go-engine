import "../../../any/identifiers.tsp";
import "../../../any/pattern/expr.tsp";
import "../../../any/data/expr.tsp";

namespace OrgLang.Proc.Exec.Term;

/** Process execution term expression. Exactly one variant is serialized inline with its kind discriminator. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  close: CloseSpec,
  wait: WaitSpec,
  send: SendSpec,
  recv: RecvSpec,
  data: DataSpec,
  case: CaseSpec,
  link: LinkSpec,
  fwd: FwdSpec,
  call: CallSpec,
}

model CloseSpec {
  comm_ph: Any.Symbol;
}
model WaitSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model SendSpec {
  comm_ph: Any.Symbol;
  val_ph: Any.Symbol;
}
model RecvSpec {
  comm_ph: Any.Symbol;
  bind_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model DataSpec {
  comm_ph: Any.Symbol;
  data_expr: Any.Data.ExprSpec;
}
model CaseSpec {
  comm_ph: Any.Symbol;
  match_exprs: MatchSpec[];
}
model MatchSpec {
  pat_expr: Any.Pattern.ExprSpec;
  cont_expr: ExprSpec;
}
model LinkSpec {
  proc_qn: Any.Uniqsym;
  x: Any.Symbol;
  ys: Any.Symbol[];
}
model FwdSpec {
  comm_ph: Any.Symbol;
  cont_ph: Any.Symbol;
}
model CallSpec {
  bind_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  val_phs: Any.Symbol[];
  cont_expr: ExprSpec;
}
