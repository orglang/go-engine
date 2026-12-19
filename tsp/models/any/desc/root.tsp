import "../identifiers.tsp";
import "../imp/var.tsp";

namespace OrgLang.Any.Desc;

/** Description aggregate namespace and optional expected revision. */
model RootRef {
  desc_ns: Any.Uniqsym;
  desc_rn?: Any.Revnum;
}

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
