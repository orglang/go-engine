import "../identifiers.tsp";

namespace OrgLang.Any.Prog;

/** Program aggregate identity and revision. */
model RootRef {
  prog_id: Any.Identity;
  prog_rn: Any.Seqnum;
}
