import "./term/decl.tsp";
import "./term/def.tsp";

namespace OrgLang.Pool.Term;

/** A Term declaration and/or definition included in an aggregate edit. */
model TermSpec {
  term_name: Any.Symbol;
  decl?: DeclSpec;
  def?: DefSpec;
}
