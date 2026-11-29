import "../../any/prog/root.tsp";
import "../../any/term-name.tsp";
import "../../any/term/var.tsp";

namespace OrgLang.Pool;

model DecSpec {
  term_name: Any.TermName;
  liab_var: Any.Term.VarSpec;
  asset_vars: Any.Term.VarSpec[];
}

model DecSnap {
  term_id: string;
  prog_ref: Any.Prog.RootRef;
  spec: DecSpec;
}
