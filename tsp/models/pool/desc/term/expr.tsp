import "../../../any/identifiers.tsp";

namespace OrgLang.Pool.Desc.Term;

/** Declarative pool term expression persisted in a Description. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  acquire: AcquireSpec,
  accept: AcceptSpec,
  hire: HireSpec,
  apply: ApplySpec,
  release: ReleaseSpec,
  detach: DetachSpec,
  fire: FireSpec,
  quit: QuitSpec,
  spawn: SpawnSpec,
}

model AcquireSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model AcceptSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model HireSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: ExprSpec;
}
model ApplySpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: ExprSpec;
}
model ReleaseSpec {
  comm_ph: Any.Symbol;
}
model DetachSpec {
  comm_ph: Any.Symbol;
}
model FireSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
}
model QuitSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
}
model SpawnSpec {
  proc_qn: Any.Uniqsym;
  proc_exec_qns: Any.Uniqsym[];
}
