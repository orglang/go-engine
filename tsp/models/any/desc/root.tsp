import "../identifiers.tsp";
import "../imp/var.tsp";

namespace OrgLang.Any.Desc;

/** Description aggregate identity and revision. */
model RootPtr {
  desc_id: Any.Identity;
  desc_rn: Any.Revnum;
}

/** Description namespace declaration. */
model DeclSpec {
  desc_ns?: Any.Uniqsym;
  imp_vars?: Any.Imp.VarSpec[];
}

/** Changes applied atomically to a Description definition. */
model DefSpec {
  types?: Type.TypeSpec[];
  terms?: Term.TermSpec[];
}
