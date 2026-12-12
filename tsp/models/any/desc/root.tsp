import "../identifiers.tsp";

namespace OrgLang.Any.Desc;

/** Description aggregate identity and revision. */
model RootPtr {
  desc_id: Any.Identity;
  desc_rn: Any.Revnum;
}

/** Description namespace declaration. */
model DeclSpec {
  desc_ns: Any.Uniqsym;
}

/** Import a Description namespace under a local alias. */
model ImportSpec {
  desc_ns: Any.Uniqsym;
  alias_name: Any.Symbol;
}
