import "../../any/desc/root.tsp";
import "../../any/identifiers.tsp";
import "../../any/type/var.tsp";

namespace OrgLang.Proc.Type;

model SigSpec {
  type_name: Any.Symbol;
  type_vars: Any.Type.VarSpec[];
}

model DeclSnap {
  type_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  sig_ck: Any.Contkey;
  type_decl: SigSpec;
}
