import "../identifiers.tsp";

namespace OrgLang.Any.Pattern;

/** Pattern expression accepted by process matches. */
@discriminated(#{ envelope: "none" })
union ExprSpec {
  symbol: Any.Symbol,
}
