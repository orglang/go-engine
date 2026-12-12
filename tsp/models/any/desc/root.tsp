import "../identifiers.tsp";

namespace OrgLang.Any.Desc;

/** Description aggregate identity and revision. */
model RootPtr {
  desc_id: Any.Identity;
  desc_rn: Any.Revnum;
}
