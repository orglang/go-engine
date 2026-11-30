import "../../any/identifiers.tsp";

namespace OrgLang.Pool.Term;

/** Declarative pool term Definition persisted independently from execution expressions. */
@discriminated(#{ envelope: "none" })
union DefinitionSpec {
  acquire: DefAcquireSpec,
  accept: DefAcceptSpec,
  hire: DefHireSpec,
  apply: DefApplySpec,
  release: DefReleaseSpec,
  detach: DefDetachSpec,
  fire: DefFireSpec,
  quit: DefQuitSpec,
  spawn: DefSpawnSpec,
}

model DefAcquireSpec {
  comm_ph: Any.Symbol;
  cont_expr: DefinitionSpec;
}
model DefAcceptSpec {
  comm_ph: Any.Symbol;
  cont_expr: DefinitionSpec;
}
model DefHireSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: DefinitionSpec;
}
model DefApplySpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: DefinitionSpec;
}
model DefReleaseSpec {
  comm_ph: Any.Symbol;
}
model DefDetachSpec {
  comm_ph: Any.Symbol;
}
model DefFireSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
}
model DefQuitSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
}
model DefSpawnSpec {
  proc_qn: Any.Uniqsym;
  proc_exec_qns: Any.Uniqsym[];
}
