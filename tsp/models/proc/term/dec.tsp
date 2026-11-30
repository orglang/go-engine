import "../../any/identifiers.tsp";
import "../../any/desc/root.tsp";
import "../../any/term/var.tsp";

namespace OrgLang.Proc;

model DecSpec {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DecSnap {
  term_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
  spec: DecSpec;
}
