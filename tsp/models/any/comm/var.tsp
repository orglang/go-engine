import "../prog/root.tsp";
import "../identifiers.tsp";

namespace OrgLang.Any.Comm;

model VarRec {
  prog_ref: Any.Prog.RootRef;
  type_id: Identity;
  comm_ph: Symbol;
  expr_ck: Contkey;
}
