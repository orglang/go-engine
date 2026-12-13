import "../../any/identifiers.tsp";
import "../../any/desc/root.tsp";
import "../../any/term/var.tsp";

namespace OrgLang.Pool.Term;

model DeclSpec {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DeclSnap {
  term_id: Any.Identity;
  desc_ptr: Any.Desc.RootPtr;
  spec: DeclSpec;
}
