import "../prog/root.tsp";

namespace OrgLang.Any.Comm;

model VarRec {
  prog_ref: Any.Prog.RootRef;
  type_id: string;
  comm_ph: string;
  expr_ck: int64;
}
