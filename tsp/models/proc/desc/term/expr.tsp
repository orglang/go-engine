import "../../../any/identifiers.tsp";
import "../../../any/pattern/expr.tsp";
import "../../../any/data/expr.tsp";

namespace OrgLang.Proc.Desc.Term;

/** Declarative process term expression persisted in a Description. */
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
  spawn: SpawnSpec,
  acquire: AcquireSpec,
  accept: AcceptSpec,
  detach: DetachSpec,
  release: ReleaseSpec,
}

model CloseSpec {
  cont_ph: Any.Symbol;
}
model WaitSpec {
  cont_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model SendSpec {
  comm_ph: Any.Symbol;
  val_ph: Any.Symbol;
}
model RecvSpec {
  comm_ph: Any.Symbol;
  new_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model DataSpec {
  comm_ph: Any.Symbol;
  data_expr: Any.Data.ExprSpec;
  cont_expr: ExprSpec;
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
  comm_ph: Any.Symbol;
  new_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  val_phs: Any.Symbol[];
  cont_expr: ExprSpec;
}
model SpawnSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  new_phs: Any.Symbol[];
  cont_expr: ExprSpec;
}
model AcquireSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model AcceptSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model DetachSpec {
  comm_ph: Any.Symbol;
}
model ReleaseSpec {
  comm_ph: Any.Symbol;
}
