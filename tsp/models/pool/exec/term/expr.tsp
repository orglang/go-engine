import "../../../any/identifiers.tsp";
import "../../../any/desc/root.tsp";
import "../../../any/exec/root.tsp";

namespace OrgLang.Pool.Exec.Term;

/** Pool execution term expression. Exactly one variant is serialized inline with its kind discriminator. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  hire: HireSpec,
  fire: FireSpec,
  apply: ApplySpec,
  quit: QuitSpec,
  acquire: AcquireSpec,
  release: ReleaseSpec,
  accept: AcceptSpec,
  detach: DetachSpec,
  spawn: SpawnSpec,
}

model HireSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: ExprSpec;
}
model FireSpec {
  comm_ph: Any.Symbol;
}
model ApplySpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
  cont_expr: ExprSpec;
}
model QuitSpec {
  comm_ph: Any.Symbol;
  proc_qn: Any.Uniqsym;
}
model AcquireSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model ReleaseSpec {
  comm_ph: Any.Symbol;
}
model AcceptSpec {
  comm_ph: Any.Symbol;
  cont_expr: ExprSpec;
}
model DetachSpec {
  comm_ph: Any.Symbol;
}
model SpawnSpec {
  proc_term_id: Any.Identity;
  proc_desc_ptr: Any.Desc.RootPtr;
  proc_exec_refs: Any.Exec.RootRef[];
}
