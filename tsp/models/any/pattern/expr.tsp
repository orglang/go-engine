import "../identifiers.tsp";

namespace OrgLang.Any.Pattern;

/** Pattern expression accepted by process matches. */
union ExprSpec {
  symbol: Any.Symbol,
}
