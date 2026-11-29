import "../../any/term/var.tsp";
import "../../any/term.tsp";

namespace OrgLang.Pool;

model DecSpec {
  term_qn: string;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DecSnap {
  ref: Any.TermRef;
  spec: DecSpec;
}
