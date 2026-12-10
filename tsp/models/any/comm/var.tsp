import "../desc/root.tsp";
import "../identifiers.tsp";

namespace OrgLang.Any.Comm;

model VarRec {
  desc_ptr: Any.Desc.RootPtr;
  type_id: Identity;
  comm_ph: Symbol;
  expr_ck: Contkey;
}
