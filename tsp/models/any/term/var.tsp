import "../identifiers.tsp";
import "../type-name.tsp";

namespace OrgLang.Any.Term;

/** Communication variable specification used by Term declarations. */
model VarSpec {
  comm_ph: Any.Symbol;
  type_qn: Any.TypeQN;
}
