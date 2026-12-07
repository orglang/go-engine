import "../../any/identifiers.tsp";

namespace OrgLang.Proc.Term;

/** Process term expression specification. Exactly one variant is serialized inline with its kind discriminator. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  close: CloseSpec,
  wait: WaitSpec,
  send: SendSpec,
  recv: RecvSpec,
  lab: LabSpec,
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
model LabSpec {
  comm_ph: Any.Symbol;
  pattern_qn: Any.Uniqsym;
}
model CaseSpec {
  comm_ph: Any.Symbol;
  cont_bses: BranchSpec[];
}
model BranchSpec {
  pattern_qn: Any.Uniqsym;
  cont_expr: ExprSpec;
}
/** Link references channels by symbol; runtime resolution produces a LinkRec with concrete identities. */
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
