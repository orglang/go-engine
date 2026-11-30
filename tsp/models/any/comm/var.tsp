import "../desc/root.tsp";
import "../identifiers.tsp";

namespace OrgLang.Any.Comm;

model VarRec {
  desc_ref: Any.Desc.RootRef;
  type_id: Identity;
  comm_ph: Symbol;
  expr_ck: Contkey;
}
