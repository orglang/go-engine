import "../../any/identifiers.tsp";

namespace OrgLang.Proc.Term;

/** Declarative process term Definition persisted independently from execution expressions. */
@discriminated(#{ envelope: "none" })
union DefSpec {
  close: DefCloseSpec,
  wait: DefWaitSpec,
  send: DefSendSpec,
  recv: DefRecvSpec,
  lab: DefLabSpec,
  case: DefCaseSpec,
  link: DefLinkSpec,
  fwd: DefFwdSpec,
  call: DefCallSpec,
  spawn: DefSpawnSpec,
  acquire: DefAcquireSpec,
  accept: DefAcceptSpec,
  detach: DefDetachSpec,
  release: DefReleaseSpec,
}

model DefCloseSpec {
  cont_ph: Any.Symbol;
}
model DefWaitSpec {
  cont_ph: Any.Symbol;
  cont_expr: DefSpec;
}
model DefSendSpec {
  comm_ph: Any.Symbol;
  val_ph: Any.Symbol;
}
model DefRecvSpec {
  comm_ph: Any.Symbol;
  new_ph: Any.Symbol;
  cont_expr: DefSpec;
}
model DefLabSpec {
  comm_ph: Any.Symbol;
  val_lab_qn: Any.Uniqsym;
  cont_expr: DefSpec;
}
model DefCaseSpec {
  comm_ph: Any.Symbol;
  cont_exprs: Record<DefSpec>;
}
model DefLinkSpec {
  proc_qn: Any.Uniqsym;
  x: Any.Symbol;
  ys: Any.Symbol[];
}
model DefFwdSpec {
  comm_ph: Any.Symbol;
  cont_ph: Any.Symbol;
}
model DefCallSpec {
  comm_ph: Any.Symbol;
  new_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  val_phs: Any.Symbol[];
  cont_expr: DefSpec;
}
model DefSpawnSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  new_phs: Any.Symbol[];
  cont_expr: DefSpec;
}
model DefAcquireSpec {
  comm_ph: Any.Symbol;
  cont_expr: DefSpec;
}
model DefAcceptSpec {
  comm_ph: Any.Symbol;
  cont_expr: DefSpec;
}
model DefDetachSpec {
  comm_ph: Any.Symbol;
}
model DefReleaseSpec {
  comm_ph: Any.Symbol;
}
