import "../../any/identifiers.tsp";
import "../../any/prog/root.tsp";
import "../../any/term/var.tsp";

namespace OrgLang.Pool;

model DecSpec {
  term_name: Any.Symbol;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DecSnap {
  term_id: Any.Identity;
  prog_ref: Any.Prog.RootRef;
  spec: DecSpec;
}
