import "./term/decl.tsp";
import "./desc/term/expr.tsp";

namespace OrgLang.Pool.Term;

/** A Term declaration and/or definition included in an aggregate edit. */
model TermSpec {
  term_name: Any.Symbol;
  term_decl?: DeclSpec;
  term_def?: Desc.Term.ExprSpec;
}
