import "../type-name.tsp";

namespace OrgLang.Any.Term;

/** Communication variable specification used by Term declarations. */
model VarSpec {
  @minLength(1)
  comm_ph: string;
  type_qn: Any.TypeQN;
}
