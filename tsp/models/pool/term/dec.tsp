import "../../any/term/var.tsp";
import "../../any/term.tsp";

namespace OrgLang.Pool;

model DecSpec {
  @minLength(1)
  @maxLength(512)
  @pattern("^[0-9A-Za-z_-]+(\\.[0-9A-Za-z_-]+)*$")
  term_qn: string;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DecSnap {
  ref: Any.TermRef;
  spec: DecSpec;
}
