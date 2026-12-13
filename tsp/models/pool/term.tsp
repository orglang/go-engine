import "./term/decl.tsp";
import "./desc/expr.tsp";

namespace OrgLang.Pool.Term;

/** A Term declaration and/or definition included in an aggregate edit. */
model TermSpec {
  term_name: Any.Symbol;
  decl?: DeclSpec;
  def?: Desc.ExprSpec;
}
