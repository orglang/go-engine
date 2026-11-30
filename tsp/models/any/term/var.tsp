import "../identifiers.tsp";

namespace OrgLang.Any.Term;

/** Communication variable specification used by Term declarations. */
model VarSpec {
  comm_ph: Any.Symbol;
  type_qn: Any.Uniqsym;
}
